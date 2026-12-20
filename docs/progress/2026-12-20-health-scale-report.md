# 2026-12-20 health: 規模・複雑度の観測（2 回目）

- 種類: `health`（`/audit_scale`。調査だけで、コードは直していない）。開始コミット `515cfdd`（main と同じ。PR #55 のマージ）。ブランチ `claude/jolly-babbage-orlucn`。
- 前回: `3840023`（系列表の最新列「リファクタ後」、2026-10-31）。**11 月の観測は抜けた**（月 1 回の予定。12 月のこの回で 2 か月分をまとめて見た）。
- 比べた公開版 tacpendium: `upstream/tacpendium.lock` の `fa1b1d8`（`bash scripts/fetch-upstream.sh` で `.upstream/tacpendium/` に取得。`FETCH_EXIT=0`）。
- 書いたもの: 系列表 `docs/audits/scale-baseline.md` の 1 列（「観測 2 回目」）と、この報告。

## やったこと

```
$ OBSERVE_OUT=<scratchpad>/obs-prev bash scripts/observe-scale.sh 3840023   PREV_EXIT=0
$ OBSERVE_OUT=<scratchpad>/obs-now  bash scripts/observe-scale.sh HEAD      NOW_EXIT=0（dirty=0）
```

道具: gocyclo v0.6.0・scc 3.6.0（このセッションで `go install` した。系列表の「道具」と同じ版）。
前回の木を測り直した COUNTS は、系列表の「リファクタ後」の列とすべて一致した（物差しが変わっていないことの確かめ）。

### 1. COUNTS の差（前の列 `3840023` → いま `515cfdd`）

| 項目 | 前 | いま | 差 |
|---|---|---|---|
| Go prod ファイル / 行 | 42 / 9,783 | 47 / 11,336 | +5 / +1,553 |
| Go test 行 | 10,283 | 12,347 | +2,064 |
| Web prod ファイル / 行 | 58 / 4,779 | 62 / 5,217 | +4 / +438 |
| Web test 行 | 3,514 | 3,926 | +412 |
| gocyclo 関数数 | 272 | 321 | +49 |
| gocyclo 平均 | 5.47 | 5.36 | −0.11 |
| gocyclo 最大 | 45 | 37 | −8 |
| gocyclo 15 超え / 20 超え | 15 / 11 | 17 / 12 | +2 / +1 |
| scc Go Complexity | 4,096 | 4,923 | +827 |
| scc TypeScript Complexity | 817 | 892 | +75 |
| scc JavaScript Complexity | 98 | 98 | 0 |
| Go の試験関数 / Web 単体 / E2E（静的） | 287 / 211 / 24 | 334 / 239 / 29 | +47 / +28 / +5 |

`-1`（測れなかった）は無い。試験は行数・数とも増えた（減ったものは無い）。

この 2 か月に入ったもの（`git log 3840023..515cfdd`）: 起き攻めの表（`cmd/okitable`、11-29）、KA の「これは何？」（11-07）、告知の枠（12-17）、公開版 0.5.0・0.6.0 の取り込み（安全飛びの 4 つ目のモード・ラッシュ版・ジャンプ攻撃、12-19〜20）。

### 2. Go: 関数ごとの突き合わせ

`cyclo-sorted.txt` を「ファイルの位置 + パッケージ.関数名」で突き合わせた（どちらの回にも重複する鍵は 0）。値が動いた関数は 63 個（新規 51・消えた 2・増減 10）。

**増減した関数（10 個。すべて上流由来）**

| 関数 | 位置 | 前 → いま |
|---|---|---|
| `setplay.collectTargets` | `internal/service/setplay/service.go` | 21 → 25 |
| `setplay.searchDepth` | `internal/service/setplay/setplay.go` | 14 → 19（15 超えに入った） |
| `setplay.suggestTargets` | `internal/service/setplay/suggest_for_combo.go` | 12 → 15 |
| `seedgen.validate` | `internal/seedgen/generate.go` | 21 → 22 |
| `setplay.(*service).suggestFillerOnly` | 同 `service.go` | 11 → 12 |
| `setplay.moveTargetType` | 同 | 10 → 11 |
| `setplay.(*Proposal).setTarget` | 同 | 2 → 5 |
| `setplay.isRushTargetType` | 同 | 2 → 3 |
| `setplay.blockSafe` | `internal/service/setplay/refine.go` | 2 → 3 |
| `setplay.SuggestContext` | `internal/service/setplay/setplay.go` | 12 → 1（本体が新しい `SuggestContextWithStats`〔12〕へ移った） |

