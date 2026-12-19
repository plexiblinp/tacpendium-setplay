# 公開版 tacpendium 3a4e5a6（0.5.0）の取り込み（第 1 部: エンジン ／ 第 2 部: 安全飛びのモード・探索の上限・条件パネル）

開始コミット: `a39ee44`（作業ブランチ。main `3418d34` ＋引継ぎ文書）。第 2 部は `d217d2c`（第 1 部のコミット）から。`upstream/tacpendium.lock` は第 2 部の終わりに `3a4e5a6` へ動かした。

## 前提

- 開発者の指示（2026-12-19）: 「非公開版を見てロジック等の取り入れを始めて欲しい。データは公開版を待つ。」
- これに従い、本家 combomgr を読み取り専用で clone して読んだ（AGENTS §0 の例外。`register_repo_root` はしていない＝本家の規約は読み込んでいない）。
- データの取込元は今までどおり公開版だけ（HANDOVER D2）。本家から写したのは**コードの判定だけ**で、データは写していない。
- `/sync_upstream` の手順書には「本家は読まない」とあるが、上の開発者の指示を優先した（逸脱として記録する）。

## 分類（`bash upstream/watch.sh 3a4e5a6` の 52 ファイル）

| 分類 | ファイル | 扱い |
|---|---|---|
| エンジン | `internal/service/setplay/setplay.go`・`cancel.go` | **取り込んだ**（どちらも 0.4.0 と単体版がバイト同一だったので、0.5.0 の版をそのまま写した） |
| エンジン | `service.go`・`suggest_for_combo.go`（節数の上限 `engineNodeCap`・`TruncatedReason`） | **まだ取り込まない**（取り込み方 (b)。利用者に見える変化があるので、開発者に案を出す） |
| 本家テスト | `cancel_test.go`（重い入力の差し替え） | 取り込んだ |
| 本家テスト | `search_prune_test.go` | エンジン単体の 4 本を取り込んだ。DB とサービスの上限を使う残りは取り込まない（単体版にサービスの上限が無いため） |
| 本家テスト | `suggest_for_combo_branches_test.go` | 取り込まない（`runEngine` の形の変更だけで、(b) と一緒に入れる） |
| 画面・文言 | `web/src/features/setplay/*`・`web/src/locales/*`（安全飛びを 4 つ目のモードに、条件パネルの形、`advantage.ts`） | **まだ取り込まない**（本家 M54-01・M54-02。利用者に見える仕様の変更なので、開発者に案を出す） |
| 単体版に関係ない | `internal/api/setplay/dto.go`（API の `truncatedReason`）、`internal/model/input_limits*`（コンボ・セットプレイ保存の字数）、`internal/seedgen/feature*`・`migrations/000016_create_move_features`（技の特徴の文の別表。DDL だけ）、`internal/migrationpin/applied.sha256` | 取り込まない。API・保存・特徴検索は単体版に無い。`seedgen/csv.go`・`model.go` の特徴の列は、CSV に特徴の列が入ったときに要る見込み（今の公開版の CSV には無い） |
| データ | なし（0.5.0 は `character_data/` も `migrations/*_data_*` も変えていない。新キャラも無い） | — |

## 取り込んだもの

### 1. 探索の上限側の枝刈り（公開版 0.5.0。本家 M54-03 の (a)）

- `setplay.go` を 0.5.0 の版にした。中身は 3 つ。
  - `searchDepth` の上限側の枝刈り: 最大の技を残りの手数ぶん重ねても受理帯に届かない部分木を切る。
  - `Options.MaxNodes`・`SearchStats`・`SuggestContextWithStats`: 節数の上限の仕組み。既定は 0（上限なし）で、単体版はまだ使わない。
  - コメント。
- **結果を変えない**ことの確かめ:
  - 合成の 3000 件で、枝刈りの有無の結果が同一（`TestUpperPrune_SameResults_Synthetic`。1408 件で節が減った）。
  - 本家の正解（`engine/testdata/upstream_oracle.json`、0.4.0 で生成）との適合性試験が緑。
  - 起き攻めの表を全 32 キャラ・KA 0〜100 で作り直し、`characters` は全マスが前と同一。変わったのは `engineKey` だけ。
- 本家の followup の「要確認 2 点」は、(a) では起きない。
  - (1) 適合性試験の不一致は、片方だけが上限を持つときの話で、(a) は上限を使わない。
  - (2) `standalone_oracle_test.go.txt` は、lock を 3a4e5a6 に動かすときに正解の再生成で確かめる（今回は lock を動かしていない）。

### 2. 当てる技の種別 `special_rush`（本家 main の M54-04 から。判定だけ）

