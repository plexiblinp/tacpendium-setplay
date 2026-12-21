# 2026-12-20 health: cmd/okitable の Scan を分ける（gocyclo 29 → 9）

- 種類: `health`（挙動を変えないリファクタリング）。開始コミット `53f4aaa`（同じ日の観測〔`2026-12-20-health-scale-report.md`〕の後）。ブランチ `claude/jolly-babbage-orlucn`。
- 開発者の指示（2026-12-20）: 観測の報告の候補 1「`cmd/okitable` の `Scan`」を直す。
- 対象は単体版だけのコード（`cmd/okitable/main.go` は公開版 tacpendium に無い）。上流由来のコードは触っていない。
- 利用者に見える変更は無い（サイト・ローカル版は起き攻めの表を使わない。`docs/oki-table.md`）。更新履歴には足さない。

## やったこと

`Scan` の中にあったクロージャ 3 つと、KA ごとのループの本体を、小さな構造体 `scanner`（エンジン・キャラの code・当てる技の候補・安全飛びの値）のメソッドに出した。

| 前（`Scan` の中） | 後 |
|---|---|
| クロージャ `ask` | `(scanner).ask` |
| クロージャ `perTarget`（戻り値 4 つ） | `(scanner).perTarget` → `targetScan{fillers, hit, all}` |
| クロージャ `crossCheck` | `(scanner).crossCheck` |
| ループ内の安全飛びの `switch` | `(scanner).safeJumpAt` |
| ループ内の打投（打撃・投げの技ごとの問い合わせ・突き合わせ・共通の繋ぎ探し） | `(scanner).strikeThrowAt` と純関数 `sharesKey` |
| ループ内の局所変数 `limit` | パッケージの `queryLimitText` |

`Scan` に残したのは、読み込み・候補の選択・KA のループ・重ね（`oki_meaty`）の 1 行・結果の組み立て。重ねの自動列挙の結果は打撃の候補の突き合わせにも使うので、ループで 1 回だけ問い合わせて `strikeThrowAt` へ渡す（問い合わせの順と回数は前と同じ）。目的の読み方の長いコメントは `Scan` に残した。

gocyclo（`cmd/okitable/main.go`）:

| 関数 | 前 | 後 |
|---|---|---|
| `Scan` | 29 | 9 |
| `(scanner).strikeThrowAt` | — | 7 |
| `(scanner).perTarget` | — | 6 |
| `(scanner).safeJumpAt` | — | 5 |
| `(scanner).crossCheck` | — | 4 |
| `sharesKey`・`(scanner).ask` | — | 3・3 |

scc のファイルの Complexity は `main.go` 146 → 150（ファイル全体の分岐はほぼ同じ。狙いは 1 関数への集中を減らすこと）、Code 490 → 512 行。

試験（`cmd/okitable/main_test.go`。+2 関数）:
- `TestSharesKey`: 打投の判定（共通の繋ぎがある／無い／片方が空／値が false の鍵を数えない）。
- `TestSafeJumpAt_WithoutQuery`: エンジンに問い合わせずに決まる安全飛びの 3 つの場合（値が無い → `?`、KA ＝ 値 → `o`、KA < 値 → `x`）。`e` を nil にしてあり、問い合わせればパニックする。
- 既存の `TestScan_MatchesCommitted`・`TestScan_AllCharsPrefixMatchCommitted`（全キャラの KA 0〜50）・`TestScan_StopsWhen*RuleBreaks`（打撃・投げの突き合わせ）は変えずに通した。

### 表の作り直し（挙動が同じことの確かめ）

`engineKey` には `cmd/okitable` 自身の `.go` が入るので、コードを変えると `TestCommittedTable_Fresh` が赤になる（`docs/oki-table.md`）。全キャラを作り直し、前の表と突き合わせた。

```
$ time go run ./cmd/okitable -all      REGEN_EXIT=0  キャラ 32(計算 32・使い回し 0)  real 8m8.679s（4 コア。ほかの処理と並行したので時間は参考）
$ python3（前後の oki.json を JSON で比べる）
keys differ: ['engineKey']
characters equal: True 32
$ git diff --stat -- data/derived/oki.json
 data/derived/oki.json | 2 +-        （engineKey の 1 行だけ）
```

**32 キャラ × 3 目的 × KA 0〜100 がすべて同じ**（安全飛びの値・`calcFingerprint` も同じ）。起き攻めの表を写して使うサービスへの連絡は要らない（`engineKey` は読む側が中身を見ない値）。

### 計算に効くコードの記録

`scripts/ci/verify-plan.py check` が「見張るコード（`cmd`）が記録と違う」で `EXIT=1`（開始コミットでは `EXIT=0`）。`cmd/okitable` はサイト・WASM・オラクルの計算に関わらないので、`ack --none` で記録した（理由: Scan を分けただけ・表の characters が同一）。記録の後 `check` は `EXIT=0`・違反 0 件。

## 判断と理由

