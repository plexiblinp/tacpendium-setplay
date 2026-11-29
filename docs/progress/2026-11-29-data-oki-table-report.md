# 2026-11-29 data: 起き攻めの成否の表を本リポジトリで作る（`cmd/okitable`・`data/derived/oki.json`）

- 種類: `data`（新しい派生データ）。開始コミット `4bb8d48`（PR #34 のブランチの先頭）。ブランチ `claude/beautiful-babbage-jm17hf`。
- 依頼（開発者 2026-11-29）: 表を使う側のサービス（開発者の別のリポジトリ。非公開）にある表の生成プログラムを、本リポジトリへ移す。以後は本リポジトリが表の正本になり、使う側はコミットを固定して JSON を写すだけになる。
- 入力: 開発者が添付した引き継ぎの一式（生成プログラム `main.go`、比べる基準の表 `oki.json`〔sha256 `e88a65fc…fc11b`〕、引き継ぎの文書）。使う側は非公開なので、ここに持ち込んだのは、移すコード・表の形・目的の読み方・確かめ方だけ。

## やったこと

- **`cmd/okitable`**（`main.go`・`main_test.go`）: 添付の `main.go` を元にした。主な違いは次の 3 つ。
  - **当てる技の候補**: 添付の版は、moves DB の列を読んで自動列挙の条件（種別・発生と持続・`fastestUnreachable`・単独で出せない技・through 以外の派生技・ダメージ）を書き写していた。本リポジトリでは `internal/service/setplay` の `ProjectCandidates` で選ぶ。これはエンジンの自動列挙と同じ `collectTargets` を呼ぶので、条件を書き写さない。
    - 打撃は既定の種別、投げは `target_types=throw` のクエリを `engine.ParseQuery` で解釈して渡す。
  - **自動列挙との突き合わせは残した**（打撃・投げの両方。自動列挙が切れていない KA で、当てる技の集合が違えば止まる）。
  - **書き方**: 表のファイルを直接書く。`engineKey` とキャラの `calcFingerprint` が今の表と同じキャラは使い回す。書く前に表の形と不変条件を検査し、違反があれば書かない。
  - 使い方は `-all`（全部）・`-chars`（そのキャラは必ず）・`-out`・`-root`・`-max-ka`。
- **`data/derived/oki.json`**: 表（32 キャラ・KA 0〜100）。sha256 `45217e56a926efba76144ac9c5f8ecff9b016f1d0d0368c0bcc701b96c9fd98f`。
- **ライセンス**: 層 B（CC-BY-SA-4.0）。`data/**` に入るので `REUSE.toml` の表は変えていない。層 B の注記に置き場を書き足し、`scripts/check-licenses.py` の代表パスに `data/derived/oki.json` を足した。
- **差分実行**: `cmd/` が変わったので `verify-plan.py ack --none` を 2 回記録した（生成と試験。どちらも engine・internal を変えず、サイト・WASM・本家の正解の突き合わせの経路を使わないため）。
- **docs**:
  - 新しい頁 `docs/oki-table.md`（表の意味・回し方・形・検査）。
  - `docs/precompute.md` から案内。
  - 作り直しの手順を `docs/maintenance.md`（data）と `.claude/commands/sync_upstream.md` §3 に足した。

## 確かめ方（依頼の順番どおり）

### 1. `dda510e`（Tacpendium `71c8d7a`）の時点で作り、添付の表と比べた

- `dda510e` の worktree を作り、`cmd/okitable` だけを写して `go run ./cmd/okitable -all` で作った（worktree の差分は `?? cmd/okitable/` だけ）。
- 結果: `GEN_EXIT=0`。32 キャラとも突き合わせで止まらなかった。
- 添付の `oki.json` の `characters` と比べた: **32 キャラ・9,696 マス（32 × 3 目的 × 101）で違うマス 0**。
  - `calcFingerprint`・`safeJump` も全部同じ。`characters` を JSON として比べても同じ。
  - 違うのは表の頭だけ: `setplayCommit` が無い（下の判断）、`engineKey` の値（定義を変えた）。
