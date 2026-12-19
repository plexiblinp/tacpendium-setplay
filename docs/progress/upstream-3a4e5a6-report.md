# 公開版 tacpendium 3a4e5a6（0.5.0）の取り込み — 第 1 部（エンジン）

開始コミット: `a39ee44`（作業ブランチ。main `3418d34` ＋引継ぎ文書）。`upstream/tacpendium.lock` は `71c8d7a` のまま（下の「残り」が済むまで動かさない）。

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

## 残り（開発者に案を出してから）

1. **安全飛びを 4 つ目のモードにする**（0.5.0 に入っている。本家 M54-01）。画面のモードの並びと、共有 URL（`mode=filler&sj=…`）の読み替えが要る。
2. **節数の上限**（本家 M54-03 の (b)）。`engineNodeCap = 20,000,000` を入れると、KA 150 以下では当たらない（本家の計測）。当たるのはローカル版の大きな KA だけで、そのとき「探索の上限で打ち切った」の文言が要る。
3. **条件パネルの残る差**（本家 M54-02 の followup）。誤りのまとめから欄へ移る、押せない理由を 1 行ずつ出す、など。
4. **必殺技のラッシュ版（M54-04）の画面とデータ**。データが公開版に入ったら、種別の選択肢（既定 OFF）と 5 言語の文を足す。ジャンプ攻撃は本家 M69-02 の後。
5. 上が済んだら `upstream/tacpendium.lock` を `3a4e5a6` へ動かし、本家の正解（`upstream_oracle.json`）を作り直す（`scripts/upstream-oracle/run.sh`）。
