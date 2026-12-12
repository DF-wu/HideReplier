# API Specification — HideReplier Go Port

## 1. GET /

### Purpose
提供前端頁面。

### Response
- `200 text/html`

## 2. GET /assets/*.css
提供 Vite build 後的前端樣式。`Cache-Control: public, max-age=31536000, immutable`（檔名含 hash）。

## 3. GET /assets/*.js
提供 Vite build 後的前端邏輯。同上。當 client 送出 `Accept-Encoding: gzip` 且 image 內存在預先壓縮的 `.gz` 副本時，
直接回傳該副本（`Content-Encoding: gzip`、`Vary: Accept-Encoding`），執行期不做壓縮。

## 4. GET /thumbs/{name}.{svg,gif}

### Purpose
提供本地縮圖資產。

### Response
- `200 image/svg+xml` 或 `200 image/gif`

## 5. GET /actuator/health

### Response
```json
{"status":"UP"}
```

## 6. GET /HideBot/discord/version

回傳伺服器的 `BOT_VERSION`。此端點與 `/targets` 均使用 `Cache-Control: no-cache`，再次使用前須向伺服器確認。

### Response
```json
"1.1.0"
```

## 7. GET /HideBot/discord

### Query
- `limit`：只回傳最新 N 筆（仍依 `serialNumber` 升冪），超過 5000 則取 5000。省略、空字串、`0` 或 `all` 代表全部。負數或無法解析的值回傳 `400`。

歷史查詢不需要登入，涵蓋所有頻道。舊紀錄中的 `posterIp`、`extras.ip`、`responseCode` 不會輸出；`discordMessage.url` 一律使用目前的公開 `HOST_URL`。此處只過濾欄位，不會改寫資料庫或遮蔽使用者自行寫入的訊息與連結。

### Response Shape
```json
[
  {
    "id": "...",
    "timeStamp": 1710000000,
    "serialNumber": 1,
    "discordMessage": {
      "url": "https://hidereplier.fly.dev/",
      "content": "...",
      "username": "...",
      "targetId": "main",
      "extras": {
        "imgUrl": "...",
        "thumbnail": "...",
        "color": "8150271",
        "avatar_url": ""
      },
      "avatarUrl": ""
    }
  }
]
```

沒有資料時回傳 `[]`。串流開始前的查詢失敗回傳 `500 history_unavailable`；若寫出部分資料後中斷，狀態碼可能仍為 `200`，用戶端應捨棄不完整的 JSON。

每台機器最多同時處理四個歷史串流。超出時回傳 `503 history_busy` 與 `Retry-After: 2`，請至少等兩秒後再查詢。此限制不適用於發文或健康檢查。

## 8. POST /HideBot/discord

以 `Content-Type: application/json` 送出單一物件，請求本體上限為 65,536 bytes。欄位長度以 UTF-16 編碼單位計算，與 JavaScript 的 `string.length` 相同。

| 請求欄位 | 規則 |
| --- | --- |
| `username` | 必填。去除前後空白後長度須為 1 至 80。 |
| `content` | 必填。不可全為空白，最多 4096，保留原始空白與換行。 |
| `color` | 必填。六位十六進位 `#RRGGBB` 或 `RRGGBB`，可使用純黑。 |
| `avatar_url`、`imgUrl`、`thumbnail` | 選填。留空或使用含主機名稱、不含帳號密碼的 HTTP 或 HTTPS 絕對網址。 |
| `targetId` | 選填。省略或空字串使用預設頻道。未知 ID 不會改送其他頻道。 |
| `tts` | 選填布林值，預設為 `false`。 |

舊客戶端傳入的 `ip` 欄位會被忽略。伺服器依設定選擇 webhook，用戶端不需也不應傳送 webhook URL。

### Request Shape
```json
{
  "username": "ui-success",
  "content": "hello",
  "color": "#7c5cff",
  "avatar_url": "",
  "imgUrl": "https://i.imgur.com/zul9zzl.jpg",
  "thumbnail": "",
  "targetId": "main"
}
```

### 送達回應
`200 application/json` 表示 Discord 已收件。回應包含正規化的訊息、預留的流水號與歷史寫入結果。顏色在 `extras` 內是十進位字串，在 Discord embed 則是整數。

```json
{
  "url": "https://hidereplier.fly.dev/",
  "content": "hello",
  "username": "ui-success",
  "avatarUrl": "",
  "targetId": "main",
  "extras": {
    "color": "8150271",
    "avatar_url": "",
    "imgUrl": "https://i.imgur.com/zul9zzl.jpg",
    "thumbnail": ""
  },
  "serialNumber": 3599,
  "historySaved": true
}
```

若 `historySaved` 為 `false`，表示歷史寫入未獲確認。**請勿重送**，否則頻道會收到重複訊息。流水號不保證連續。

### 錯誤回應
JSON 含 `code` 與 `error` 字串。用戶端請依狀態碼與 `code` 判斷，不要解析錯誤文字。

| HTTP | `code` | 代表意義與處理方式 |
| --- | --- | --- |
| 400 | `invalid_body` | JSON 格式或欄位型別錯誤，或含多個 JSON 值。 |
| 400 | `invalid_post` | 檢查名稱、內容、顏色及圖片網址。 |
| 400 | `unknown_target` | 重新取得頻道清單，確認目標後再送。 |
| 413 | `body_too_large` | 縮小請求本體，包括媒體網址。 |
| 429 | `rate_limited` | Discord 限流。若有 `Retry-After` 標頭，至少等候指定秒數。 |
| 502 | `delivery_unconfirmed` | 未能確認送達。與網路逾時或斷線相同，先查頻道，不要自動重送。 |
| 503 | `store_unavailable` | 取號失敗，尚未呼叫 webhook，可稍後再試。 |

## 9. GET /HideBot/discord/targets

### Purpose
只公開頻道的 `id`、`label` 與預設標記，不包含 webhook URL。若 `DISCORD_TARGETS` 未指定預設項目，第一個項目會標為 `default: true`。只有未配置清單且使用 `DC_WEBHOOK_URL` 時，服務才會產生 ID 為 `default` 的單一目標。

### Response Shape
```json
[
  {
    "id": "main",
    "label": "Main server / anonymous channel",
    "default": true
  },
  {
    "id": "test",
    "label": "Test server / sandbox channel"
  }
]
```