- 比べたスクリプトが違いを拾うことも確かめた（AGENTS §8-4）。複製の 1 マス（alex の `oki_strike_throw` KA 18）を反転すると `diff 1` と出る。
- **したがって、移したことによる違いは無い**（候補を書き写す形から、エンジンの関数で選ぶ形に変えても、結果は 1 マスも変わらない）。

### 2. 最新の版で作り直した

- 「最新」は本リポジトリの今の版（`4bb8d48` ＋ `cmd/okitable`）。Tacpendium はまだ `71c8d7a`。
- `dda510e` との差は PR #34 の分（Go の依存の sqlite・Node・CI）だけ。エンジンと技データは同じ。
- 結果: `GEN_EXIT=0`。`characters` は 1 のときと同じで、違うマスは 0（`engineKey` だけが違う。コードの置き場の中身に `cmd/okitable` の手直しが入ったため）。
- **データの更新による違いも、いまは無い**。
- ★**公開版 tacpendium に新しい版 `3a4e5a6` がある**（`bash upstream/watch.sh` が `EXIT=1`・変化あり 52 ファイル）。
  - 中身には `internal/service/setplay` の `service.go`・`cancel.go`・`setplay.go` と、新しい試験 `search_prune_test.go` がある。計算に効く変更の見込み。
  - 取り込みは別の作業（`/sync_upstream 3a4e5a6…`。1 セッション＝1 作業）なので、ここではしていない。
  - 取り込むとエンジンが変わるので、`TestCommittedTable_Fresh` が赤になる。表を作り直し、変わったマスを報告に書く（手順に足した）。
  - `upstream-watch.yml` の失敗の通知が開発者に届いているはず。

### 3. 生成の所要（参考。判断に使った値）

- 全キャラ `-all`: 1 回目（`dda510e`）は `real 8m42s`。2 回目は時間を取っていない。どちらもほかの重い処理は並べていない（手元 4 コア）。
- 低い KA だけ全キャラ（直列）: KA 0〜40 が 3.6 秒、0〜50 が 8.2 秒、0〜60 が 27.4 秒、0〜70 が 99.7 秒。同じ試験の中で続けて測った（AGENTS §8-6）。

## 検査（AGENTS §8。出力はファイルへ書き、`EXIT=` と件数で判定）

```
$ gofmt -l internal engine cmd                       出力 0 行
$ go vet ./...                                       GOVET_EXIT=0
$ go test -count=1 -v ./...                          GOTEST_EXIT=0  PASS 446 / FAIL 0 / SKIP 0（突き合わせた条件 5376・不一致 0）
$ go test -count=1 -v ./cmd/okitable                 （上に含む）ok  10 本＋サブテスト 37
$ python3 -I scripts/ci/verify-plan.py check         見張るコード 6 か所: 記録と一致 / 違反: 0 件
$ python3 -I scripts/check-licenses.py               LIC_EXIT=0  違反: 0 件
$ python3 -I scripts/check-private-refs.py           PRIV_EXIT=0  違反: 0 件
$ python3 -I scripts/check-deploy-workflow.py        違反: 0 件
$ bash scripts/check-actions-pinned.sh               違反: 0 件
$ go run ./cmd/okitable                              EXIT=0  キャラ 32(計算 0・使い回し 32)→ sha256 同じ
$ go run ./cmd/okitable -chars ryu                   EXIT=0  キャラ 32(計算 1・使い回し 31)→ sha256 同じ
$ go run ./cmd/okitable -chars nobody                EXIT=1  キャラ "nobody" は data/moves に無い
```

- Go の試験は 399 → 446（`--- PASS` の行の数）。`cmd/okitable` の 10 本と、そのサブテスト（`CheckTable` の 5・全キャラの 32）が増えた。ほかは変えていない。
- Web は変えていないので回していない。

