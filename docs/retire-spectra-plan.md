# Spectra 退場計畫

狀態：草案，等你同意後才執行。目前沒有刪除任何 Spectra 檔案。

## 結果

完成後，repo 只留 `docs/adr/` 裡的決策紀錄。`openspec/`、`.spectra.yaml`、`spectra-*` skills 和相關說明全部移除。程式行為不變。

repo 裡現在沒有 ADR 檔案。決策都寫在 12 份 `design.md` 裡，所以要先萃取，再刪除。

這台電腦上的 Spectra app 和 `spectra` 指令已經移除。repo 裡的 `/spectra-*` skills 會呼叫這個指令，所以現在就不能用了。`CLAUDE.md` 卻還在叫 agent 使用它們，因此 PR B 不宜拖太久。

## 順序

| 編號 | 內容 | 相依 | 可動的檔案 |
| --- | --- | --- | --- |
| PR 0 | 目前的 `fix/rules-correctness` 分支 | 無 | 已完成的修正 |
| PR A | 新增 ADR | PR 0 | `docs/adr/*` |
| PR B | 移除 Spectra | PR A | 下方列出的檔案 |
| 步驟 C | 清理本機未追蹤的檔案 | PR B | 只在你的電腦 |

全部依序進行。PR A 要等 PR 0，因為有幾個決策在 PR 0 改變了。PR B 要等 PR A，這樣任何時候都查得到決策。PR A 和步驟 C 需要你過目。

## PR A：新增 ADR

12 份設計文件共有 72 個小節。大部分是檔案怎麼切、測試怎麼寫，讀程式就知道。只有難以反悔、不看說明會覺得奇怪、而且當時有取捨的決策才值得留下，共 11 篇。

- [x] 相依：PR 0 已合併
- [x] 建立下表的 11 個檔案。每篇一頁以內，用英文，和 repo 其他文件一致
- [x] 每篇的格式是 Status、Context、Decision、Consequences、Source
- [x] Source 寫原始 `design.md` 路徑，加上 tag `spectra-final`
- [x] 內容寫現在的程式行為。和原設計不同時，在 Context 說明原本怎麼決定、為什麼改

| ADR | 決策 | 來源 | 和原設計的差異 |
| --- | --- | --- | --- |
| 0001-engine-does-not-know-the-tui | 引擎不依賴 TUI，兩者都放 `internal/` | add-hand-calculator, add-game-loop | 無 |
| 0002-tile-is-an-id-plus-a-red-flag | 牌是 0 到 33 的 ID，紅五是另一個欄位 | add-hand-calculator | 無 |
| 0003-score-the-best-decomposition | 每個役獨立判定，取得分最高的拆法，符用同一個拆法算 | add-hand-calculator | 無 |
| 0004-turns-are-an-explicit-state-machine | 回合是有名字的狀態。搶槓是獨立狀態，立直和打牌是同一個輸入 | add-game-loop, add-kan-support, add-human-agari, add-end-of-hand-view | 無 |
| 0005-one-seed-reproduces-a-match | 一個 seed 決定牌山和電腦的隨機選擇。紅五在洗牌前替換 | add-game-loop, add-akadora, add-multi-round | 連莊時原本重發同一副牌山，PR 0 改成每次發新牌山 |
| 0006-match-outlives-the-hand | `Match` 管整場，`Game` 只管一局。分數支付是純函式 | add-multi-round | PR 0 讓進行中的分數與供託跟著 `Game` 走，局間再交接 |
| 0007-the-engine-owns-legality | 振聽、役、立直、鳴牌的合法性都由引擎判斷，四家相同 | add-smart-ai, add-bot-defense, add-human-agari | PR 0 集中到 `legality.go`。雙立直改成看自己的第一巡，原設計看全場 |
| 0008-house-rules | 頭跳、預設紅五、分數低於 0 結束、只打東南戰、複合役滿算單倍 | add-game-loop, add-multi-round, add-akadora, add-group-b-yakuman | 本場規則待你決定，見下方 |
| 0009-kans-use-the-dead-wall | 嶺上牌來自王牌，一局最多四槓，立直後不能槓 | add-kan-support | 活牌數待你決定，見下方 |
| 0010-bots-rank-discards-by-danger-then-isolation | 先比危險度，再比孤立度。電腦不槓 | add-game-loop, add-bot-defense, add-smart-ai, add-bot-fold | PR 0 合併兩種防守模式。20 萬副隨機手牌的選擇完全相同 |
| 0011-layout-uses-discrete-tiers | 版面分四級，不做線性縮放。Unicode 和 ASCII 是兩個 renderer | add-tui-skeleton, flexible-play-layout | 取代最早的固定 80×24。PR 0 讓狀態列和頁尾依實際寬度選長短版 |

