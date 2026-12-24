# Data Model — HideReplier Go Port

## 1. MongoDB Database

- 預設資料庫為 `DiscordBotHistoryDB`，可用 `MONGO_DATABASE` 指定。

## 2. Collection: Counter

### Document
```json
{
  "_id": "serial",
  "counter": 3599
}
```

### Purpose
保存最後一次保留的流水號，並非成功篇數。服務沿用既有文件的 `_id` 與計數值；只有集合為空時，才以固定的 `_id: "serial"` 和 `$setOnInsert` 建立從 0 開始的計數器。多台機器第一次啟動時共用同一個鍵，不重設已遞增的值。

預期只有一筆計數文件。若舊集合已有多筆，或已有歷史資料卻沒有計數器，須在開放寫入前核對最後發出的流水號並人工修復。服務不會合併多筆計數器或從歷史紀錄重建計數。

## 3. Collection: DiscordPostCollection

### Document
```json
{
  "_id": "...",
  "timeStamp": 1710000000,
  "serialNumber": 3599,
  "discordMessage": {
    "url": "https://hidereplier.fly.dev/",
    "content": "ui success",
    "username": "ui-success",
    "targetId": "main",
    "extras": {
      "imgUrl": "https://i.imgur.com/zul9zzl.jpg",
      "thumbnail": "",
      "color": "8150271",
      "avatar_url": ""
    }
  }
}
```

## 4. Behavioral Rules

1. 輸入和頻道驗證通過後，以 `$inc` 原子遞增 `Counter.counter`，在發送 webhook 前保留號碼。取號限時 5 秒，失敗時不呼叫 webhook。
2. 僅在 Discord 確認收件後嘗試寫入歷史。取號後發送失敗或歷史未寫入都可能留下空號，不回收號碼。
3. `timeStamp` 為取號後、呼叫 webhook 前的 Unix 秒數，與時區無關。併發時送達順序不一定等於取號順序。
4. 歷史資料查詢需依 `serialNumber` 升冪排序；服務啟動時會嘗試建立 `{ serialNumber: 1 }` 索引（失敗僅警告）。

## 5. Go Struct Mapping Principles

- MongoDB 的 `_id` 對應歷史 JSON 的 `id`；`discordMessage.avatar_url` 對應 `avatarUrl`，空值可省略於 BSON。未啟用時 `tts` 可省略。
- `historySaved` 是送出結果，不是資料庫欄位。若未獲寫入確認，回應仍含此次的 `serialNumber`，但不能據此假設一定找得到紀錄。
- 新紀錄不保存發文者 IP 或 webhook URL。查詢時只公開 `extras` 的 `color`、`avatar_url`、`imgUrl`、`thumbnail`，並以公開的 `HOST_URL` 取代原始 `discordMessage.url`。
- 舊資料的 `posterIp`、`extras.ip`、`responseCode` 不對外回傳。讀取不會刪除舊值；若舊資料可能含有有效的 webhook，請依[部署手冊](DEPLOYMENT_RUNBOOK.md)處理。