### 試験（`cmd/okitable`）と、わざと壊して赤になることの確認（AGENTS §8-3）

壊し方はどれもビルドが通る形。確かめた後、元に戻したことを `cmp` で確かめた。

| 試験 | 見ること | 壊し方 → 結果 |
|---|---|---|
| `TestCommittedTable_Fresh` | 表が今のコード・データのもの（engineKey・tacpendiumCommit・キャラ・calcFingerprint・safeJump・定まった項目） | 表の ryu の `calcFingerprint` を書き換える → `EXIT=1`・この 1 本が FAIL |
| `TestCommittedTable_Invariants` | 形と不変条件「`oki_strike_throw` が `o` なら `oki_meaty` も `o`」 | 表の alex KA 4（打投が `o` の最初の KA）の `oki_meaty` を `x` に → `EXIT=1`・この 1 本が FAIL |
| `TestCheckTable_FindsViolations` | 検査そのもの（違反の 5 通りが 1 件ずつ出る） | 合成の表で常に確かめる |
| `TestScan_AllCharsPrefixMatchCommitted` | 全キャラの KA 0〜50 を計算し直し、表の先頭と同じ | 表の zangief の `oki_safe_jump` KA 50 を反転 → `EXIT=1`・`…/zangief` が FAIL |
| `TestScan_MatchesCommitted` | 計算 → 表の配線（alex の KA 0〜30）と決定性（2 回で同じバイト列） | 繋ぎの鍵に当てる技を混ぜる → `EXIT=1`・FAIL（got が全部 `x`） |
| `TestScan_StopsWhenTargetRuleBreaks` | 候補の条件から `fastestUnreachable` の除外を外すと、打撃の突き合わせで止まる | 突き合わせを無効にする → `EXIT=1`・この 1 本と下の 1 本が FAIL（「止まらなかった」） |
| `TestScan_StopsWhenThrowRuleBreaks` | 投げの候補に打撃の技を混ぜると、投げの突き合わせで止まる | 同上 |
| `TestEngineTargets_SplitsStrikesAndThrows` | エンジンの関数で選んだ候補が、打撃と投げに分かれる | — |
| `TestEngineKeyDirsCoverDeps` | engineKey に入れる置き場が、`go list -deps` の使うパッケージと一致する | 置き場から `internal/model` を消す → `EXIT=1`・この 1 本が FAIL |
| `TestRun_ReusesUnchanged` | 変わっていなければ計算 0 件・同じバイト列 | 使い回しを無効にする → `EXIT=1`・この 1 本が FAIL |

- 候補の条件を外したときの止まり方は、引き継ぎの文書が書くものと同じだった。
  - 文: `alex KA 4: 打撃の候補がエンジンの自動列挙と違う(自動 [crouching_light_kick crouching_light_punch standing_light_punch] / 技ごと [crouching_light_kick crouching_light_punch jumping_light_punch standing_light_punch])`
- 最初の 2 つの壊し方は無効だったので、やり直した。
  - 突き合わせの呼び出しを消す形は、変数が使われずビルドエラーになった。
  - 繋ぎの鍵に `|` を含める形は、打撃と投げで同じように変わるので結果が変わらなかった。

## 判断と理由

### 表を CI で作るか、手元で作るか → **手元で作ってコミットする。CI は「古くないか」と KA 0〜50 の中身を見る**

- 案:
  - (a) CI で毎回作る（約 9 分。job の時間が倍以上になる）。
  - (b) CI の差分実行（`verify-plan.py` に種類を足し、変わったキャラだけ）。
  - (c) 手元で作ってコミットし、CI は検査だけ。
- **(c) を選んだ**。理由:
  - 表の中身は、エンジンと技データ（`data/moves`）だけで決まる。どちらかが変わる時は、もともと手元の作業（`/sync_upstream`）でコミットする。
  - `data/moves` も手元の `cmd/movesdb` で作ってコミットしている。同じ扱いにした。
  - (b) はキャッシュがブランチ単位で、main はブランチのキャッシュを読めない。マージの後の main で全部回し直しになる（`docs/precompute.md` の限界）。仕組みの追加の割に得が小さい。
