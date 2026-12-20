# 公開版 tacpendium fa1b1d8（0.6.0）の取り込み（12/17 の調整・必殺技のラッシュ版・ジャンプ攻撃）

開始コミット: `395255a`（作業ブランチ。`upstream-3a4e5a6-report.md` の第 3 部の後）。基準は `upstream/tacpendium.lock` の `3a4e5a6`。取り込み先は `fa1b1d841fcd4cc671b33cdf8895b3cd6a4b88d6`（公開版 main の先頭、Release 0.6.0）。

- 指示（開発者 2026-12-20）: 「tacpendium更新入ったので取り込んで」。
- 新キャラ: 無し（`character_data/` に増えたファイルは無い。既存キャラの調整なので、2 週間の待ちは掛からない）。
- 0.6.0 のセットプレイのロジックは、第 3 部で本家から先に移したもの（本家 M54-04 後半・M69-02）と**同じ**だった。差は import のパスだけだった。

## 分類（`bash upstream/watch.sh` の 86 ファイル）

| 分類 | ファイル | 扱い |
|---|---|---|
| エンジン・絞り込み | `internal/service/setplay/{jump_attack,service,refine,suggest_for_combo}.go` | 取り込んだ。第 3 部の無効のスイッチを外した。コメントは公開版の文に戻した |
| 本家テスト | `service_m5404_test.go`・`service_m6902_test.go`・`target_type_sync_test.go` | 取り込んだ。第 3 部の `special_rush_test.go`・`jump_attack_test.go` は、これに置き換えた |
| データ | `character_data/*.csv`（32 キャラ）・`migrations/000017`・`000019`・`000020` | 取り込みの仕組みで作り直した（`go run ./cmd/movesdb`）。仕組みのコードは変えていない |
| データの生成系 | `internal/seedgen/{generate,generate_m4317,generate_m5404}.go` とその試験 | 取り込んだ。公開版の差分をそのまま当てた |
| 定数・モデル | `internal/model/move.go`・`internal/repository/setplay/repository.go` | コメントだけ取り込んだ。`MoveCodeDriveImpact` は確定反撃の走査（`punishfinder`）用で、単体版には無いので取り込まない |
| 文言 | `web/src/locales/*.json` の `setplay.*` | 単体版の画面にある分を取り込んだ（下の 3）。`setplay.limitations.outOfScope` は単体版の画面に無いので、同じ中身をガイドのルールの 1 行にした |
| 画面 | `web/src/features/setplay/{advantage,types}.ts`・`SetplaySuggestionRow.tsx` | 単体版の `lib/advantage.ts`・`lib/conditions.ts`・`Results.tsx` へ移した |
| 単体版に関係ない | プレイヤー比較（`player_compare`・マイグレ 000018）・`api_error.go`・`input_limits.go`・`user.go`・`handler.go` のコメント・ほかの locale のキー（人の削除・レシピのコピー等） | 取り込まない。本家の DB・API・画面の機能で、単体版には無い |
| 固定の一覧 | `internal/migrationpin/applied.sha256` | 公開版の一覧をそのまま写した（000016〜000020 の 10 行。000016 の 2 行は前の取り込みで漏れていた） |

## 取り込んだもの

### 1. エンジン（ジャンプ攻撃の規則を有効に）

- 第 3 部で無効にしていた `jumpAttackTargetsEnabled` を外した。`isJumpAttack` は公開版と同じになった。
- 4 つのファイル（`jump_attack.go`・`service.go`・`refine.go`・`suggest_for_combo.go`）を公開版と突き合わせた。差は、もとからある単体版の手直しだけになった。
  - コンボ ID を持たない。
  - 票を使う。
  - `recipeHash` は ID の列。
  - キャラは code で指す。
- `jump_attack.go` は公開版と同じ中身（import のパスだけ違う）。

### 2. データ（12/17 の調整と必殺技のラッシュ版）

- `go run ./cmd/movesdb`: 32 キャラ・技 3151 → **3818**。違反 0 件。
- 増えた行は 667 行。
  - ラッシュ版 663 行（必殺技のラッシュ版 659 行と、12/17 で足された技のラッシュ版）。
  - 12/17 で足された技 4 行（エドの `psycho_flicker_max_holding_*` 3 行、ヤスミンの `linya_ng_liwanag_holding`）。
- 値の変わった既存の行: 21 キャラで 56 行。
- 消えた行: 0。
- 前ジャンプ・ハイジャンプの全体、安全飛びの値は、どのキャラも変わっていない。
- 表記: 元技に表記が無いラッシュ版 16 行は、名前の表記になる（`rush-original-unfilled`）。本家も、同じ理由で 67 行を落としている（オラクルの「元技の表記なしで落としたラッシュ版」）。

