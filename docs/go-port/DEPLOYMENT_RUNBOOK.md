# Deployment Runbook — HideReplier Go Port

## 1. 執行環境

- Fly.io shared-cpu-1x
- 1 CPU
- 256MB RAM

## 2. 設定

Fly app secrets 必須包含 `MONGO_URI`，另需 `DC_WEBHOOK_URL`（單一頻道）或 `DISCORD_TARGETS`（具名清單）。這些值不得放進 Vite、映像檔建置參數、版本庫或 PR 記錄。

| 其他設定 | 用途 |
| --- | --- |
| `PORT` | 預設 `8082`，需與 Fly internal port 一致。 |
| `BOT_VERSION` | API 和 Discord embed 使用的版本。前端建置時使用 `VITE_BOT_VERSION`。 |
| `HOST_URL` | 使用者可開啟的公開首頁，預設 `https://hidereplier.fly.dev/`；也用於歷史回應，切勿填入 webhook。 |
| `MONGO_DATABASE` | 預設 `DiscordBotHistoryDB`。測試環境必須使用隔離資料庫。 |
| `STATIC_DIR` | Docker 映像檔設定為 `/app/static`。直接執行 Go 時預設為 `web/dist`，請先執行 `npm --prefix web run build`；本機若需要舊縮圖，請另外複製 `src/main/resources/static/thumbs` 至該目錄。 |
| `GOMEMLIMIT` | Fly 上為 `192MiB`，保留部分容量給其他記憶體需求。 |
| `GOMAXPROCS` | Fly 單一 shared CPU 設為 `1`，避免 Go 依宿主機核心數安排過多平行工作。 |

`DISCORD_TARGETS` 用於部署到多個 Discord server/channel，格式如下：

```json
[
  {
    "id": "main",
    "label": "Main server / anonymous channel",
    "webhookUrl": "https://discord.com/api/webhooks/...",
    "default": true
  },
  {
    "id": "test",
    "label": "Test server / sandbox channel",
    "webhookUrl": "https://discord.com/api/webhooks/..."
  }
]
```

`id` 必須唯一、非空且沒有前後空白，`label` 和 `webhookUrl` 不得空白。最多一個目標可設為預設，未指定時使用第一項。非空清單優先於 `DC_WEBHOOK_URL`，不會額外開放舊目標。請使用不需重新導向的 webhook 網址。

## 3. 啟動條件

服務需：
- 成功連接 MongoDB 並讀取或初始化 `Counter`。若舊庫已有歷史，請先依[資料模型](DATA_MODEL.md)核對計數器。建立歷史排序索引失敗僅記錄警告。
- 可回應 `/actuator/health`。此路徑只表示 HTTP 服務存活，不會即時測試 MongoDB 或發送 webhook。
- Docker build 需成功完成 Go binary 與 `web/` Vite 前端建置

## 4. Fly.io 相容需求

- 內部 port 維持 `8082`
- 健康檢查路徑維持 `/actuator/health`
- 收到 `SIGINT` 後最多等待 30 秒讓 HTTP 請求完成，再以最多 10 秒關閉 MongoDB。`kill_timeout` 為 45 秒，另留 5 秒緩衝。
- 單 binary 啟動
- 映像檔應使用 multi-stage build
- production runtime 使用 Go binary；Java/Spring Boot 程式碼保留為 legacy 維護路徑，不參與 Fly production deploy
- Java legacy runtime 維護分支為 `legacy-java`；`master` 以 Go runtime 為主線
- Docker build 會把 `web/dist` 複製成 runtime `STATIC_DIR`，並保留 `/thumbs/*` 本地縮圖資產

## 5. 部署流程

PR 和測試不需要正式環境的憑證，也不會自行部署。以下只供獲授權的維運者在核准上線後操作：

1. 完成[本機測試](TEST_PLAN.md)，記下上一個可用的 Go 映像檔與設定，確認 `fly.toml` 的 app 名稱以及 Fly app secrets。執行 `flyctl config validate --strict -a hidereplier`；使用 `[http_service]` 的 HTTP / HTTPS 預設連接埠與 `force_https`，不另設 `http_service.ports`。
2. 若舊資料或錯誤回應可能曾公開有效 webhook，先在 Discord 撤銷舊憑證，並更新相應的 Fly secret。新程式不會清除舊資料、備份或已發送的 Discord 訊息，須另行確認保留政策。
3. 選擇其一：在 GitHub environment `hidedbot` 設定 `FLY_API_TOKEN`，手動執行 `Deploy to Fly.io` 並指定 `bot_version`；或在登入 Fly CLI、具備 Docker 的本機執行 `BOT_VERSION=1.1.0 bash './build&deploy.sh'`。腳本會實際部署，不可當成本機測試指令。
4. 兩條路徑都將指定版本用於建置參數 `VITE_BOT_VERSION` 及執行期 `BOT_VERSION`，預設為 `1.1.0`。
5. 部署後檢查首頁、`/actuator/health`、`/HideBot/discord/version` 與 `/HideBot/discord/targets`。確認版本和頁面一致、頻道正確且沒有 webhook 欄位。送達與歷史寫入驗證請使用隔離環境。

## 6. 觀察項目

- 啟動時間
- 記憶體佔用
- webhook 成功/失敗率
- `historySaved: false` 或 `history write failed` 日誌出現的頻率。依流水號核對頻道及資料庫，不要重送。計數器大於歷史篇數可能只是先前發送失敗留下的空號。

## 7. 回滾策略

1. 若新版無法正常服務，先確認上一個 Go 映像檔相容目前的計數器和設定，且不會重新公開 IP 或 webhook。舊版若缺少這些保護，先限制受影響的流量，修復後再開放。
2. 部署已驗證的 Go 映像檔，保留 MongoDB 與已輪替的憑證。不回退計數器，不直接切回 Java。
3. 重做部署後檢查。若中斷時有發文請求，先核對 Discord 頻道，再判斷是否需要人工處理。