- **構造体＋メソッドにした**: クロージャのまま外の関数に置くと、gocyclo はクロージャの分岐を外の関数に数える（29 の大半はこれ）。値の受け渡し（エンジン・code・候補）が 4 つあるので、引数で回すより構造体にまとめた方が読みやすいと判断した。
- **`perTarget` の戻り値を構造体にした**: 前は `(fillers, hit, all, err)` の 4 つで、呼ぶ側に `st, stHit, stAll` のような変数が並んでいた。
- **`Run`（21）は今回は触らない**: 指示は `Scan` だけ。`Run` は並列の計算・使い回し・書き出しが 1 関数にあり、20 超えのまま残る（次の候補）。
- **値の受け手は値型（`scanner`）**: 状態を書き換えるメソッドが無いため。

検討した案: (a) 目的ごとに KA のループを 3 本に分ける。重ねの自動列挙を打撃の突き合わせにも使っているので、分けると問い合わせが増えるか、結果を持ち回る必要がある。問い合わせの順と回数を変えないために 1 本のループのままにした。(b) クロージャを残して名前付き関数に出すだけ。引数が 5〜6 個になるので採らなかった。

## 検査（AGENTS §8）

新しい試験は、1 つずつ壊して赤くなることを確かめた（型・ビルドが通る壊し方。戻した後 `diff -q` で一致）:

| 壊し方 | 結果 |
|---|---|
| `sharesKey` を「鍵があるか」（`_, ok := b[k]`）で見る | `EXIT=1`・pass 1 / fail 1（「値が false の鍵は数えない」） |
| `safeJumpAt` の KA < 値を `?` にする | `EXIT=1`・pass 1 / fail 1（「KA が値より小さい」） |

突き合わせ（`crossCheck`）の配線は、既存の `TestScan_StopsWhenTargetRuleBreaks`・`TestScan_StopsWhenThrowRuleBreaks` が見ている（どちらも緑のまま通った）。

全体（出力はファイルへ書き、`EXIT=` と件数で判定。Go 1.26.12）:

```
$ gofmt -l .（.upstream を除く）                 出力 0 行
$ go vet ./...                                   VET_EXIT=0
$ go test -count=1 ./...                         GOTEST_EXIT=0（ok 14 パッケージ。cmd/okitable 50.999s）
$ go test -count=1 -v ./...                      GOTEST_V_EXIT=0  --- PASS 498 / --- FAIL 0 / --- SKIP 0
$ go test -count=1 -v ./cmd/okitable             OKI_EXIT=0  --- PASS 49 / --- FAIL 0
$ python3 scripts/ci/verify-plan.py check        VP_EXIT=0（違反 0 件。ack の後）
$ python3 -I scripts/check-private-refs.py       PRIVATE_REFS_EXIT=0（違反 0 件）
$ bash scripts/observe-scale.sh HEAD（5de0a36）  OBS_EXIT=0
```

Web は変えていないので、`tsc`・`vitest`・`pnpm build`・E2E は回していない。

観測（系列表に「リファクタ後 2」の列を足した。前の列は同じ日の「観測 2 回目」`515cfdd`）:

| 項目 | 観測 2 回目 | リファクタ後 2 |
|---|---|---|
| gocyclo 関数数 | 321 | 327 |
| gocyclo 平均 | 5.36 | 5.29 |
| gocyclo 15 超え / 20 超え | 17 / 12 | 16 / 11 |
| scc Go Complexity | 4,923 | 4,936（試験 +9・`main.go` +4） |
| Go の試験関数（静的） | 334 | 336 |

20 超えは公開時点と同じ 11 件に戻った（`main.Scan` が抜けた）。

```
$ git diff --stat 53f4aaa   # 報告を書く前。報告のコミットでこの報告が 1 本足される
 cmd/okitable/main.go          | 206 +++++++++++++++++++++++++-----------------
 cmd/okitable/main_test.go     |  47 ++++++++++
 data/derived/oki.json         |   2 +-
 docs/audits/scale-baseline.md |  40 ++++----
 scripts/ci/logic-version.json |  12 ++-
 5 files changed, 201 insertions(+), 106 deletions(-)
```

試験は消していない（`cmd/okitable` の試験関数 +2）。

## 残課題

- `cmd/okitable` の `Run`（21）。並列の計算・使い回しの判定・書き出しを分ければ下がる。直すときも表の作り直し（約 8 分）で同じことを確かめられる。
- 観測の報告の候補 2（`validateForm`）と、前からの候補（`movesdb` の 4 関数・`precompute.run`・`ParseQuery`・`conditions.ts`）。

## 配信・PR・タグ

- 配信物は変わらない（`cmd/okitable` と `data/derived/oki.json` はサイト・ローカル版に入らない）。マージ後の「Cloudflare へ出す」は中身が変わらないので急がない（ただし承認待ちを残すと後の deploy が止まる）。
- ローカル版のタグは要らない。
- PR は頼まれたら作る。