### 3. 画面

- **当てる技の種別に「必殺技(ラッシュ)」を足した**（既定 OFF）。
  - `lib/conditions.ts` の `TARGET_TYPE_ORDER` の末尾に `special_rush` を置いた。
  - 共有 URL の `types=` にも乗る。
  - 種別の集合が engine と同じことを、Go の `TestTargetTypeKeysMatchWeb` が見る（単体版の場所を読むように直した）。
- **ジャンプ攻撃の行は、重ねたときの有利を「有利（ジャンプ攻撃）」と出す**（数字は出さない。公開版と同じ）。
  - `lib/advantage.ts` に `isJumpAttackMove`・`JUMP_ATTACK_UNIQUE_PREFIX` を足した。
  - 接頭辞が engine と同じことを `TestJumpAttackPrefixMatchesWeb` が見る。
  - 判定に使うので、moves DB の `isAerial` を画面の読み込み（`lib/data.ts` の zod）に足した。
- **ガイドの「レシピのルール」**:
  - 「ラッシュからの必殺技はレシピに出ません」は、もう正しくない。必殺技のラッシュ版は繋ぎに入り、種別を ON にすれば当てる技にもなる。なので書き直した。
  - ジャンプ攻撃の 1 行（`ruleJumpAttack`）を足した。
  - 5 言語とも直した。zh-Hant は `pnpm gen:locales` で作った。
- **告知**: 「12月17日のアップデートに対応しました。あわせて、必殺技のラッシュ版とジャンプ攻撃も提案で扱えるようにしました。」に替えた（キー `update20261217Done`、12/27 まで）。
- **更新履歴**:
  - 第 2 部で足した `safeJumpMode`（12-20）と、今回の分を、1 行にまとめた（`update20261217`、2026-12-20）。
  - まとめた理由: 1 回のデプロイにつき 1 件の決まりで、どちらも同じデプロイで出るため。

### 4. 基準の更新

- `upstream/tacpendium.lock` → `fa1b1d8`。
- `engine/testdata/oracle_conditions.json`: 全種別の条件に `special_rush` を足した。
  - これで、本家の正解と突き合わせる条件に必殺技のラッシュ版も入る。
  - 画面経由の確かめ（`web/e2e/conformance.spec.ts` のケンの全種別）も同じにした。
- 本家の正解を 0.6.0 の実装で作り直した（`scripts/upstream-oracle/run.sh`、`TestStandaloneOracle` 555.2 秒、ORACLE_EXIT=0）。
- `python3 scripts/ci/verify-plan.py ack --all`（ロジック・データ・条件が全部変わったため）。
- `docs/data/moves-db.md` の `isAerial` の説明に、ジャンプ攻撃の判定に使うことを足した。

## 起き攻めの表（`data/derived/oki.json`）

`go run ./cmd/okitable`（キャラ 32、全部計算し直し、OKI_EXIT=0）。**変わったマスは 6 つ**。表はほかのサービスが写して使うので、伝えてください。

```
zangief oki_strike_throw KA 7:x→o, 8:x→o, 9:x→o, 22:x→o, 23:x→o, 25:x→o
```

- 推測: ザンギエフの 12/17 の調整（4 行）で、打撃と投げの両方が重なる KA が増えた。行ごとの原因までは確かめていない。
- ジャンプ攻撃は、重ねるの表（`oki_meaty`）を変えなかった。どのキャラも、ジャンプ攻撃の行が出る KA では、もともと地上の技で ○ だった。

## 利用者に見える変化

- 結果が増える（既定の条件でも）。
  - 「重ねる」で、ジャンプ攻撃を当てる技にした行が出る（前ジャンプを表記用の親として前に置く）。
  - 必殺技のラッシュ版が繋ぎに入る。
- 12/17 の調整の値になる。
- 種別に「必殺技(ラッシュ)」（既定 OFF）が増える。
- ジャンプ攻撃の行の有利は「有利（ジャンプ攻撃）」と出る。
- 告知・更新履歴・ガイドのルールの文が変わる。

## 検証（手元。Node 22.24.0・Go 1.26.12。出力はファイルへ書いて判定）

