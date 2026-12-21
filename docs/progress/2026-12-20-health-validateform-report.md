# 2026-12-20 health: validateForm をモードごとの検査の表に分ける（formState.ts の scc 64 → 47）

- 種類: `health`（挙動を変えないリファクタリング）。開始コミット `8b76234`（同じ日の `Scan` の分割の後）。ブランチ `claude/jolly-babbage-orlucn`（PR #56 に積む）。
- 開発者の指示（2026-12-20）: 観測の報告の候補 2「`web/src/lib/formState.ts` の `validateForm`」を直す。
- 対象は単体版だけのコード（`web/src/lib/` は公開版 tacpendium に同じパスが無い）。
- 利用者に見える変更は無い。更新履歴には足さない。

## やったこと

**`web/src/lib/conditions.ts`**（純関数 2 つを足した）
- `engineModeOf(m: UiMode): Mode`: 画面のモードを計算のモードにする（安全飛び → `filler`）。
- `isFillerOnly(m: UiMode): boolean`: 繋ぎだけの計算（有利調整・安全飛び）か。当てる技を持たない。
- この 2 つは、前は `validateForm`（`engineMode`・`fillerOnly`）と `ConditionsPanel.tsx`（`fillerOnly`）にそれぞれ書いてあった。

**`web/src/lib/formState.ts`**
- `parseFields`: 数の欄 5 つと安全飛びの種類を読む（`ParsedFields`）。
- `MODE_FIELD_CHECKS: Record<UiMode, (p) => FormError[]>`: モードごとの欄の検査の表。前は `if / else if` の 4 段。`Record<UiMode, …>` なので、モードを足したのに検査を書き忘れると型の誤りになる。
- `remainFor`: 計算に渡す remain（安全飛びならそのキャラの値、それ以外は欄の値）。
- `validateForm` に残したのは、キャラ・KA の検査、表の呼び出し、種別 0 個の検査、条件の組み立て。誤りの並び（キャラ → KA → モードの欄 → 種別）は前と同じ。

**`web/src/components/ConditionsPanel.tsx`**: `fillerOnly` を `isFillerOnly(form.mode)` にした（1 行）。`isFiller`・`isSafeJump` は画面の出し分けに使うので残した。

scc の Complexity:

| ファイル | 前 | 後 |
|---|---|---|
| `web/src/lib/formState.ts` | 64 | 47（観測 1 回目の 49 より下） |
| `web/src/lib/conditions.ts` | 117 | 119（純関数 2 つの分） |
| `web/src/components/ConditionsPanel.tsx` | 62 | 61 |
| TypeScript 全体 | 892 | 876 |

試験（+4 ケース）:
- `conditions.test.ts`「画面のモード → 計算のモード」: `engineModeOf`・`isFillerOnly` の 4 モード。
- `formState.test.ts`「モードが使わない欄は誤っていても見ない（4 つのモードそれぞれ）」: 数の欄を全部誤りにして、各モードが自分の欄だけを誤りにすること（安全飛びは 0 件）。
- `formState.test.ts`「隙間は片方だけ読めなくても範囲の誤り」: 最小だけ・最大だけが空の 2 つ。

## 判断と理由

- **表（`Record<UiMode, …>`）にした**: モードが 4 つに増えたときに `validateForm` の分岐が増えた（49 → 64）。表にすると、モードを足す場所が 1 か所で、書き忘れを型が見つける。
- **モードの対応を `conditions.ts` に置いた**: `UiMode`・`SAFE_JUMP_MODE`・`uiModeOf`（条件 → 画面のモード）が `conditions.ts` にあり、その逆向きを同じ場所に置くため。
- **`telemetry.ts`・`conditions.ts` の `c.mode === "filler"` は変えていない**: これは計算のモード（`Conditions.mode`）を見ていて、画面のモードではない。
- **i18n・文言は変えていない**: 誤りのキー（`FormError`）は同じ。

検討した案: (a) 検査の表に「使う欄の一覧」を持たせて汎用の検査器にする。誤りの規則がモードごとに違う（meaty は空の最大を 0、gap は片方の空を範囲の誤り）ので、関数のまま表に並べる方が読みやすいと判断した。(b) `ConditionsPanel.tsx` の `isFiller`・`isSafeJump` も関数にする。画面の出し分けだけに使っていて重複していないので、触らなかった。

## 検査（AGENTS §8）

新しい試験と表を、1 つずつ壊して赤くなることを確かめた。壊し方は型が通るもの（`tsc` の `EXIT=0`）で、戻した後に `diff -q` で一致を確かめた:

