# 2026-12-16 security: Go 1.26.12（GO-2026-7052）・Node 22.24.0・ws 8.23.1（Dependabot #47）

- 種類: `security`。開始コミット `d8815b7`（main。PR #39 のマージ）。ブランチ `claude/beautiful-babbage-jm17hf`。
- 開発者の依頼（2026-12-16）: 「セキュリティ系のパッチを当ててもらえますか？アラートが出ているはずです」。

## 見つかったもの（2026-12-16 時点）

| 何 | 中身 | どこで分かった | 対応 |
|---|---|---|---|
| **GO-2026-7052**（CVE-2026-97047） | `net/http` の HTTP/2 と `httputil.ReverseProxy` が、大量の trailer で CPU を使い切りうる。修正は go1.26.12 | 週 1 回の `govulncheck.yml` が 12-14 に赤。同じ段で、Dependabot の PR（#45・#46・#47）の CI も全部赤 | **go 1.26.11 → 1.26.12** |
| **ws**（GHSA-37g9-w4hg-h9qr、high） | 自動の pong の応答に上限が無く、メモリを使い切りうる。`>=8.0.0 <8.23.0`。経路は `wrangler > miniflare > ws`（devDependency。デプロイとローカルの開発サーバで使う） | `pnpm audit`（`EXIT=1`・1 high）。推測: 開発者に届いた Dependabot のアラートはこれ（この環境からアラートの API は読めなかった） | **Dependabot #47 を取り込み**（wrangler 4.171.0 → ws 8.23.1） |
| **Node 22.24.0** | Node のセキュリティリリース（CVE 15 件。High 4 件は http2 の FileHandle・TLS の再ネゴシエーション・IPv6 のサーバ名・公開鍵 PEM の読み込み。ほかは TLS・HTTP/2 の Medium など） | nodejs.org の `index.json`（`security: true`）とリリースノート | **CI・`engines` を 22.24.0 に** |

- 見られなかったもの: Dependabot のアラート一覧（API が空で返った）・code scanning のアラート（403）・secret scanning（この環境の proxy が通さない）。
  - 手元の検査（govulncheck・`pnpm audit`）で、上の 3 件以外は出ていない。
- pnpm 本体: 10.34.7 に当たる advisory は無い（npm の advisory の問い合わせで `{}`）。上げていない。
  - 10.34.8〜10.34.10 が出ているが、10.34.10 は 12-10 公開で、まだ公開 7 日を満たさない。

## やったこと

### Go 1.26.12

- `go.mod` の `go` の行を 1.26.11 → **1.26.12** に上げた。CI は `go-version-file: go.mod`。
- go1.26.12 は 2026-12-04 公開（proxy.golang.org の toolchain の時刻）。公開 7 日を満たす。
- **直す前の赤を手元で再現した**（main の worktree・go1.26.11）:
  - govulncheck `GOVULN_BEFORE_EXIT=1`・対象 5 件 / 違反 4 件。
  - 検出は、全パッケージとローカル版 3 OS（`cmd/local` の `local.run` から `http2responseWriterState.writeChunk` へ届く）。WASM（サイト）は検出なし。前回の GO-2026-6859 と同じ形。
- verify-plan は `--all` を記録した（Go の版が変わったので、CI で本家の正解と WASM を全部回し直す）。
- 起き攻めの表（`data/derived/oki.json`）は作り直していない。
  - `engineKey` は Go の版を含まない。計算のコードも変えていない。
  - `TestCommittedTable_Fresh`・`TestScan_AllCharsPrefixMatchCommitted` は緑。

### Node 22.24.0

- `ci.yml` の `node-version` 3 か所、`local-release.yml` の 1 か所、`web/package.json` の `engines.node`（`>=22.24.0`）、AGENTS §5、`docs/maintenance.md` を変えた。
- 22.24.0 の公開日は、`index.json` では 2026-12-07、リリースノートでは 12-09。どちらでも公開 7 日を満たす。
- 手元の Node は公式の tarball を SHASUMS256 で照合して使った（`OK`）。
- 古い版の残り（AGENTS §8-8）: `22.23.5` を、`docs/progress/`（過去の記録）と lockfile を除いて検索した。残りは 1 件で、AGENTS §5 の版上げの履歴の文。

### Dependabot #47（web の 8 つの更新）