```
python3 scripts/ci/verify-plan.py ack --all … / check   ACK_EXIT=0 / VP_EXIT=0  違反: 0 件
gofmt -l .(空なら 0) / go vet ./...                     GOFMT_EXIT=0 / VET_EXIT=0
go run ./cmd/movesdb                                    MOVESDB_EXIT=0  キャラ 32 / 技 3818  違反: 0 件
bash scripts/upstream-oracle/run.sh                     ORACLE_EXIT=0(TestStandaloneOracle 555.2 秒)
go run ./cmd/okitable                                   OKI_EXIT=0  キャラ 32(計算 32)。変わったマス 6
go test -count=1 -v ./...                               GOTEST_EXIT=0  PASS=496 FAIL=0 SKIP=0
pnpm assets / typecheck                                 ASSETS_EXIT=0 / TYPECHECK_EXIT=0
vitest --run                                            VITEST_EXIT=0  Test Files 23 passed (23) / Tests 268 passed (268)
pnpm build / scripts/local/build.sh                     BUILD_EXIT=0 / LOCAL_BUILD_EXIT=0
pnpm e2e                                                E2E_EXIT=0  37 passed
bash scripts/wasm/build.sh / node --test …wasm.test.mjs WASM_BUILD_EXIT=0 / WASM_EXIT=0  pass 6 / fail 0(WASM 経由で突き合わせた条件 504、不一致 0)
bash upstream/watch.sh(lock の更新後)                  WATCH_EXIT=0  変化なし
check-licenses / check-private-refs                     EXIT=0  違反: 0 件
```

- 件数の増え方:
  - Go の PASS は 484 → 496（＋12）。内訳は 3 つ。
    - 公開版の seedgen の試験（`generate_m4317*`・`generate_m5404`）。
    - `target_type_sync_test.go` の 2 本。
    - 第 3 部の `jump_attack_test.go`（13 本＋小試験 10）を公開版の `service_m5404_test.go`・`service_m6902_test.go` に置き換えた差。消えたのは「無効のときは取り込み前と同じ」の 1 本で、スイッチを外したので要らない。ほかの試験は名前を変えて残っている。
  - Vitest は 261 → 268（＋7）。内訳は 3 つ。
    - 有利の単体の試験 4 本。
    - 画面の「有利（ジャンプ攻撃）」1 本。
    - 種別の URL・クエリ 2 本。
  - E2E は 37 のまま。画面経由の本家との突き合わせ（ケンの全種別）に `special_rush` を足した。
- 途中で赤だったもの 3 つ。どれも直して上の緑を取った。
  - `TestScan_StopsWhenTargetRuleBreaks`（`cmd/okitable`）: 守りの試験の壊し方が、公開版の規則の変更で効かなくなった。理由: 「fastestUnreachable を外す」の例に使っていたジャンプ攻撃が、M54-04 から当てる技に入るようになった。壊し方を「派生技（is_derived）の除外を外す」に替え、`sweep_combination` で止まることを確かめた。
  - WASM の試験: 不一致 39 / 504。古い `build/wasm/setplay.wasm`（作り直す前の版）で回していたため。`scripts/wasm/build.sh` で作り直して 0 件。CI はいつも作り直すので影響しない。
  - verify-plan: ack の後に正解・試験を変えたため 2 回赤。最後にもう一度 ack した。
- わざと壊して赤くなることを確かめた（AGENTS §8-3）。どれも元に戻した。
  - 画面の `isJumpAttackMove` の分岐を消した → 有利の試験と画面の試験の 2 本が赤。
  - Go の同期の試験（`TestTargetTypeKeysMatchWeb`・`TestJumpAttackPrefixMatchesWeb`）は、画面に `special_rush`・接頭辞を足す前に回して赤だった。
- 文言（AGENTS §8-8）:
  - 「ラッシュからの必殺技」で docs・コード・ロケールを grep した。残りはガイドのルール（書き直した）だけで、残数 0。
  - `jumpAttackTargetsEnabled` は残数 0（過去の報告を除く）。
  - `docs/data/moves-db.md` の `isAerial` の説明を直した。

### 変更の量