驗證：

- [x] 單元：`go test ./...` 通過
- [x] 實際：每篇的 Decision 都對照程式碼，在 PR 說明裡列出對應的 `檔案:行號`
- [x] 效能：不適用，只有文件

## PR B：移除 Spectra

- [ ] 相依：PR A 已合併
- [ ] 刪除前，在 `main` 最新的 commit 打 tag `spectra-final`。它不符合 `v*`，不會觸發 release
- [ ] 刪除 `openspec/`、`.spectra.yaml`、`.claude/skills/spectra-*`，共 115 個檔案、約 11,400 行
- [ ] `.gitignore` 刪掉 `.spectra/` 和 `openspec/.vector-search.db*` 兩行
- [ ] `README.md` 刪掉 spec-first 那句、目錄樹的 `openspec/`、開發章節的 `/spectra-*` 指令，改成指向 `docs/adr/`
- [ ] `CLAUDE.md` 全部都是 Spectra 說明。改寫成測試與 lint 指令，加上 ADR 的位置
- [ ] 修正引用規格的註解，共 11 處，在 7 個檔案。行號以 `git grep` 為準：

  | 檔案 | 處理 |
  | --- | --- |
  | `internal/play/pond.go`、`internal/play/endpanel.go` | 刪掉對規格的引用 |
  | `internal/game/turn.go` | 「規格的 yakuless 規則」改成「規則」 |
  | `internal/game/wall.go`、`internal/riichi/hand/agari_test.go` | 刪掉對規格的引用 |
  | `internal/play/play_test.go`（5 處）、`internal/riichi/tile/parse_test.go` | 刪掉對規格的引用 |

- [ ] 刪除本計畫檔

驗證：

- [ ] 引用：`git grep -il 'spectra\|openspec'` 只列出 `docs/adr/` 的檔案
- [ ] 單元：`go build ./...`、`go vet ./...`、`go test -race ./...`、`golangci-lint run ./...` 全部通過
- [ ] 實際：移除前後各跑一次 `mahjong play --demo-end ron --seed 1` 和 README 的 `mahjong calc` 範例，輸出相同
- [ ] 效能：不適用，沒有改動執行的程式碼

我已經在丟棄式 worktree 演練過刪除這一步。刪掉 115 個檔案後，build、vet 和所有測試仍然通過。沒有程式或 CI 讀取這些檔案。

## 步驟 C：清理本機檔案

這些檔案不在 git 裡，刪了就沒有備份。請先看過，再移到垃圾桶，不要直接刪除。

- [ ] `.spectra/`（4.4 MB）。沒有暫存的 change。25 份規格快照裡有 6 份是封存途中的版本，git 裡沒有，後續版本都在 git
- [ ] `.agents/skills/spectra-*`（9 個）。和 `.claude/skills` 的版本相同，只有 3 個把工具名稱換成 Codex
- [ ] `AGENTS.md`。內容和舊的 `CLAUDE.md` 相同
- [ ] `.claude/settings.local.json` 裡的 `Bash(spectra archive *)`

驗證：

- [ ] `git status --short` 沒有輸出
- [ ] 新開一個 Claude Code 工作階段，skill 清單沒有 `spectra-*`

## 會失去什麼

`openspec/specs/` 有 203 個 scenario。它們不會變成 ADR。現有的 356 個測試沒有和 scenario 一一對照，所以我不能保證每條都有測試。需要時可以從 tag `spectra-final` 查回來。

`flexible-play-layout` 的 15 個任務都完成了，但一直沒有封存。直接刪除就好，不用先封存。

## 需要你決定

這四題不影響開始，但會影響 ADR 的內容。

1. **莊家沒聽牌的流局，本場要不要歸零？** 目前歸零，原設計也是這樣寫。一般日麻規則是加一本場。建議改成一般規則。
2. **開槓後，活牌要不要少一張？** 目前不變，原設計說活牌固定 70 張。一般規則會補一張進王牌，所以活牌少一張。建議改成一般規則。
3. **同時成立兩個役滿時，要不要加倍？** 目前只算一個役滿。這點各家規則不同，建議維持現狀，寫進 ADR。
4. **`AGENTS.md` 要不要進 git？** 你也用 Codex。建議把說明寫在 `AGENTS.md`，`CLAUDE.md` 只放一行 `@AGENTS.md`，這樣只需要維護一份。
