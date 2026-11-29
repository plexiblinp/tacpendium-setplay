# 2026-11-29 security: Dependabot #31・#37・#38 の取り込み

- 種類: `security`（依存の版上げ）。開始コミット `8515f2b`（main。PR #34 のマージ）。ブランチ `claude/beautiful-babbage-jm17hf`。
- 開発者の指示（2026-11-29）: 「3本とも進めて、PRを作ってください」。
- #34 のマージの後、Dependabot が PR を作り直した。#31 は sqlite 1.63.0 になり、#35 は #37 に置き換わった。#32・#33 は閉じた。

## やったこと

Dependabot のコミットを、そのまま cherry-pick した（作者は Dependabot のまま）。依存のファイルだけを変える PR には必須チェック `Analyze (go)` が出ないので、これまでと同じく作業ブランチで出す（2026-11-08 の報告）。

| PR | コミット | 中身 | 公開日（UTC） |
|---|---|---|---|
| [#31](https://github.com/plexiblinp/tacpendium-setplay/pull/31) | `73b21d0` | `modernc.org/sqlite` 1.62.0 → 1.63.0（ローカル版の票の保存で使う） | 2026-11-22 13:14（proxy.golang.org） |
| [#38](https://github.com/plexiblinp/tacpendium-setplay/pull/38) | `b082bd2` | `actions/setup-go` v7.0.0 → v7.1.0（`d8cbb804…`）。ci.yml 2 か所・govulncheck.yml・local-release.yml | タグのコミット 2026-11-17 02:54 |
| [#37](https://github.com/plexiblinp/tacpendium-setplay/pull/37) | `79a2ab2` | `@playwright/test` 1.65.1・`@testing-library/user-event` 14.6.13・`@vitejs/plugin-react` 6.3.0・`vite` 8.3.8・`vitest` 5.1.1・`wrangler` 4.166.0 | 11-09〜11-20（npm の `time`） |

- **公開 7 日**: すべて 2026-11-22 以前の公開で、7 日を満たす。
  - いちばん新しい sqlite 1.63.0 は、確かめた時点（11-29 15:47 UTC）で 7 日と約 2.5 時間。
- **setup-go の SHA**: 公式のリポジトリのタグ `v7.1.0` と照合して一致した（`git ls-remote`。軽量タグで、指すコミットが `d8cbb8045d7f43706b9177cceb36c1f91a6644d5`）。
- **lockfile の主な連鎖**: miniflare 5.20261119.0-beta・workerd 1.20261119.1・rolldown 1.2.19・playwright 1.65.1・undici 7.30.2。
- **verify-plan**: 記録と一致（違反 0 件）。`go.mod` の sqlite は取込の CLI とローカル版だけが使う。計算のパッケージの依存ではないので、記録は要らない。
- **起き攻めの表**（`data/derived/oki.json`）は作り直していない。表を作るコードは標準ライブラリだけを使い、エンジンも変えていない。`TestCommittedTable_Fresh`・`TestScan_AllCharsPrefixMatchCommitted` は緑。
- **picomatch（GHSA-fc5q-39xc-vjpf。11-18 の報告）**: `pnpm audit` が 0 件になった。
  - picomatch は 4.0.7 のまま（lockfile は変わっていない）。
  - npm の advisory の問い合わせ（bulk）で picomatch 4.0.7 に当たる advisory が無くなっていた（`{}`）。
  - 推測: advisory が取り下げられたか、範囲が直された。どちらかは確かめていない（この環境から GitHub の advisory の API は読めない）。

## 検査（AGENTS §8。Node 22.23.5・pnpm 10.34.7。出力はファイルへ書き、`EXIT=` と件数で判定）

コンテナが作り直されていたので、Node 22.23.5 は公式の tarball を取り直し、SHASUMS256 で照合した（`OK`）。

```
$ bash scripts/fetch-upstream.sh                    FETCHUP_EXIT=0
$ pnpm install --frozen-lockfile                    FROZEN_EXIT=0
$ pnpm audit                                        AUDIT_EXIT=0  No known vulnerabilities found
$ go mod verify                                     GOMODVERIFY_EXIT=0
$ GOVULNCHECK_DB=… bash scripts/govulncheck.sh      GOVULN_EXIT=0  違反: 0 件
$ gofmt -l internal engine cmd                      出力 0 行
$ go vet ./...                                      GOVET_EXIT=0
$ go test -count=1 -v ./...                         GOTEST_EXIT=0  PASS 446 / FAIL 0 / SKIP 0（突き合わせた条件 5376・不一致 0）
$ pnpm assets                                       ASSETS_EXIT=0
$ npx tsc --noEmit -p .                             TSC_EXIT=0
$ pnpm test                                         VITEST_EXIT=0  Test Files  22 passed (22) / Tests  250 passed (250)
$ pnpm build                                        BUILD_EXIT=0（違反: 0 件）
$ npx wrangler deploy --dry-run                     WRANGLER_EXIT=0
$ bash scripts/wasm/build.sh                        WASMBUILD_EXIT=0
$ node --test scripts/wasm/wasm.test.mjs            NODETEST_EXIT=0  tests 6 / pass 6 / fail 0
$ SKIP_ASSETS=1 bash scripts/local/build.sh         LOCALBUILD_EXIT=0
$ PW_CHROMIUM_PATH=… pnpm e2e                       E2E_EXIT=0  36 passed (1.1m)
$ python3 -I scripts/ci/verify-plan.py check        違反: 0 件
```

- 試験の件数は前回と同じ（Go PASS 446・単体 250・E2E 36・WASM 6）。
- 時間は判断に使っていない。

```
$ git diff --stat 8515f2b   # この報告を含む
 .github/workflows/ci.yml                         |   4 +-
 .github/workflows/govulncheck.yml                |   2 +-
 .github/workflows/local-release.yml              |   2 +-
 docs/progress/2026-11-29-security-deps-report.md |  74 +++
 go.mod                                           |   2 +-
 go.sum                                           |   4 +-
 web/package.json                                 |  12 +-
 web/pnpm-lock.yaml                               | 786 +++++++++++++++++------
 8 files changed, 686 insertions(+), 200 deletions(-)
```

## 配信・PR・タグ

- **配信物が変わる**（vite 8.3.8・plugin-react 6.3.0 でビルドし直す。wrangler 4.166.0 でデプロイする）。マージ後の「Cloudflare へ出す」を Approve する。画面の見た目は変わらない見込みなので、更新履歴には足さない。
- マージの後で、#31・#37・#38 を閉じる（Dependabot が自分で閉じることもある）。
- 残っている Dependabot のブランチ（`web-minor-patch-138e2e810d`・`zod-4.6.6`）は、閉じた PR の残り。消すかは開発者の判断。
- ローカル版: sqlite 1.63.0 は票の保存（ローカル版）で使う。急ぎの修正ではないので、次のタグにまとめてよい。
