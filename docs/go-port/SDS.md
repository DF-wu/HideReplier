# SDS — HideReplier Go Port

## 1. 設計目標

Go 版本採用低依賴、低記憶體、容易部署的設計：

- HTTP 層：Go 標準庫 `net/http`
- 路由：`internal/app.Handler.ServeHTTP` 比對路徑與方法
- MongoDB：官方 `go.mongodb.org/mongo-driver`
- 靜態檔案：`fs.FS` 搭配自訂 static handler，首頁載入記憶體
- Discord webhook：標準庫 `net/http` client

## 2. 模組拆分

### 2.1 `cmd/server`
程式進入點，負責：
- 讀取設定
- 建立 Mongo client
- 組裝 services 與 handlers
- 啟動 HTTP server，收到 SIGINT 或 SIGTERM 後停止接受連線，最多等待 30 秒讓請求完成，再以最多 10 秒關閉 MongoDB

### 2.2 `internal/config`
負責解析：
- `PORT`
- `BOT_VERSION`
- `HOST_URL`
- `DC_WEBHOOK_URL`
- `DISCORD_TARGETS`
- `MONGO_URI`
- `MONGO_DATABASE`
- `STATIC_DIR`

### 2.3 `internal/app`
提供 handlers：
- `/HideBot/discord` POST
- `/HideBot/discord` GET
- `/HideBot/discord/version` GET
- `/HideBot/discord/targets` GET
- `/actuator/health` GET

### 2.4 `internal/service`
封裝商業邏輯：
- 訊息驗證、顏色正規化與歷史欄位過濾
- embed 建構
- webhook dispatch
- Discord target resolution
- 成功後持久化
- 要求 store 預留流水號

### 2.5 `internal/store`
封裝 Mongo collection 操作：
- history repository
- counter repository

### 2.6 `internal/model`
定義請求、送達結果、MongoDB 文件與 Discord webhook 格式。公開 JSON 與 BSON 的差異見[資料模型](DATA_MODEL.md)。

## 3. 請求流程

### POST /HideBot/discord
1. 讀取單一 JSON 物件（上限 64 KiB），忽略舊客戶端的 IP 欄位。
2. 驗證名稱、內容、顏色與媒體網址，保留原始訊息換行。
3. 依 `targetId` 選擇已設定的目標；驗證失敗不取號。
4. 以 `findOneAndUpdate` + `$inc` 在 Mongo 原子性地保留流水號（單一 round trip，無全域鎖；多實例安全）
5. 建立內含流水號的 embed，未提供的圖片區塊不傳送。
6. 呼叫 webhook，強制 `wait=true`，逾時 15 秒，不跟隨重新導向、不自動重送。
7. 收到 2xx 後以 `context.WithoutCancel` 搭配 5 秒逾時同步寫入 `DiscordPostCollection`。即使此時用戶端中斷連線，仍會嘗試完成寫入。
8. 回傳正規化的訊息與 `serialNumber`、`historySaved`。

> webhook 失敗時流水號不會回收，會留下空號。這是用「請求可完全並行」換來的；
> 舊版以全域 mutex 把整段 webhook 往返串行化，在單核機器上會把所有發文排成一列。

### GET /HideBot/discord
1. Mongo 端依 `serialNumber` 排序（啟動時會嘗試建立該欄位索引）
2. 單機最多同時處理四個歷史串流。兩條查詢路徑都每批讀取 32 筆；指定正數 `?limit=N` 時，MongoDB 依降冪取出最新 N 筆（最多 5000），僅保留公開欄位並升冪排序，Go 不需暫存整批結果。
3. 逐筆以 `HOST_URL` 取代原網址，只保留允許的公開欄位，再依升冪串流輸出 JSON 陣列。

### GET /HideBot/discord/targets
1. 從 runtime config 讀取 Discord targets
2. 有非空清單時只使用其中的目標，沒有明列預設項目時選擇第一項。
3. 只回傳 `id`、`label` 與預設標記，與版本端點同樣要求重新驗證快取。

## 4. 靜態前端設計

production Docker build 由 `web/` React/Vite 專案產生 `web/dist`，並於 runtime 設為 `STATIC_DIR`。既有 `src/main/resources/static/thumbs/` 縮圖資產會被複製到 runtime static 目錄以保留 `/thumbs/*` 相容路徑。

- `/` → `index.html`
- `/assets/*.css`
- `/assets/*.js`
- `/thumbs/*.svg`
- `/thumbs/*.gif`
- `/icon.png`

開發時 Vite 把 `/HideBot` 代理到 `127.0.0.1:8082`。正式版前端與 API 同源。前端不再查詢 IP 或地理位置；第三方媒體連結仍會讓瀏覽器向外部主機發出請求。

## 5. 失敗處理策略

### 5.1 Discord webhook 失敗
- Discord 限流時回傳 `429`。只轉傳有效的等待秒數，正小數向上取整。
- 其他未確認送達的情況回傳 `502`。不寫歷史，不回收已預留的流水號，也不將原始網路錯誤或 webhook URL 傳回瀏覽器。

### 5.2 Mongo 失敗
- 取號失敗回傳 `503`，不呼叫 Discord。
- Discord 已收件但歷史寫入失敗時記錄流水號，回傳 `200` 與 `historySaved: false`。
- 查詢失敗且尚未開始輸出時回傳 `500`，已開始輸出時中斷串流，不以完整陣列掩蓋漏讀。

### 5.3 前端請求失敗
- 頻道載入失敗時停用送出並提供重試。確認與發送期間防止重複提交。
- 發送失敗時保留目前頁面的草稿；連線中斷或送達狀態不明時提示先檢查頻道。

## 6. 資源限制設計

為符合 Fly 256MB 目標：

- 單一 Go binary，MongoDB 連線池上限 8，`GOMEMLIMIT=192MiB` 是軟性限制。
- Docker 建置時預先壓縮文字資產，帶 hash 的 `/assets/` 檔案可快取一年，執行期不重新壓縮。
- Fly.io 收到關機指令後保留 45 秒，涵蓋 HTTP 排空及 MongoDB 關閉的時間預算。

## 7. 相容性要求

Go 版本必須維持：

- route 路徑不變
- version route 不變
- health route 不變
- frontend 與 API 的互動意圖不變
- Mongo collection 名稱與欄位語意大致不變