- `service.go`: `TargetTypeSpecialRush = "special_rush"` を足した。
  - 元技が必殺技（弾・非弾を分けない）のラッシュ版を、この種別にする。
  - ラッシュ種別なので、派生（`is_derived`）の除外を外す（`isRushTargetType`）。
  - 繋ぎには、種別で絞らずに入る（既存のゲートのまま）。
- **単体版の挙動は変わらない**。
  - 今のデータには、元技が必殺技のラッシュ版の行が無い（本家で足した 659 行は公開版にまだ無い）。
  - 画面の種別の選択肢（`web/src/lib/conditions.ts` の `TARGET_TYPE_ORDER`）にも足していない。共有 URL の `types=special_rush` は今までどおり拒否する。
  - 起き攻めの表が同一だったのは、この変更を入れた後の計算。
- 試験 `special_rush_test.go`: 本家の `service_m5404_test.go` のうち special_rush の 3 本を移した。
  - **ジャンプ攻撃を当てる技にする規則（M54-04 の後半）は移していない**。本家が M69-02 で直している途中で、連絡でも「後にするか外して」とされているため。

## 検証（手元。Node 22.24.0・Go 1.26.12。出力はファイルへ書いて判定）

```
python3 scripts/ci/verify-plan.py ack --all --reason "…"   ACK_EXIT=0(kinds oracle・wasm、全キャラ)
python3 scripts/ci/verify-plan.py check   VP_EXIT=0  違反: 0 件
gofmt -l .(空なら 0)                   GOFMT_EXIT=0
go vet ./...                            VET_EXIT=0
go test -count=1 -v ./...               GOTEST_EXIT=0  PASS=453 FAIL=0 SKIP=0
go run ./cmd/okitable                   OKI_EXIT=0  キャラ 32(計算 32・使い回し 0)
pnpm assets / vitest --run              ASSETS_EXIT=0 / VITEST_EXIT=0  Tests 254 passed (254)
pnpm build / scripts/local/build.sh     BUILD_EXIT=0 / LOCAL_BUILD_EXIT=0
pnpm e2e                                E2E_EXIT=0  37 passed
node --test scripts/wasm/wasm.test.mjs  WASM_EXIT=0  pass 6 / fail 0
check-licenses / check-private-refs     EXIT=0  違反: 0 件
```

- Go の PASS は前回の 446 から 453 に増えた（枝刈りと節数の 4 本、special_rush の 3 本）。
- わざと壊して赤くなることを確かめた（AGENTS §8-3）。どちらも元に戻してから上の緑を取った。
  - 枝刈りの条件を `> band` から `> band-1` にした → `TestUpperPrune_SameResults_Synthetic` が赤。
  - `moveTargetType` の `case model.MoveCategorySpecial` を消した → `TestMoveTargetType_SpecialRush`・`TestService_SpecialRushTargetType` が赤。
- 最初の `go test` は `cmd/okitable` の 2 本が赤だった（`TestCommittedTable_Fresh`・`TestRun_ReusesUnchanged`）。原因は起き攻めの表の `engineKey` が古いことで、表を作り直して緑になった。
  - 表の作り直しを 1 度途中で止めて、やり直した。`service.go` を後から変えたためで、表を書く前に止めたので中間の表は無い。

## 変更の量

```
git diff --stat a39ee44
 data/derived/oki.json                         |   2 +-
 internal/service/setplay/cancel.go            |   2 +-
 internal/service/setplay/cancel_test.go       |  12 +-
 internal/service/setplay/search_prune_test.go | 172 ++++++++++++++++++++++++++
 internal/service/setplay/service.go           |  18 ++-
 internal/service/setplay/setplay.go           |  78 +++++++++---
 internal/service/setplay/special_rush_test.go | 114 +++++++++++++++++
 scripts/ci/logic-version.json                 |  19 ++-
 8 files changed, 391 insertions(+), 26 deletions(-)
```

（この報告のファイルは含まない。）

## 第 2 部（開発者の了承 2026-12-19「推奨案で進める」）

第 1 部の後に出した 3 つの案を、推奨のとおり実装した。

### 3. 安全飛びを 4 つ目のモードに（公開版 0.5.0 ＝本家 M54-01）

- 画面:
  - モードのボタンを「重ねる／汚連携／有利調整／安全飛び」の 4 つにした。
  - 安全飛びでは、種類（5F・6F・真。値つき）を選んで「提案を出す」を押す。
    - 既定は値のある最初の種類（5F）。本家と同じ。
    - 前は、有利調整の中のボタンを押すとすぐ計算していた。
  - 当てる技・並べ替え・有利調整の欄は出さない。
  - 値の無いキャラでは、種類のボタンと「提案を出す」を押せず、理由は安全飛びの欄の下に出す。