**消えた・移ったもの**: 前回の最大 `seedgen.resolveCharacterWith`（45、`generate_m2002.go`）は、上流の整理で `internal/seedgen/resolve_character.go` へ移り、6 に下がった（`(*charResolver).resolveLayerARow` 10・`resolveBaseRows` 8 などに分かれた）。最大が 45 → 37 になったのはこのため。

**新しい関数で 8 以上のもの**

| 関数 | 位置 | 値 | 由来 |
|---|---|---|---|
| `main.Scan` | `cmd/okitable/main.go:324` | 29 | **単体版だけ** |
| `main.Run` | `cmd/okitable/main.go:166` | 21 | **単体版だけ** |
| `main.CheckTable` | `cmd/okitable/main.go` | 12 | 単体版だけ |
| `main.EngineKey` | `cmd/okitable/main.go` | 8 | 単体版だけ |
| `seedgen.SpecialRushAliasSQL` | `internal/seedgen/generate_m5404.go` | 15 | 上流 |
| `setplay.SuggestContextWithStats` | `internal/service/setplay/setplay.go` | 12 | 上流 |
| `seedgen.M4317SeedColumnsSQL` | `internal/seedgen/generate_m4317.go` | 10 | 上流 |
| `seedgen.(*charResolver).resolveLayerARow` | `internal/seedgen/resolve_character.go` | 10 | 上流 |
| `seedgen.SeedColumnsSQL` / `SpecialRushRows` | `generate_m5404.go` | 9 / 8 | 上流 |
| `seedgen.(*charResolver).resolveBaseRows` | `resolve_character.go` | 8 | 上流 |

「由来」は、同じパスのファイルが取得した公開版（`fa1b1d8`）にあるか（`cmd/okitable/main.go` は無い。ほかの 10 ファイルはある）。

**閾値の出入り**（`-over 15` / `-over 20` の集合の差）: 入ったのは `main.Scan`・`main.Run`（20 超え）と `setplay.searchDepth`（15 超え）、出たのは `resolveCharacterWith`。20 超えの 12 件は、`gocyclo -over 20`（git 管理の `_test.go` 以外の `.go`）を直に回した件数 12 と一致した。

**単体版だけのコードで、前からある関数の値は 1 つも動いていない**（`movesdb`・`engine`・`cmd/precompute` は前回と同じ。`GenerateNameEN` 37・`buildNotation` 29・`CheckFile` 29・`buildCharacter` 26・`precompute.run` 24・`ParseQuery` 19）。

### 3. TS/JS: ファイルごとの突き合わせ（scc の Complexity）

値が動いたファイルは 16 個。**すべて単体版のファイル**（同じパスが公開版に無い）。

| ファイル | 前 → いま | 増えた理由（`git log` と diff で見た） |
|---|---|---|
| `web/src/lib/conditions.ts` | 108 → 117 | 安全飛びのモード（`uiModeOf`・URL の `mode=safe_jump` と古い `mode=filler&sj=` の両方の読み）、`special_rush`（0.5.0・0.6.0 の取り込み） |
| `web/src/lib/formState.ts` | 49 → 64 | 安全飛びのモードの検査（`validateForm` に分岐・`resolveSafeJumpKind`）。前の `safeJumpConditions` を `validateForm` に畳んだ |
| `web/src/components/App.tsx` | 74 → 82 | 計算の起点（`trigger`）・「例で試す」・告知の枠（11-07・12-17）。前回のリファクタで 89 → 74 にしたうち 8 を戻した。公開時点（83）よりはまだ下 |
| `web/src/components/ConditionsPanel.tsx` | 58 → 62 | 4 つ目のモード・KA の説明 |
| `web/src/components/Results.tsx` | 43 → 46 | |
| `web/src/lib/advantage.ts` | 18 → 23 | 0.6.0 の取り込み |
| 新規: `KaFigure.tsx`・`KaGuide.tsx`・`Announcements.tsx`・`announcements.ts` | — → 3・3・2・0 | |
| 試験: `web/edge/index.test.ts`・`web/e2e/setplay.spec.ts`・`App.test.tsx`・`conditions.test.ts`・`announcements.test.ts` | 29→33・20→32・17→19・9→10・新 3 | |

