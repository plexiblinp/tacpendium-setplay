# 2026-12-17 security: 残りの Dependabot の PR 7 本を取り込む

開始コミット: `c2f5f39`（main）。作業ブランチ `claude/beautiful-babbage-jm17hf`。

## やったこと

開発者の依頼「残りの Dependabot の PR も取り込んで」で、開いていた 7 本を 1 つの PR にまとめた。Dependabot の PR は必須 check の `Analyze (go)` が付かないため、これまでどおり作業ブランチで取り込む。

| PR | 中身 | 取り込み方 |
|---|---|---|
| #45 | modernc.org/sqlite 1.63.0 → 1.64.0（公開 2026-12-01） | Dependabot のコミットを cherry-pick |
| #46 | actions/setup-node v7.1.0 → v7.2.0（`8fccf151…`。`git ls-remote` でタグの SHA と一致を確かめた） | cherry-pick |
| #49 | vite 8.4.1 → 8.4.2（12-08）、wrangler 4.171.0 → 4.172.1（12-08） | `pnpm add` |
| #43 | react-i18next 17.1.11 → 17.1.13（11-05） | 同上 |
| #41 | **i18next 26.7.1 → 27.2.11**（メジャー、12-04） | 同上 |
| #42 | **@testing-library/jest-dom 7.0.1 → 8.0.0**（メジャー、11-19） | 同上 |
| #44 | **jsdom 30.1.3 → 31.0.1**（メジャー、11-13） | 同上 |

- npm 側の 6 つは、Node 22.24.0・pnpm 10.34.7 で、Dependabot と同じ版を `pnpm add` で入れた。PR #49 は main より遅れていて lockfile が衝突するので、cherry-pick しなかった。`minimumReleaseAge`（7 日）が効いているので、公開から 7 日未満の版（vite 8.4.4・wrangler 4.175.0・jsdom 31.3.0 など）は入っていない。
- lockfile で解決された版: i18next 27.2.11、react-i18next 17.1.13、jsdom 31.0.1、vite 8.4.2、wrangler 4.172.1、@testing-library/jest-dom 8.0.0。

## メジャー版の確認（AGENTS §5）

- **i18next 27**: 既定の変更点と、このリポジトリの使い方（`web/src/lib/i18n.ts`）を照らした。
  - `fallbackLng` の既定は `false` になったが、ここでは明示している。
  - `returnEmptyString` の既定は `false` になったが、ロケールに空文字は無い（`""` の値を grep して 0 件）。
  - コードの大文字・小文字の正規化は、`ja`・`en`・`ko`・`zh-Hans`・`zh-Hant` には影響しない。
  - `/` を逃がさなくなった件は、`escapeValue: false` なので関係しない。
  - 型の `strictInterpolationChecks` は、`CustomTypeOptions` を宣言していないので関係しない。
  - 結果、変更は不要だった。
- **jest-dom 8**: vitest 5 未満の対応をやめただけ。ここは vitest 5.1.2 を使っている。
- **jsdom 31**: canvas の実装が替わり、CSS の処理と文書の読み込みの順が変わった。ここでは canvas を使っていない。単体テストは全部通った。

## 検査（手元。Node 22.24.0・Go 1.26.12）

```
go mod verify                    GOMODVERIFY_EXIT=0  all modules verified
gofmt -l .(空なら 0)             GOFMT_EXIT=0
go vet ./...                     VET_EXIT=0
go test -count=1 ./...           GOTEST_EXIT=0  ok 14 パッケージ / --- PASS 446
govulncheck(scripts/govulncheck.sh) GOVULN_EXIT=0  対象: 5 件 / 違反: 0 件
pnpm install --frozen-lockfile   INSTALL_EXIT=0
pnpm typecheck                   TYPECHECK_EXIT=0
vitest --run                     VITEST_EXIT=0  Test Files 23 passed (23) / Tests 254 passed (254)
pnpm audit                       AUDIT_EXIT=0  No known vulnerabilities found
pnpm assets / pnpm build         ASSETS_EXIT=0 / BUILD_EXIT=0(dist 合計 6816642 bytes・違反 0 件)
scripts/local/build.sh           LOCAL_BUILD_EXIT=0
pnpm e2e                         E2E_EXIT=0  37 passed
node --test scripts/wasm/wasm.test.mjs  WASM_EXIT=0  pass 6 / fail 0
scripts/ci/verify-plan.py check  EXIT=0  違反: 0 件
check-licenses / check-private-refs / check-deploy-workflow / check-actions-pinned  いずれも EXIT=0・違反: 0 件
```

件数は前回の作業（告知、2026-12-17）と同じ（Go 446・Vitest 254・E2E 37・WASM 6）。テストは減っていない。

## 変更の量

```
git diff --stat c2f5f39
 .github/workflows/ci.yml            |   6 +-
 .github/workflows/local-release.yml |   2 +-
 go.mod                              |   2 +-
 go.sum                              |   4 +-
 web/package.json                    |  12 +-
 web/pnpm-lock.yaml                  | 528 ++++++++++++++++--------------------
 6 files changed, 242 insertions(+), 312 deletions(-)
```

（この報告のファイルは含まない。）

## 残課題・次への入力

- この PR をマージすれば、Dependabot の PR 7 本は Dependabot が自分で閉じるはず。閉じない分は手で閉じてよい（中身は取り込み済み）。
- 利用者に見える変更は無いので、更新履歴には足していない。
- ローカル版は Go の依存（sqlite）が変わる。リリースは、12/20 の公開版の取り込みとまとめてよい。
- react-i18next 18 が出ている（11-19）。Dependabot はまだ PR を出していない。i18next 27 と組みで、いずれ上がる見込み。