- 計算は今までと同じ（有利調整を remain ＝そのキャラの値で回す）。
  - `Conditions` の形（`mode: "filler"`＋`safeJump`）も、計測（`docs/telemetry.md` の `beaconSchema`）も変えていない。
  - 変えたのは画面のモード（`UiMode`）と URL だけ。
- 共有 URL:
  - 書くのは `mode=safe_jump&sj=…`。
  - **古い `mode=filler&sj=…` も同じ条件で読む**。開き直すと新しい形になる。
  - 種類の無い `mode=safe_jump` は計算できないので、モードを既定に戻して知らせる（`rejected`）。
  - 試験: `conditions.test.ts`（新旧で同じ条件・往復）と、E2E（古い URL で開いて、安全飛びのモード・同じ行数）。
- 判断:
  - 案 1: 本家のように画面のモードを API の mode と分け、計算へ渡すときだけ写す。
  - 案 2: `Conditions.mode` に `safe_jump` を足す。
  - 案 1 にした。計算・キャッシュの鍵・計測・共有の文がすべて今の形のまま使え、変える所が画面と URL だけで済むため。

### 4. 探索の節数の上限（公開版 0.5.0 ＝本家 M54-03 の (b)）

- `service.go`・`suggest_for_combo.go` に 0.5.0 の差分を当てた（`patch` のずれは offset と fuzz だけ）。
  - `engineNodeCap = 20,000,000`、`runEngine = SuggestContextWithStats`、`TruncatedReason`。
- `engine.Response` に `truncatedReason`（`omitempty`）を足した。
- 画面は、`search_limit` のときだけ「計算の量が上限に達したため、一部だけを表示しています。条件を絞ってください」と出す（文は公開版 0.5.0 の 4 言語のまま。zh-Hant は生成）。
- サイト（KA 100 以下）では当たらない。本家の計測では KA 150 以下で 1 度も当たらない。
  - 起き攻めの表（KA 0〜100）を作り直して全マス同一だったのは、その裏づけの 1 つ。
- 試験: 本家の `TestSuggestForCombo_NodeCap_SetsTruncatedReason`・`TestSuggestForCombo_PassesNodeCapToEngine`（3 モード）を、単体版の合成の技で移した。画面の文言は `App.test.tsx`。
- **限界**: エンジンの WASM 経路で `truncatedReason` が画面まで届くことは、通しの試験で見ていない。上限に当てるには KA が数百の重い計算が要り、上限の値（`engineNodeCap`）はパッケージの外から変えられないため。
  - 見ているのは、サービス → `engine.go` の写し（1 行）と、画面の分岐（TS の試験）。

### 5. 条件パネルの残る差（本家 M54-02 の followup）

- 誤りの一覧の各行を押すと、直す欄へフォーカスが移るようにした（本家の (2)）。
  - キャラ・安全飛びの値が無いときは、移る欄が無いので文だけにした。
- 本家の (3)「押せない理由を 1 行ずつ」は、**足さなかった**。本家の 5 つの理由のうち 4 つは、単体版の画面にすでに出ている。
  - 「技を選んでください」「種別を選んでください」「欄の誤り」「安全飛びの値が無い」。
  - 残る「計算中」は、ボタンの状態と中断のボタンで分かる。
- (1)「重ねたときの有利の無い側」と (4)「技の表記のプリセット」は、本家の followup のとおり移さない。
  - 単体版は「—」を出す。
  - 表記は単体版の 4 種の切り替えのまま。

### 6. 基準の更新

- `upstream/tacpendium.lock` を `3a4e5a6` にした。
- 本家の正解を 0.5.0 の本家の実装で作り直した（`scripts/upstream-oracle/run.sh`、`TestStandaloneOracle` 343.9 秒）。コミット済みの `engine/testdata/upstream_oracle.json` と**バイト一致**（`cmp` EXIT=0）。
  - 本家の followup の要確認 (2)（`standalone_oracle_test.go.txt` が 0.5.0 で壊れないか）も、これで確かめた。
- `bash upstream/watch.sh` は「変化なし」（EXIT=0）。

### 第 2 部の検証（手元。Node 22.24.0・Go 1.26.12）