- CI の守り（`go test ./cmd/okitable`、Go の job の中で約 10 秒）:
  - `TestCommittedTable_Fresh`: コードかデータが変わったのに作り直していなければ赤。
  - `TestScan_AllCharsPrefixMatchCommitted`: 全キャラの KA 0〜50（1 行 101 マスのうち 51）を計算し直して比べる。手での書き換えや計算のずれを見つける。
- **限界**: KA 51〜100 のマスは CI で計算し直さない。作り直したときの PR の表の差分で見る。KA 60 まで広げると約 27 秒、70 で約 100 秒（直列）。
- AGENTS §8-12「生成物（事前計算 JSON・公開サイト）は CI からだけ出す」との関係:
  - 推測: §8-12 は、配信する物（サイトの `dist`・`build/site-data`）を手元から上げないための規約と読んだ。
  - この表はリポジトリの `data/` にコミットするデータで、サイトには配らない。`data/moves` と同じ扱いにした。
  - 読む側はコミットを固定して写すので、PR の差分とマージが関門になる。
  - 規約の読み方が違えば、(b) へ切り替える。

### 置き場とファイル名 → `data/derived/oki.json`

- 引き継ぎの文書の例のまま。
- `data/` の下は層 B（`data/**`）に入り、REUSE の表を増やさずに済む。
- `derived/` は、取り込んだデータ（`moves/`・`overrides/`）と、計算の結果を分けるため。

### `setplayCommit` → **表から外した**

- 入れると、「表を作ったときのコミット」は表をコミットした時点でずれる。作り直すたびに中身が変わり、決定的でなくなる。
- 読む側（引き継ぎの文書 §3）は `setplayCommit` を「取り込んだ版の記録」にしか使わない。写した側が、写した setplay のコミットを自分で記録すれば足りる。

### `engineKey` → 定義を変えた（読む側は中身を見ない）

- 定義: `cmd/okitable` が使うこのモジュールのパッケージ（`engine`・`internal/model`・`internal/repository/setplay`・`internal/service/setplay`）と、`cmd/okitable` 自身の `.go`（テストを除く）の中身と、`maxKa` の sha256。
- `logic-version.json` の木のハッシュは使わなかった。理由:
  - 木は `internal` 全体（取込の道具を含む）と `cmd` 全体なので、表に関係ない変更でも変わる。
  - 木の値は `ack` の時にしか更新されない。
- 置き場の一覧の漏れは `TestEngineKeyDirsCoverDeps` が見る。
- go.mod の依存の版は入れていない。表を作るコードは標準ライブラリだけを使う（`go list -deps` で、このモジュールの外は標準ライブラリだけ）。

### 新しいキャラを表に入れる時期

- moves DB に入った時点で表にも入る（キャラの集合が moves DB と違うと `TestCommittedTable_Fresh` が赤）。
- moves DB は配信から 2 週間たってから取り込むので、表も同じ方針になる。

### 規約と引き継ぎの文書の食い違い

- 添付の `main.go` のコメントには、使う側の要件・決定の番号が書いてあった。AGENTS（と開発者の注意）に従い、本リポジトリのコードと docs には写していない。
  - 移したのは、計算の問い合わせ方・目的の読み方・突き合わせの説明だけ。
  - 検索: 使う側のリポジトリ名・決定の番号・要件の番号の語で `cmd/okitable`・`docs/`（今回の変更）・`REUSE.toml`・`data/derived` を検索して 0 件（`EXIT=1`）。
- 引き継ぎの文書 §4 にある「KA ＝ 安全飛びの値を `o` にするのは推測で足した規則」は、そのまま docs に書いた。理由は、エンジンが remain ≥ KA で 0 件を返すため。
  - 推測: 繋ぎ無しでそのまま飛べば安全飛びになる、という読みは妥当。ただしゲームで確かめてはいない。