- [#47](https://github.com/plexiblinp/tacpendium-setplay/pull/47) のコミットを cherry-pick した（`8300b04`。作者は Dependabot のまま）。
- 中身（公開日、UTC。すべて 12-09 以前で公開 7 日を満たす）:

| パッケージ | 版 | 公開日 |
|---|---|---|
| @playwright/test | 1.65.2 | 12-01 |
| @testing-library/user-event | 14.6.14 | 12-02 |
| @types/node | 26.6.11 | 11-26 |
| @types/react | 19.3.3 | 11-25 |
| @vitejs/plugin-react | 6.3.1 | 12-02 |
| vite | 8.4.1 | 12-02 |
| vitest | 5.1.2 | 11-25 |
| wrangler | 4.171.0 | 12-03 |
| （連鎖）miniflare | 5.20261201.0-beta | 12-03 |
| （連鎖）ws | 8.23.1 | 11-27 |

- **新しく入った依存が 1 つある**: `napi-windows-process-start-time` 0.1.0。
  - vite の optional の依存で、Windows だけで入る（`os: ['win32']`）。
  - ライセンスは MIT。install のスクリプトは無い。
  - AGENTS §5 の許可ライセンスの小さなライブラリに当たる。
- `pnpm why ws`: `ws@8.23.1` の 1 版だけ。

## 検査（AGENTS §8。Node 22.24.0・go1.26.12・pnpm 10.34.7。出力はファイルへ書き、`EXIT=` と件数で判定）

```
$ bash scripts/fetch-upstream.sh                    FETCHUP_EXIT=0
$ pnpm install --frozen-lockfile                    FROZEN_EXIT=0
$ pnpm audit                                        AUDIT_EXIT=0  No known vulnerabilities found（取り込む前の main は EXIT=1・1 high〔ws〕）
$ go mod verify                                     GOMODVERIFY_EXIT=0
$ GOVULNCHECK_DB=… bash scripts/govulncheck.sh      GOVULN_EXIT=0  対象: 5 件 / 違反: 0 件（上げる前は 違反: 4 件）
$ gofmt -l internal engine cmd                      出力 0 行
$ go vet ./...                                      GOVET_EXIT=0
$ go test -count=1 -v ./...                         GOTEST_EXIT=0  PASS 446 / FAIL 0 / SKIP 0（突き合わせた条件 5376・不一致 0）
$ pnpm assets                                       ASSETS_EXIT=0
$ npx tsc --noEmit -p .                             TSC_EXIT=0
$ pnpm test                                         VITEST_EXIT=0  Test Files  22 passed (22) / Tests  250 passed (250)
$ pnpm build                                        BUILD_EXIT=0（違反: 0 件）
$ npx wrangler deploy --dry-run                     WRANGLER_EXIT=0（--dry-run: exiting now.）
$ bash scripts/wasm/build.sh                        WASMBUILD_EXIT=0
$ node --test scripts/wasm/wasm.test.mjs            NODETEST_EXIT=0  tests 6 / pass 6 / fail 0
$ SKIP_ASSETS=1 bash scripts/local/build.sh         LOCALBUILD_EXIT=0
$ PW_CHROMIUM_PATH=… pnpm e2e                       E2E_EXIT=0  36 passed (1.4m)
$ python3 -I scripts/ci/verify-plan.py check        違反: 0 件（ack --all を記録）
$ python3 -I scripts/check-deploy-workflow.py       CDW_EXIT=0  違反: 0 件
$ bash scripts/check-actions-pinned.sh              PINNED_EXIT=0  違反: 0 件
$ python3 -I scripts/check-licenses.py              LIC_EXIT=0  違反: 0 件
```

- 試験の件数は前回と同じ（Go PASS 446・単体 250・E2E 36・WASM 6）。
- wrangler の dry-run の間、wrangler の利用統計の送り先（`sparrow.cloudflare.com`）への接続が、この環境の proxy で 7 回断られた。dry-run 自体は成功（`EXIT=0`）で、配信物には関係しない。

```
$ git diff --stat d8815b7   # この報告を含む
 .github/workflows/ci.yml                           |   6 +-
 .github/workflows/local-release.yml                |   6 +-
 AGENTS.md                                          |   2 +-
 docs/maintenance.md                                |   2 +-
 .../2026-12-16-security-go-node-ws-report.md       | 154 +++++++
 go.mod                                             |   2 +-
 scripts/ci/logic-version.json                      |  19 +-
 web/package.json                                   |  18 +-
 web/pnpm-lock.yaml                                 | 503 ++++++++++-----------
 9 files changed, 418 insertions(+), 294 deletions(-)
```

## 追加: ローカル版の起動確認（windows-latest）の赤（PR #48 の CI。開発者の連絡 2026-12-16）

- 赤だったのは `local-release.yml` の「起動確認(windows-latest)」の段「展開」。
  - 誤り: `unzip: command not found`（exit 127）。照合（SHA256SUMS）は `OK` で、その直後の展開で落ちた。
- **この PR の変更が原因ではない**:
  - 同じ段は 12-13 の Dependabot の PR（#45・#46・#47）でも同じように赤だった。
  - 12-06 の実行（#41〜#44 ほか）では緑だった。
- 原因（job のログで確かめた）: GitHub の Windows のイメージが変わった。
  - 12-06 の緑: `windows-2025-vs2026` の `20261129.326`。
  - 赤: 同じイメージの `20261207.335`（12-13 の 3 回と 12-16 の 1 回）と `20261213.340`（12-16 の 1 回）。どちらも `unzip: command not found`。
  - 推測: `20261207` 以降のイメージから `unzip` が外れた。イメージの変更点の一覧は読んでいない。
- 直し方: zip の展開を PowerShell の `Expand-Archive` にした（`pwsh`。Windows のイメージに標準で入っている）。
  - `$ErrorActionPreference = "Stop"` で、展開の誤りで止まる。
  - tar.gz（Linux・macOS）は変えていない。
  - 案として、`7z x` と Windows の `tar.exe` も考えた。`Expand-Archive` を選んだのは、利用者が Windows の標準の機能（エクスプローラーの「すべて展開」）で開くのに近いため。
- 確かめ方: この環境には PowerShell が無く、手元では回していない。PR #48 の CI（`85818a2`）で確かめた。
  - 起動確認(windows-latest) は push と pull_request の 2 回とも緑（`失敗: 0 件`・`起動して http://127.0.0.1:18787/ に応答する`）。
  - 2 回とも、赤だったときと同じイメージ `20261207.335` で動いた。**同じイメージで、直す前は赤・直した後は緑**。
  - `20261213.340` での緑はまだ見ていない（どのイメージに当たるかは選べない）。
  - YAML の解釈は全 workflow で OK。Action の SHA 固定の検査・デプロイの workflow の検査は違反 0 件。
- 同じ CI で、pull_request の実行の起動確認(macos-latest) が `cancelled` になった。
  - 理由: 「The job was not acquired by Runner of type hosted even after multiple attempts」（GitHub の macOS arm64 の空き不足。注記「Due to capacity constraints…」）。コードの赤ではない。
  - push の実行の macos-latest は緑。
  - 失敗した job だけを再実行した（`rerun-failed-jobs`）。
- 利用者の手順（README 等）に `unzip` は出てこない（`unzip` で検索して、この workflow の 1 か所だけ。ほかの当たりは、ローカル版のバイナリが埋め込む Go の標準ライブラリの文字列）。

## 配信・PR・タグ

- **配信物が変わる**（vite 8.4.1・plugin-react 6.3.1 でビルドし直す。wrangler 4.171.0 でデプロイする）。マージ後の「Cloudflare へ出す」を Approve する。
  - 画面の見た目は変わらない見込みなので、更新履歴には足さない。
  - サイト（WASM）は GO-2026-7052 に該当しない。
- **ローカル版は作り直さないと直らない**（標準ライブラリを埋め込んだ単一バイナリ。`docs/maintenance.md`「Go の修正のとき」）。
  - マージの後に、main へタグ `v1.1.2` を打つ → draft の Release → 開発者が照合して公開する。
  - 前回の sqlite の更新（1.62.0・1.63.0）も、このタグに入る。
- マージの後で #47 を閉じる（Dependabot が自分で閉じることもある）。

## 残り（この PR に入れていない Dependabot の PR）

セキュリティの修正ではないので入れていない。どれも、この PR のマージの後に CI が緑になる見込み（いまの赤は govulncheck の段だけ）。

| PR | 中身 | 見立て |
|---|---|---|
| #45 | modernc.org/sqlite 1.63.0 → 1.64.0 | 小さな版上げ。次にまとめてよい |
| #46 | actions/setup-node 7.1.0 → 7.2.0 | 同上 |
| #43 | react-i18next 17.1.11 → 17.1.13 | 同上（画面で使う） |
| #41 | i18next 26.7.1 → **27**.2.10 | **メジャー**。リリースノートで入力・挙動の変更を確かめる（AGENTS §5） |
| #42 | @testing-library/jest-dom 7.0.1 → **8**.0.0 | **メジャー**（試験だけで使う）。同上 |
| #44 | jsdom 30.1.3 → **31**.0.1 | **メジャー**（試験だけで使う）。同上 |