```
python3 scripts/ci/verify-plan.py ack --all …(上限)・ack --none …(lock)   ACK_EXIT=0 ・0
python3 scripts/ci/verify-plan.py check   VP_EXIT=0  違反: 0 件
gofmt -l .(空なら 0) / go vet ./...   GOFMT_EXIT=0 / VET_EXIT=0
go test -count=1 -v ./...               GOTEST_EXIT=0  PASS=461 FAIL=0 SKIP=0
go test -count=1 ./engine/(lock の更新後)  ok
go run ./cmd/okitable                   OKI_EXIT=0  キャラ 32(計算 32)。characters は全マス同一、engineKey だけ変更
bash scripts/upstream-oracle/run.sh …   ORACLE_EXIT=0 / cmp EXIT=0
bash upstream/watch.sh                  WATCH_EXIT=0  変化なし
pnpm assets / typecheck                 ASSETS_EXIT=0 / TYPECHECK_EXIT=0
vitest --run                            VITEST_EXIT=0  Test Files 23 passed (23) / Tests 261 passed (261)
pnpm build / scripts/local/build.sh     BUILD_EXIT=0 / LOCAL_BUILD_EXIT=0
pnpm e2e                                E2E_EXIT=0  37 passed
node --test scripts/wasm/wasm.test.mjs  WASM_EXIT=0  pass 6 / fail 0
check-licenses / check-private-refs     EXIT=0  違反: 0 件
```

- 件数の増え方:
  - Go の PASS は 453 → 461（上限の 2 本、各 3 モードの小試験つき）。
  - Vitest は 254 → 261（＋7）。内訳は 3 つ。
    - 安全飛びの欄の試験 6 本で、旧 `safeJumpConditions` の 2 本を置き換えた。
    - URL の試験 3 本で、旧 1 本を置き換えた。
    - 上限の文言の試験を 1 本足した。安全飛びの画面の試験は、既存の 1 本を書き換えた。
  - E2E は 37 のまま（既存の「モードと絞り込み」を書き換え、古い URL の確かめを足した）。
- 最初の E2E は 1 本が赤だった。私の試験の誤りで、「件数」の文に計算時間が入るのに文で比べていた。行数で比べるよう直して緑。
- わざと壊して赤くなることを確かめた（AGENTS §8-3）。どれも元に戻してから上の緑を取った。
  - 古い URL の読み替えを外した（`mode=safe_jump` のときだけ `sj` を読む）→ 「古い共有 URL…」の試験が赤。
  - `suggestTargets` の `opt.MaxNodes = engineNodeCap` を消した → 上限の 2 本が赤。
  - n_max の欄の `id` を消した → 「欄の誤りは理由を出して押せない」（フォーカスが移る）が赤。
- 文言の残り（AGENTS §8-8）: 「安全飛び」を docs・ロケールで grep した。URL のキーの説明（`docs/frontend.md` の `mode`・`sj`）を直した。「有利調整の中のボタン」という古い記述は、残っていない。
- 更新履歴に 1 行足した（`safeJumpMode`、日付 2026-12-20＝デプロイの見込み。ずれたらデプロイ前に直す）。

### 第 2 部の変更の量

```
git diff --stat d217d2c
 data/derived/oki.json                              |   2 +-
 docs/frontend.md                                   |   4 +-
 engine/engine.go                                   |  20 ++--
 internal/service/setplay/cancel_test.go            |   2 +-
 internal/service/setplay/search_prune_test.go      |  72 +++++++++++-
 internal/service/setplay/service.go                |  43 +++++--
 internal/service/setplay/suggest_for_combo.go      |  29 +++--
 .../setplay/suggest_for_combo_branches_test.go     |  10 +-
 scripts/ci/logic-version.json                      |  34 +++++-
 upstream/tacpendium.lock                           |   2 +-
 web/e2e/setplay.spec.ts                            |  14 ++-
 web/src/components/App.test.tsx                    |  37 +++++-
 web/src/components/ConditionsPanel.tsx             | 124 +++++++++++++++------
 web/src/components/Results.tsx                     |   9 +-
 web/src/lib/changelog.ts                           |   1 +
 web/src/lib/conditions.test.ts                     |  27 ++++-
 web/src/lib/conditions.ts                          |  31 +++++-
 web/src/lib/engineTypes.ts                         |   5 +
 web/src/lib/formState.test.ts                      |  37 ++++--
 web/src/lib/formState.ts                           |  48 +++++---
 web/src/locales/en.json                            |   6 +-
 web/src/locales/ja.json                            |   6 +-
 web/src/locales/ko.json                            |   6 +-
 web/src/locales/zh-Hans.json                       |   6 +-
 web/src/locales/zh-Hant.json                       |   6 +-
 25 files changed, 458 insertions(+), 123 deletions(-)
```

（この報告のファイルは含まない。）

## 残り

- **必殺技のラッシュ版（本家 M54-04）の画面とデータ**: データが公開版に入ったら取り込む。種別の選択肢（既定 OFF）と 5 言語の文を足す。
- **ジャンプ攻撃**: 本家 M69-02 の後に取り込む。
- **12/17 のゲームの調整（本家 M43-17）**: 公開版に出たら取り込む。サイトの告知（12/21 まで）は、間に合わなければ延長する。
- `internal/seedgen` の特徴の列（`csv.go`・`model.go`）: CSV に特徴の列が入ったら要る見込み。0.5.0 の CSV には無い。