- ほかに規約と食い違う点は無かった。添付のコードは標準ライブラリと `engine` だけを使い、本リポジトリの依存の規約（AGENTS §5）に収まる。

## 表の中身（参考）

| 目的 | `o` | `x` | `?` |
|---|---|---|---|
| `oki_meaty` | 3,130 | 102 | 0 |
| `oki_safe_jump` | 1,253 | 1,957 | 22 |
| `oki_strike_throw` | 2,747 | 485 | 0 |

- `?` の 22 マスは全部 `oki_safe_jump` の KA 67〜97（aki・cammy・dhalsim 14・kimberly・lily 5）。繋ぎだけの問い合わせが、エンジンの安全上限で切れたマス。
- `safeJump` の値が無いキャラは 0。

## 残課題・既知の問題

- 公開版 tacpendium `3a4e5a6` の取り込み（別の作業）。取り込んだら表を作り直す。エンジンの変更なので全キャラで約 9 分。
- KA 51〜100 は CI で計算し直さない（上の限界）。
- この作業は PR #34（Node 22.23.5・Dependabot の取り込み。未マージ）と同じブランチに積んだ（ブランチは 1 本の指定のため）。#34 にそのまま入る。
- Dependabot #33 は #35（5 つの更新）に置き換わった。#34 は #33 の 3 つを取り込んだもの。#35 の残りは次の security の作業で見る。

```
$ git diff --stat 4bb8d48   # この報告を含む
 .claude/commands/sync_upstream.md                 |   1 +
 REUSE.toml                                        |   2 +
 cmd/okitable/main.go                              | 590 ++++++++++++++++++++++
 cmd/okitable/main_test.go                         | 305 +++++++++++
 data/derived/oki.json                             | 426 ++++++++++++++++
 docs/maintenance.md                               |   1 +
 docs/oki-table.md                                 |  96 ++++
 docs/precompute.md                                |   2 +
 docs/progress/2026-11-29-data-oki-table-report.md | 197 ++++++++
 scripts/check-licenses.py                         |   1 +
 scripts/ci/logic-version.json                     |  22 +-
 11 files changed, 1642 insertions(+), 1 deletion(-)
```

## 表を使う側が取り込むのに要る情報

- **表のファイル**: `data/derived/oki.json`（リポジトリ `plexiblinp/tacpendium-setplay`）。
- **表を作ったコミット**: `25e1538`。`567148e` で試験を足したが、表のバイト列は同じ。
  - main へマージした後は、main のコミットのどれかから写す。表は、そのコミットの `go test ./cmd/okitable` が緑なら、そのコミットのコード・データから作ったもの。
- 表の sha256: `45217e56a926efba76144ac9c5f8ecff9b016f1d0d0368c0bcc701b96c9fd98f`。
- **中身**: `characters` は、添付の基準の表（sha256 `e88a65fc…fc11b`）と 1 マスも違わない。`tacpendiumCommit` も同じ（`71c8d7a28432191f3542c2e9ee27edd240aca3a5`）。`maxKa`（100）・`source`・`license`・`attribution` も同じ。
- **JSON の形の変更点**:
  1. `setplayCommit` を**外した**。写した setplay のコミットは、写す側で記録する。
  2. `engineKey` は**値と定義が変わった**（上の判断。読む側は中身を見ない前提）。
  3. ほかのキーと形（`characters.<code>.calcFingerprint`・`safeJump`・`purposes` の 3 つ・101 文字・`o`/`x`/`?`）は同じ。
  4. ファイルの書き方: 2 字下げ・キーは昇順・末尾に改行。添付の表と同じ書き方で、違いは上の 2 点だけ。
- 写すときに確かめるとよいこと: `tacpendiumCommit` が使う側の技データと同じか、技の識別子がキャラごとに一致するか（引き継ぎの文書 §7 のとおり使う側に残す検査）。
