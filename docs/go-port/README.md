# Go Port Documentation Set

Fly.io 使用 Go 服務與 React/Vite 前端。`master` 中的 Java/Spring Boot 程式碼僅供參考，舊版在 `legacy-java` 分支維護。本目錄以這個分支的實作為準，不代表變更已部署。

## 文件清單

- [需求規格](SRS.md)：發文、預覽、隱私與驗收標準。
- [系統設計](SDS.md)：模組分工、請求流程與資源限制。
- [HTTP API](API_SPEC.md)：欄位、回應範例與錯誤處理。
- [資料模型](DATA_MODEL.md)：MongoDB 集合、流水號和舊紀錄。
- [測試計畫](TEST_PLAN.md)：本機指令與驗收案例。
- [部署手冊](DEPLOYMENT_RUNBOOK.md)：Fly.io 設定、檢查與回滾。
- [移植紀錄](MIGRATION_PLAN.md)：Java 與 Go 的差異及升級注意事項。
- [風險清單](RISK_REGISTER.md)：送達確認、秘密管理與容量限制。

## 串接前須知

匿名發文不代表私密傳訊。歷史 API 公開顯示訊息與媒體連結。發文回傳 `200` 表示 Discord 已收件，即使 `historySaved: false` 也不要重送。若遇到逾時、斷線或 `502`，先到目標頻道確認。
