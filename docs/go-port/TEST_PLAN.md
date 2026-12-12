# Test Plan — HideReplier Go Port

## 1. 目標

在不使用正式憑證或向正式頻道發文的前提下，驗證 Go、React、部署設定與異常處理。

### 本機執行

在專案根目錄使用 Go 1.23 以上、Node.js 20.19.x 或 22.12 以上版本。Go 的 race detector 需要支援的平台及 C 編譯器。

```sh
go test -race ./...
go vet ./...
npm --prefix web ci
npm --prefix web run lint
npm --prefix web run build
npm --prefix web run dev -- --host 127.0.0.1 --port 5173 --strictPort
```

保持 Vite 運作，在另一個終端機、已安裝 Python Playwright 與 Chromium 的環境中執行：

```sh
python3 scripts/verify_frontend.py
```

腳本開啟 `http://127.0.0.1:5173`，攔截 API 並模擬回應，不需要後端。若要自行操作表單，可另行啟動 `python3 scripts/mock_api.py`。Vite 會把 `/HideBot` 代理到 `127.0.0.1:8082`，請先確認該埠沒有其他後端。此 mock 只供本機使用，會在記憶體保留最近一次送出的資料。

## 2. 測試分層

### 2.1 Unit Tests
- 顏色正規化
- embed 建構
- 空白、UTF-16 長度邊界、無效媒體網址與純黑顏色
- config 解析
- Discord target 選擇與 webhook URL redaction

### 2.2 服務與 HTTP 測試
- Mongo 初始化與 counter 載入
- 成功 webhook 後寫入 history
- 失敗 webhook 不寫入 history
- version route
- targets route
- health route

### 2.3 瀏覽器測試
- 桌面與手機尺寸的預覽、確認及取消
- 單一頻道、多頻道、載入失敗後重新取得清單
- 連續送出、限流、無法確認送達、已送達但歷史未儲存
- 不查詢 IP、不隨請求附上 `ip`，移除舊查詢快取而不清除其他儲存資料

## 3. 驗收案例

下列為驗收目標，包含需額外在隔離環境驗證的項目。模擬資料庫和網路回應不能取代實際 MongoDB、Docker 映像檔或 Fly.io 的驗收。

### TC-01 健康檢查
- 呼叫 `/actuator/health`
- 預期 `200` 與 `{"status":"UP"}`

### TC-02 版本查詢
- 呼叫 `/HideBot/discord/version`
- 預期回傳版本字串，與前端建置版本一致；版本與頻道端點都回傳 `Cache-Control: no-cache`。

### TC-03 成功送出
- webhook 指向可回 200 的 sandbox endpoint
- 驗證 webhook 有 `wait=true`，包含正確的流水號、顏色和媒體，不含 IP。
- 預期 API 回 `200`、`historySaved: true`，歷史出現相同流水號。

### TC-04 失敗送出
- webhook 指向可回 500 的 sandbox endpoint
- 預期 API 回 `502 delivery_unconfirmed`，歷史不增加，已取流水號不回收。模擬重新導向，確認沒有跟隨或重送。
- 模擬 `429` 和 `Retry-After: 2.5`，應回 `429` 及 `Retry-After: 3`。

### TC-05 靜態資產
- `/`, `/assets/*.css`, `/assets/*.js`, `/icon.png`, `/thumbs/01.svg`, `/thumbs/01.gif`
- 預期皆可正常提供

### TC-06 瀏覽器驗證
- 桌面與手機的表單、長文字、預覽與確認視窗不得出現水平捲動。檢查字數回饋與空白驗證。
- 核對確認畫面的頻道、內容與實際請求；取消不發送，連點只發送一次。已送達才清除內容；未確認送達時保留草稿並提示先查頻道。

### TC-07 多 Discord 目標
- 設定 `DISCORD_TARGETS` 含兩個 webhook target
- 呼叫 `/HideBot/discord/targets`
- 預期回傳 target id/label/default 且不包含 webhook URL
- 使用 `targetId` 成功送出
- 使用未知 `targetId` 預期回 `400 unknown_target` 且不取號、不寫入歷史。若清單未列出 `default` ID，額外設定的舊 webhook 也不能透過此 ID 選取。
- 只有一個頻道時也須顯示目標；載入失敗時不能送出，重試後應保留草稿。

### TC-08 送達與儲存分開驗證
- 模擬取號失敗，預期回 `503`，不呼叫 webhook。
- 模擬 Discord 已收件、MongoDB 寫入失敗，預期回 `200` 與 `historySaved: false`。確認送達後若用戶端離線，仍應嘗試寫入，期限 5 秒。

### TC-09 資料與錯誤回應
- 使用假 webhook URL、IP、未知 extras 欄位的舊資料。歷史回應僅含允許的欄位、公開 `HOST_URL`，不得改動舊紀錄。驗證 `?limit=2` 為最新兩筆、升冪輸出。
- 本機隔離環境：使用 1 CPU、256 MiB、停用 swap 的應用容器，另建測試 MongoDB，產生 5200 筆含 1280 個中文字、流水號間隔 2 的訊息。並行四次 `?limit=5000`，檢查排序、筆數、敏感欄位、健康檢查和 cgroup `memory.peak`、`memory.events`。以單元測試固定佔滿四個名額，確認第五個查詢收到 `503 history_busy`，結束或中斷後釋放名額。勿在正式站執行壓測。
- 模擬 MongoDB 或網路錯誤，回應不得包含底層錯誤、憑證或原始 URL。
- 送出多個 JSON 值、超過 64 KiB 的本體、不合規的顏色、空白內容及含帳密的圖片網址，預期分別回 `400` 或 `413`，不取號也不送出。

### TC-10 啟動與停止
- 隔離 MongoDB 空庫同時啟動兩個實例，預期共用單一計數器且取號不重複。使用已有計數器的資料庫重啟後，沿用原本 ID 和計數。
- 在模擬請求執行期間送出 SIGINT，應先讓處理中的請求完成，再關閉 MongoDB；確認正常關機未超過 Fly 的 45 秒期限。

## 4. 完成標準

記錄執行環境、通過與失敗項目，以及尚未執行的外部整合測試。不得把本機 mock 的結果視為已驗證正式部署。