```
git diff --stat 395255a
 cmd/okitable/main_test.go                                       |   12 +-
 data/derived/oki.json                                           |   70 +-
 data/moves/aki.json                                             |  480 +-
 data/moves/akuma.json                                           |  704 ++-
 data/moves/alex.json                                            |  348 +-
 data/moves/arjun.json                                           |  490 ++-
 data/moves/blanka.json                                          |  608 ++-
 data/moves/c_viper.json                                         |  520 ++-
 data/moves/cammy.json                                           |  396 +-
 data/moves/chun_li.json                                         |  582 ++-
 data/moves/dee_jay.json                                         |  512 ++-
 data/moves/dhalsim.json                                         |  704 ++-
 data/moves/e_honda.json                                         |  700 ++-
 data/moves/ed.json                                              |  708 ++-
 data/moves/elena.json                                           |  568 ++-
 data/moves/guile.json                                           |  368 +-
 data/moves/index.json                                           |  258 +-
 data/moves/ingrid.json                                          |  658 ++-
 data/moves/jamie.json                                           |  540 ++-
 data/moves/jp.json                                              |  676 ++-
 data/moves/juri.json                                            |  480 +-
 data/moves/ken.json                                             |  578 ++-
 data/moves/kimberly.json                                        |  636 ++-
 data/moves/lily.json                                            |  704 ++-
 data/moves/luke.json                                            |  564 ++-
 data/moves/m_bison.json                                         |  460 +-
 data/moves/mai.json                                             | 1128 ++++-
 data/moves/manon.json                                           |  568 ++-
 data/moves/marisa.json                                          |  676 ++-
 data/moves/rashid.json                                          |  872 +++-
 data/moves/ryu.json                                             |  724 ++-
 data/moves/sagat.json                                           |  508 ++-
 data/moves/terry.json                                           |  598 ++-
 data/moves/yasmine.json                                         |  672 ++-
 data/moves/zangief.json                                         |  336 +-
 docs/data/moves-db.md                                           |    2 +-
 engine/testdata/oracle_conditions.json                          |    2 +-
 engine/testdata/upstream_oracle.json                            | 6280 +++++++++++++--------------
 internal/migrationpin/applied.sha256                            |   10 +
 internal/model/move.go                                          |    4 +-
 internal/repository/setplay/repository.go                       |    7 +-
 internal/seedgen/generate.go                                    |   21 +-
 internal/seedgen/generate_m1403d_test.go                        |    2 +-
 internal/seedgen/generate_m1403e_test.go                        |    2 +-
 internal/seedgen/generate_m1403f_test.go                        |    2 +-
 internal/seedgen/generate_m1702_test.go                         |    2 +-
 internal/seedgen/generate_m2002_golden_test.go                  |    2 +-
 internal/seedgen/generate_m4317.go                              |  343 ++
 internal/seedgen/generate_m4317_csv_test.go                     |   90 +
 internal/seedgen/generate_m4317_test.go                         |  265 ++
 internal/seedgen/generate_m4808_test.go                         |   20 +-
 internal/seedgen/generate_m5404.go                              |  191 +
 internal/seedgen/generate_m5404_test.go                         |  240 +
 internal/seedgen/generate_test.go                               |    4 +-
 internal/service/setplay/jump_attack.go                         |   33 +-
 internal/service/setplay/refine.go                              |    2 +-
 internal/service/setplay/service.go                             |   44 +-
 .../setplay/{special_rush_test.go => service_m5404_test.go}     |   86 +-
 .../setplay/{jump_attack_test.go => service_m6902_test.go}      |  148 +-
 internal/service/setplay/suggest_for_combo.go                   |   10 +-
 internal/service/setplay/target_type_sync_test.go               |  101 +
 scripts/ci/logic-version.json                                   |   53 +-
 upstream/tacpendium.lock                                        |    2 +-
 web/e2e/conformance.spec.ts                                     |    4 +-
 web/src/components/App.test.tsx                                 |   25 +-
 web/src/components/Guide.tsx                                    |    2 +-
 web/src/components/Results.tsx                                  |    5 +-
 web/src/lib/advantage.test.ts                                   |   29 +-
 web/src/lib/advantage.ts                                        |   22 +-
 web/src/lib/announcements.ts                                    |    2 +-
 web/src/lib/changelog.ts                                        |    2 +-
 web/src/lib/conditions.test.ts                                  |    8 +
 web/src/lib/conditions.ts                                       |    4 +
 web/src/lib/data.ts                                             |    2 +
 web/src/lib/notation.test.ts                                    |    1 +
 web/src/locales/en.json                                         |   11 +-
 web/src/locales/ja.json                                         |   11 +-
 web/src/locales/ko.json                                         |   11 +-
 web/src/locales/zh-Hans.json                                    |   11 +-
 web/src/locales/zh-Hant.json                                    |   11 +-
 80 files changed, 23796 insertions(+), 3739 deletions(-)
```

（この報告のファイルは含まない。`data/moves/*.json`・`engine/testdata/upstream_oracle.json` の行数の大半はデータの作り直し。）

## 残り

- 告知 `update20261217Done` は 12/27 を過ぎると自動で消える。消した後、コードから外すのは次の告知のとき。
- サイトに出した後、ジャンプ攻撃の行が実際のゲームで重なるかは、開発者の手で確かめるのがよい（計算は公開版と一致している。距離は考えない）。