| 壊し方 | tsc | vitest（2 ファイル） |
|---|---|---|
| `isFillerOnly` が安全飛びを見ない（`m === "filler"`） | 0 | `EXIT=1`・3 failed \| 42 passed (45) |
| `engineModeOf` が安全飛びを `meaty` にする | 0 | `EXIT=1`・6 failed \| 39 passed (45) |
| 安全飛びの検査を外す（`safeJumpKind === undefined`） | 0 | `EXIT=1`・1 failed \| 44 passed (45) |
| 安全飛びで remain の欄も見る | 0 | `EXIT=1`・2 failed \| 43 passed (45) |
| 隙間の片方だけ空を通す | 0 | `EXIT=1`・2 failed \| 43 passed (45) |
| remain に安全飛びの値を入れない（`return p.remain`） | 0 | `EXIT=1`・2 failed \| 43 passed (45) |

（最初は 2 つを型の通らない壊し方で試した〔使わない引数・使わない変数で tsc が `EXIT=1`〕。§8-3 に合わないので、上の型の通る壊し方で取り直した。）

全体（出力はファイルへ書き、`EXIT=` と件数で判定。Node 22.23.5・pnpm 10.34.7。依存は足していない）:

```
$ npx tsc --noEmit -p .                        TSC_EXIT=0
$ pnpm test                                    VITEST_EXIT=0  Test Files  23 passed (23) / Tests  272 passed (272)
$ bash scripts/prepare-assets.sh               ASSETS_EXIT=0
$ pnpm build                                   BUILD_EXIT=0（違反: 0 件）
$ SKIP_ASSETS=1 bash scripts/local/build.sh    LOCALBUILD_EXIT=0
$ PW_CHROMIUM_PATH=/opt/pw-browsers/chromium pnpm e2e --trace off   E2E_EXIT=0  37 passed (33.5s)
$ python3 scripts/ci/verify-plan.py check      VP_EXIT=0
$ python3 -I scripts/check-private-refs.py     PRIVATE_REFS_EXIT=0（違反: 0 件）
$ python3 scripts/check-licenses.py            LICENSES_EXIT=0（違反: 0 件）
$ bash scripts/observe-scale.sh HEAD（648e6b3）  OBS_EXIT=0
```

E2E は最初、`prepare-assets.sh` の前に `pnpm build` を回してしまい、配信物にデータと WASM が無いまま走って赤になった（37 件中、`boot.spec.ts` の「ふだんは読み込み中の表示が消え、画面が出る」と `conformance.spec.ts` が 30 秒〜1.5 分の待ちで失敗。途中で止めた）。原因は手順の順番で、コードではない。CI と同じ順（データと WASM の用意 → build → ローカル版 → E2E）で回し直して 37 件が通った。

Go は変えていないので、Go の試験は回していない。

観測（系列表に「リファクタ後 3」の列を足した。前の列は「リファクタ後 2」`5de0a36`。Go の値は同じ）:

| 項目 | リファクタ後 2 | リファクタ後 3 |
|---|---|---|
| Web prod 行 / test 行 | 5,217 / 3,926 | 5,254 / 3,954 |
| scc TypeScript Code / Complexity | 6,945 / 892 | 6,999 / 876 |
| Web 単体のケース（静的） | 239 | 243 |

```
$ git diff --stat 8b76234   # 報告を書く前。報告のコミットでこの報告が 1 本足される
 docs/audits/scale-baseline.md          | 40 +++++++-------
 web/src/components/ConditionsPanel.tsx |  3 +-
 web/src/lib/conditions.test.ts         | 17 ++++++
 web/src/lib/conditions.ts              | 10 ++++
 web/src/lib/formState.test.ts          | 11 ++++
 web/src/lib/formState.ts               | 96 +++++++++++++++++++++-------------
 6 files changed, 121 insertions(+), 56 deletions(-)
```

試験は消していない（vitest 268 → 272 件。増えた 4 件は上のケース）。

## 残課題

- `conditions.ts`（119）は TS で最大のまま。URL の読み書き（`parseSearch`・`conditionsToSearch`）とエンジンのクエリの組み立てが 1 ファイルにある。分けるなら URL の側を別ファイルに出す案。
- `cmd/okitable` の `Run`（21）、`movesdb` の 4 関数ほか（前の報告のとおり）。

## 配信・PR・タグ

- 配信物（`web/dist`）は画面の JS が変わる（挙動は同じ）。PR #56 のマージ後の「Cloudflare へ出す」は急がない。
- ローカル版のタグは要らない（画面の挙動が変わらないため。次のタグのときに一緒に入る）。
- PR #56 に積んだ。