TS の上位は `conditions.ts` 117・`App.tsx` 82・`web/edge/index.ts` 68（動いていない）・`formState.ts` 64・`ConditionsPanel.tsx` 62。

## リファクタリングの候補（直すかは開発者が決める）

選び方は `docs/maintenance.md`「health」の 1〜3。上流由来（`service/setplay`・`seedgen`）は候補にしない。

1. **`cmd/okitable/main.go` の `Scan`（29）・`Run`（21）** — 前回から増えた単体版のコードで最大。`Scan` は実査すると、中のクロージャ `ask`・`perTarget`・`crossCheck` の分岐が外の関数の値に数えられている（gocyclo はクロージャを外の関数に足す）。KA ごとのループの本体も 3 つの目的（安全飛び・重ね・打撃投げ）を続けて書いている。案: エンジンと `code` を持つ小さな構造体に `ask`・`perTarget`・`crossCheck` をメソッドとして出し、目的ごとの判定を関数に分ける。表は `TestCommittedTable_Fresh` が実データで固定しているので、挙動を変えていないことは確かめやすい（ただし `go run ./cmd/okitable` は 7〜10 分）。
2. **`web/src/lib/formState.ts` の `validateForm`**（ファイルで 49 → 64。増え方が最大）— モード 4 つの検査が 1 つの関数の if/else と、`isSafeJump`・`fillerOnly`・`engineMode` の 3 つの派生値に分かれている。案: 「画面のモード → 計算のモード・当てる技を持つか」の対応を `conditions.ts` 側の小さな純関数にまとめ、モードごとの欄の検査を表にする。純関数なので単体の試験で守れる。
3. **`web/src/components/App.tsx`**（74 → 82）— 増え方は小さく、公開時点より下。今回は候補として残すだけ。前回見送った「`execute` を Hook に移す」は、`trigger` が pending に増えたぶん境界がさらに増えるので、引き続き見送りを勧める。
4. 前回から残っている候補（動いていない）: `movesdb` の `GenerateNameEN`（37）・`buildNotation`（29）・`CheckFile`（29）・`buildCharacter`（26）、`cmd/precompute` の `run`（24）、`engine.ParseQuery`（19）、TS の `conditions.ts`（117。最大）。

上流由来で高いもの（直さない。直すなら本家で）: `seedgen.GenerateAliasRewrite` 26、`setplay.collectTargets` 25（+4）、`setplay.buildFillerUnits` 24、`seedgen.validate` 22、`setplay.searchDepth` 19（+5）。

## 判断と理由

- **前回を `3840023` にした**: 系列表の最新列（`/audit_scale` の手順どおり）。
- **11 月の抜けは埋めない**: 過去のコミットも測れるが、系列表は「観測した回」を並べる表なので、測っていない月の列を後から作らない。推測: 間の値が要るなら `bash scripts/observe-scale.sh <commit>` でいつでも出せる。
- **列は 5 本**: 8 本以下なので古い列は消していない。

## 測れなかったもの・限界

- `-1` は無い。
- TS は関数ごとの値が無い（scc はファイルごと）。`validateForm` を候補にしたのは diff の実査による。
- 試験の数は静的に数えた数（実行した件数ではない）。アプリのコードを変えていないので、テストは回していない。

## 検査

報告を書いて 1 度コミットした後（`95c8831`）に `observe-scale.sh HEAD` をもう一度回し、COUNTS が観測の回（`515cfdd`）と一致することを確かめた（docs だけの変更なので、commit と日付以外は同じになるはず）。

```
$ OBSERVE_OUT=<scratchpad>/obs-re bash scripts/observe-scale.sh HEAD   RE_EXIT=0（commit=95c8831・dirty=0）
$ diff <515cfdd の COUNTS> <95c8831 の COUNTS>（commit・commit_date・raw の行を除く）   DIFF_EXIT=0（差 0 行）
$ git diff --stat 515cfdd
 docs/audits/scale-baseline.md                   |  40 ++++----
 docs/progress/2026-12-20-health-scale-report.md | 129 ++++++++++++++++++++++++
 2 files changed, 149 insertions(+), 20 deletions(-)
```

系列表の 40 行は 20 行の表に 1 列を足した分（行の置き換え）。アプリのコード・試験は変えていない。

## 次回

`/audit_scale 515cfdd`（2027-01 中）。候補 1・2 を直すなら `/maint health <内容>`。
