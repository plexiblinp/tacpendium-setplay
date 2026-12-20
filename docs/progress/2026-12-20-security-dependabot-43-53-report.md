# 2026-12-20 security: Dependabot の PR 2 本（#43・#53）を取り込む

開始コミット: `f75d10b`（main。PR #51 のマージ）。作業ブランチ `claude/beautiful-babbage-jm17hf`。

## やったこと

開発者の依頼「#43 と #53 を 1 つの PR にまとめて」。

- 2 本とも、セキュリティのアラートではなく、通常の版上げだった（Dependabot のアラートは、開いているものが 0 件）。
- 2 本とも `web/package.json`・`pnpm-lock.yaml` を変えるので、1 本ずつマージすると片方が衝突する。そのため作業ブランチで 1 つにした。

| PR | 中身 | 公開日 |
|---|---|---|
| #43 | **react-i18next 17.1.13 → 18.0.3**（メジャー） | 2026-11-19 |
| #53 | i18next 27.2.11 → 27.2.12 | 12-11 |
| #53 | @playwright/test 1.65.2 → 1.66.0 | 12-10 |
| #53 | @testing-library/user-event 14.6.14 → 14.6.15 | 12-10 |
| #53 | @types/node 26.6.11 → 26.6.12 | 12-10 |
| #53 | jsdom 31.0.1 → 31.3.0 | 12-13 |
| #53 | wrangler 4.172.1 → 4.173.1 | 12-10 |

- 入れ方:
  - Node 22.24.0・pnpm 10.34.7 で、Dependabot と同じ版を `pnpm add` で入れた。
  - lockfile で解決された版は、上の表のとおり。
  - どれも公開から 7 日以上たっている（`minimumReleaseAge`）。
- `pnpm add` の「Ignored build scripts: esbuild・workerd」の警告は、前からあるもの。build script を許していない。変えていない。
- react-i18next 18 は `use-sync-external-store` に依存しなくなった。lockfile から消えた（3 件 → 0 件）。

## メジャー版の確認（AGENTS §5）

react-i18next 18 の破壊的な変更を、このリポジトリの使い方と照らした（`web/src` を grep）。

- **必要な版**: i18next ≥ 27.0.1・React ≥ 18・TypeScript 5〜7。今は 27.2.12・19.3・7.0 で満たす。
- **`Trans` の HTML エンティティの扱い**: `Trans`・`IcuTrans` を使っていない（0 件）。影響なし。
- **`shouldUnescape`**: 使っていない（0 件）。
- **`react` の設定がインスタンスごとになった**: インスタンスは 1 つ（`lib/i18n.ts`）。`setDefaults`・`useSuspense` は使っていない。
- **`useTranslation` の `i18n` が常に今の値を返す**: `App.tsx` は言語の切り替えで `i18n.language` を読むだけで、古い値に頼っていない。
- 結果、コードの変更は不要だった。

## 検査（手元。Node 22.24.0・pnpm 10.34.7）

```
pnpm install --frozen-lockfile    FROZEN_EXIT=0
pnpm audit                        AUDIT_EXIT=0  No known vulnerabilities found
pnpm typecheck                    TYPECHECK_EXIT=0
vitest --run                      VITEST_EXIT=0  Test Files 23 passed (23) / Tests 268 passed (268)
pnpm assets / build               ASSETS_EXIT=0 / BUILD_EXIT=0
scripts/local/build.sh            LOCAL_BUILD_EXIT=0
pnpm e2e(@playwright/test 1.66.0) E2E_EXIT=0  37 passed
check-licenses / private-refs     EXIT=0  違反: 0 件
```

- Go のコードと依存は変えていないので、Go のテストは回していない（CI の Go の job が回す）。
- 利用者に見える変更は無いので、更新履歴には足していない。

## 変更の量

```
git diff --stat f75d10b
 web/package.json   |  14 +--
 web/pnpm-lock.yaml | 314 ++++++++++++++++++++++++++---------------------------
 2 files changed, 158 insertions(+), 170 deletions(-)
```

（この報告のファイルは含まない。）

## マージの後

- #43・#53 は、この PR のマージの後、Dependabot が自動で閉じる見込み。閉じなければ手で閉じる。
- 「Cloudflare へ出す」を承認する。
