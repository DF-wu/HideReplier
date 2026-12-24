# Migration Plan — Spring Boot to Go

## 1. 目標

Go 已取代 Spring Boot 成為 Fly.io 的正式執行環境。下列階段記錄移植範圍，後續升級仍須核對 API、既有 MongoDB 資料及前端版本。

## 2. 階段

### Phase 1 — 文件化
- 完成 SRS/SDS/API/DATA/TEST/DEPLOYMENT/RISK 文件

### Phase 2 — Go 骨架
- 建立 `go.mod`
- 建立 config/server/router/service/store 模組

### Phase 3 — API 與 Discord 邏輯
- 實作 `/HideBot/discord` POST/GET
- 實作 `/HideBot/discord/version`
- 實作 `/actuator/health`

### Phase 4 — 靜態前端與資產
- 正式環境使用 React/Vite 建置的 `web/dist`，只從 `src/main/resources/static/` 複製 `thumbs/`。請勿將 Java 版首頁當成正式前端。

### Phase 5 — 驗證
- build/test
- 成功/失敗 webhook 路徑
- sandbox 瀏覽器驗證

## 3. 升級注意事項

1. 保留現有路徑、資料庫及集合名稱。確認 `Counter` 只有一筆正確的文件。若為空庫，Go 會以固定 ID 初始化；已有計數器則沿用原 ID。
2. 先盤點歷史中可能存在的 IP 與 webhook URL。升級只改變公開欄位，不會重寫 MongoDB 或刪除已發送的 Discord 訊息。請事先輪替可能曝光的 webhook。
3. API 用戶端移除對 `posterIp`、`extras.ip`、`responseCode` 的依賴。舊版送入的 `ip` 會被忽略。驗證與錯誤碼以 [API 規格](API_SPEC.md) 為準。
4. 同步更新前後端。舊客戶端若將非 2xx 一律自動重試，請停用此行為。收到 `200` 代表 Discord 已確認，`historySaved: false` 只代表未能確認歷史寫入。
5. 用隔離資料庫和模擬 webhook 執行[驗收案例](TEST_PLAN.md)。部署與回滾程序見[部署手冊](DEPLOYMENT_RUNBOOK.md)。

## 4. 完成條件

- Go 版本可作為主要執行路徑
- 文件與實作一致
- Fly.io 可部署
