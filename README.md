# HideReplier

海大資工 Discord 社群的匿名回覆機器人。前端使用 React / Vite，Go 服務透過 Discord webhook 發文，並將送達的訊息存入 MongoDB。正式環境在 Fly.io，Java / Spring Boot 版本保留於 `legacy-java` 分支。

[如何使用](#如何使用) · [本機試用](#本機試用) · [API 規格](docs/go-port/API_SPEC.md) · [部署手冊](docs/go-port/DEPLOYMENT_RUNBOOK.md) · [完整文件](docs/go-port/README.md)

## 如何使用

1. 核對「發送頻道」。即使只有一個頻道也會顯示名稱。頻道載入失敗時可以繼續編輯，按「重新載入」取得清單。
2. 填寫機器人名稱和內容，選擇裝飾色。名稱最多 80、內容最多 4096 個 UTF-16 單位，部分符號會占兩個單位。內容會保留換行。
3. 頭像、小圖和附圖可留空、使用圖片選擇器，或貼上可公開讀取的 HTTP(S) 圖片直連。建議使用 HTTPS，不接受含帳密的網址、相簿頁或 BBCode。Tenor 需在建置前設定 `VITE_TENOR_API_KEY`；所有 `VITE_*` 值都會公開，請勿放入 webhook 等機密。
4. 在 Discord 預覽核對訊息，按「確認發送」再檢查頻道與內容。「取消」或 Esc 可返回編輯。按「送出」後，等待顯示結果與流水號。

**匿名不等於私密。** 訊息、名稱和圖片網址會出現在 Discord 及公開歷史 API。新版不主動查詢、附上或儲存發文者 IP，舊資料的 IP 和 webhook 也不經歷史 API 傳回。外部圖片、Tenor 與網路服務仍可能接觸連線資訊。請勿張貼個資或機密。

![桌機版發文表單與即時預覽](img/composer.png)

### 發送結果

- **已送達**：訊息和附圖欄位會清空，保留頻道、名稱、頭像與顏色。若顯示「歷史紀錄未儲存」，Discord 仍然已收件，請勿重送。
- **無法確認是否已送達**：先查看指定的 Discord 頻道，避免重複發文。
- **頻道已變更、輸入錯誤或限流**：依提示重新選擇、修正或稍後再試。失敗時草稿只留在目前頁面，重新整理或關閉分頁後不會保留。

## 本機試用

使用 Go 1.23 以上、Node.js 22.12 以上、npm 和 Python 3。在專案根目錄執行：

```sh
npm --prefix web ci
python3 scripts/mock_api.py
```

另開終端機執行下列指令，前往 [本機頁面](http://127.0.0.1:5173)。Vite 將 `/HideBot` 代理至本機 8082。請確認該埠是模擬服務，測試時不需要真正的 webhook 或 MongoDB。

```sh
npm --prefix web run dev -- --host 127.0.0.1 --port 5173 --strictPort
```

### 驗證

```sh
go test -race ./...
go vet ./...
npm --prefix web run lint
npm --prefix web run build
python3 scripts/verify_frontend.py
```

瀏覽器測試需安裝 Python Playwright、Chromium 並保持 Vite 運行。測試會攔截 API，不需另開模擬服務。詳細步驟見[測試計畫](docs/go-port/TEST_PLAN.md)。

## 設定與部署

- 真正發文需要 `MONGO_URI`，以及單一頻道的 `DC_WEBHOOK_URL` 或多頻道的 `DISCORD_TARGETS`。非空清單優先，格式和預設規則見[部署手冊](docs/go-port/DEPLOYMENT_RUNBOOK.md)。勿將機密放入前端或提交到 Git。
- 本機建置前端後，可用隔離的測試設定執行 `go run ./cmd/server`。Go 預設讀取 `web/dist` 並監聽 8082，不能與模擬服務共用此埠。
- Docker 多階段建置會打包前端、本地縮圖和預壓縮靜態資產。Fly.io 使用 1 shared CPU、256 MB 記憶體、8 條 MongoDB 池連線上限。健康檢查為 `GET /actuator/health`。
- 正式部署需另行核准並手動執行 `Deploy to Fly.io` 或 `build&deploy.sh`。**不要將部署腳本當作測試指令**。舊資料或錯誤回應若曾公開有效 webhook，應輪替憑證；此次變更不會改寫舊資料、備份或 Discord 訊息。

## 專案背景

本專案起於 WBSE 期末專案，讓實名社群的成員也能匿名表達意見。請勿對正式服務進行壓力測試。歡迎回報問題與提出改善建議。

[海大資工 Discord 邀請專案](https://github.com/DF-wu/NTOUCS_DiscordInvitationPage) · [早期課程簡報](https://docs.google.com/presentation/d/1bW8c_qMBIMk7MU57SnitGGbVtT4q9azKrPZhveccIRA/edit)

## 更新紀錄

- v1.1.0：移除 IP 查詢與公開欄位、區分送達和歷史寫入結果、改進頻道確認與手機表單，修正關機時序和首次初始化流水號的競態。歷史查詢每批讀取 32 筆，每台機器最多同時處理四個歷史串流。

<details>
<summary>歷史版本（以下為當時行為）</summary>

- Diet edition: v1.0.5
  - tuned for the 1 vCPU / 256MB Fly machine: precompressed assets with immutable caching, streamed history, atomic serial numbers, bounded pool and body sizes.
  - frontend markdown chunk 910KB -> 41KB; Tenor picker lazy-loaded.
  - smaller non-root image; faster health checks.

- Health action: v1.0.2
  - smaller image and runtime image usage now.


- Amazing announcement: v1.0.1
  - migrate the avatar and icon from discord cdn to my github image pool.
  - optimize the building time.
  - colorful building message.
  - fix some bugs.

- Initial Availability ?:) V1.0.0
  - refactor everything
  - recode everything
  - ~~leaving everything as legacy.~~
  - re-construct ci/cd chain.
- HOTFIX v0.6.0
  - update springboot to v3.0
  - dc webhook token被幹走了，修正漏洞。
- HOTFIX v0.5.0
  - update dependency
  - RIP heroku. migrate to fly.io
- HOTFIX v0.4.1
    - 修正小圖無法如所選的問題
- 隆重推出 v0.4  代號：凱留？
    - 新增小圖選項 現在可以用預設的小圖為你的訊息增添花樣
    - ~~有乾爹要贊助那個欄位嗎XD~~
    - ~~我跟公主連結不熟 圖是群裡抓的~~
- HOTFIX v0.3.1
    - 修正功能異常
        - PR沒看清楚 被陰了
- 隆重推出 v0.3 代號： AKS
    - 前端大更新 感謝@stanley2058的貢獻
    - 現在前端可以即時渲染出discord訊息預覽
    - 增加系統的說明
- 緊急修復v0.2.1.1
    - 修正頭像無功能問題
- 隆重推出v0.2.1 代號：感謝花生
    - 修正avatar功能 已可正常運作
    - 增加連結範圍 現在圖片以及avatar欄位之imgur連結皆會自動轉換至合法格式
        - 是**BBCODE** 請看使用說明的部分
    - 預計逐步完成說明文件以及更新文件~~如果我的隊友沒因為我寫這個機器人而把大專案晾在一旁而把我砍了~~
    - 其實是可以公開到Github了 但是現在repo裡面有db密碼 discordwebhook連結等等敏感資料
        - ~~懶人我有點想直接推上去......~~
- 隆重推出v0.2
    - 增加顏色記憶功能 自動記住你上次的顏色
    - 增加avatarUrl功能 （測試中）
- v0.1
    - 世界的初始

</details>

## Contribution
@k3kdude for the DiscordWebhook Java base concept implement
@stanley2058 for the AMAZING web UI improvement.
@penut85420 for cleaning up code and optimize the github README.md

## Star 趨勢（Star History）

<a href="https://www.star-history.com/?repos=DF-wu/HideReplier&amp;type=date">
  <picture>
    <source media="(prefers-color-scheme: dark)" srcset="https://api.star-history.com/svg?repos=DF-wu/HideReplier&amp;type=Date&amp;theme=dark" />
    <source media="(prefers-color-scheme: light)" srcset="https://api.star-history.com/svg?repos=DF-wu/HideReplier&amp;type=Date" />
    <img alt="GitHub stars over time for DF-wu/HideReplier" src="https://api.star-history.com/svg?repos=DF-wu/HideReplier&amp;type=Date" />
  </picture>
</a>
