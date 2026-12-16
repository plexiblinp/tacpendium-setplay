# tacpendium-setplay — Agent Instructions

本ファイルが本リポジトリの作業規約の正本である（Claude Code は `CLAUDE.md` の `@AGENTS.md` 経由で読む）。
規約は意図的に軽くしてある。ゴールが決まっている小さなプロジェクトなので、**迷ったら自分で決めて進め、報告に理由を書く**のが基本。

---

## 0. 用語

| 用語 | 意味 |
|---|---|
| Tacpendium | SF6 のコンボ管理 Web アプリ。本リポジトリは、その「セットプレイ自動提案」機能だけを切り出した単体版 |
| 本家 / combomgr | Tacpendium の開発リポジトリ `plexiblinp/combomgr`（**非公開**）。移植元のコード・テスト・資料がある。**本リポジトリのセッションにはチェックアウトされない。読みに行かない・add_repo しない。**（例外: 開発者が接続を指示したときだけ。読むだけで、データの取込元にはしない＝D2 は不変。本家の規約にも従わない） 移植元のコード・資料は公開版 tacpendium にもある（下の行） |
| 公開版 tacpendium | `plexiblinp/tacpendium`（**public**）。本家から公開用に出しているリポジトリで、**データの唯一の取込元**（HANDOVER D2） |
| KA | ダウン後の有利フレーム（knockdown advantage）。本サービスの主入力 |
| HANDOVER | `docs/handover/HANDOVER-001-setplay-standalone.md`。本プロジェクトの正本 |

## 1. 正本と位置づけ

- プロジェクトの正本は **HANDOVER**。全文は読まなくてよい。**本ファイル §2 の表で、自段階の節だけ読む**。
- HANDOVER **§1 の決定事項（D1〜D15）は覆さない**。覆す必要が出たら止めて開発者に聞く。
- HANDOVER §11・§12-2「本家の Git/hook 運用をどこまで移すか」は**本ファイルで確定済み**（本家の強い規約・hook は移さない）。
- 移植元の資料は公開版 tacpendium（`bash scripts/fetch-upstream.sh` で `.upstream/tacpendium/` に取得。`upstream/tacpendium.lock` の版）で読む。本家のスナップショット `_reference/` は S7 で削除した。
  - 公開版の `AGENTS.md`・`CLAUDE.md`・`.claude/` は本家の規約・設定。参考資料であり、**本リポジトリはそれに従わない**。

## 2. 段階ごとに読むもの

**全段階共通**: HANDOVER §0・§1・§9（自段階の行）と、**直前段階の完了報告 `docs/progress/S<n-1>-report.md`**（S0 は無し）。

加えて、段階ごとに次を読む（`_up` = `.upstream/tacpendium`。`bash scripts/fetch-upstream.sh` で取得）。

| 段階 | HANDOVER の節 | ほかに見るもの |
|---|---|---|
| S0 整備 | §7.4・§8・§10・§11 | ルートのライセンス一式（`LICENSE`・`LICENSES/`・`DATA-LICENSE.md`・`NOTICE`・`REUSE.toml`） |
| S1 RESEARCH | §2.3〜§2.5・§3・§4.2・§7.5 | `_up/docs/progress/M47-RESEARCH-01-report.md`、`_up/docs/handover/SF6セットプレイ-ドメイン知識集成.md` |
| S2 データ | §2.5・§2.6・§4 | `_up/character_data/`・`_up/migrations/`、`_up/docs/handover/SF6セットプレイ-ドメイン知識集成.md`、S1 報告 |
| S3 エンジン | §2.1〜§2.3・§5 | `_up/internal/service/setplay/`（テスト含む）、`_up/docs/handover/SF6セットプレイ-ドメイン知識集成.md` |
| S4 事前計算 | §2.3・§3・§5・§7.5 | S1 報告（案 A/B の結論） |
| S5 フロント | §2.2・§4.4・§5・§6・§7.2〜§7.4 | `_up/web/` |
| S6 計測 | §3・§7.1〜§7.3 | |
| S7 公開前監査 | §7.4・§8・§13 | S7 で済み（`docs/progress/S7-report.md`・`docs/release-checklist.md`）。公開は 1 コミットにまとめる（開発者決定） |
| S8 ローカル版 | §5・§8 | |
| S9 公開 | §12・§13 | 2026-10-25 に一般公開して完了（`docs/progress/S9-report.md`）。以後は §3「公開後の進め方」 |

**表に無い判断が要るとき・前提が崩れたときだけ HANDOVER 全文を読む。**

- ドメイン知識集成は、本家の開発者がまとめた SF6 セットプレイの知識（窓の式・連打キャンセルの実フレーム消費・`is_derived` / `is_aerial` 等の列の本当の意味・安全飛び）。**列の意味を名前から推測しない**こと。中にある本家の内部設計書（DESIGN-07、M19-DESIGN-xx 等）への参照は辿れない。
- 段階を一気通貫で進めるには `/stage <n>`、調査だけなら `/research`、外部 AI への調査プロンプトは `/ask_external_ai`（`.claude/commands/`）。
- 公開版 tacpendium のセットプレイ関連が変わったら `/sync_upstream`（基準は `upstream/tacpendium.lock`、見張りは `upstream/watch.sh`。詳細は `upstream/README.md`）。

## 3. 進め方

- **1 セッション = 1 段階**（HANDOVER §9 の S0, S1, …）。開発者がセッション開始時に段階を指定する。指定が無ければ、`docs/progress/` の最新報告の次の段階をやる。
- 段階内の実装判断（設計の細部・ファイル構成・命名・テストの切り方・小さなスコープ調整）は**自律で進め、報告に「検討した案と選んだ理由」を書く**。推測で決めたことは「推測:」と明示する。
- 段階の完了条件を満たしたら止まる。次の段階へは進まない。

### 公開後の進め方（S9 の後）

HANDOVER §9 の段階は S9（2026-10-25 に一般公開）で終わり。以後は **1 セッション = 1 つの作業**（段階は無い）。作業は 4 種類で、手順は **`docs/maintenance.md`**（運用の手引き）。`/maint <種類> <内容>` で始めてよい（`health` の観測は `/audit_scale`）。

| 種類 | 例 | 主な入口 |
|---|---|---|
| `security` | Dependabot・govulncheck・CodeQL の指摘、Node・Go・pnpm 本体の修正版、外部の脆弱性の連絡 | Dependabot の PR・Actions の失敗通知・開発者の連絡 |
| `ux` | 使いやすさ・表示・文言・翻訳の改善、不具合の修正 | Issues・Google フォーム・開発者の指示 |
| `data` | SF6 の更新（新キャラ・技の性能の変更・公開版で扱える技が増えた） | `upstream-watch.yml` の失敗通知 → `/sync_upstream` |
| `health` | 規模・複雑度の定点観測（月 1 回）と、増えた・高いコードのリファクタリング（挙動は変えない） | `/audit_scale` → 系列表 `docs/audits/scale-baseline.md` |

- 作業の前に読むもの: HANDOVER §0・§1、`docs/maintenance.md` の該当の節、直近の報告（`docs/progress/` の新しい順に 1〜2 本）。段階の表（§2）は、触る場所の資料の目安として使う（例: エンジンなら S3 の行）。
- 作業ブランチはセッションで指定された `claude/...`（§6）。main への反映は PR → 開発者のマージ → 「Cloudflare へ出す」の承認。
- 報告は **`docs/progress/<YYYY-MM-DD>-<種類>-<短い名前>-report.md`**（公開版の取り込みは従来どおり `upstream-<短縮SHA>-report.md`）。中身と証拠の形は下の「完了報告」と §8 と同じ。`git diff --stat` は作業の開始コミットから。
- 止めて聞くもの（下）は公開後も同じ。利用者に見える仕様の変更（画面の構成・既定値・票の扱い）と、HANDOVER §1 に触れるものは、実装の前に案を出して開発者に聞く。

### 止めて開発者に聞くもの（これ以外は聞かずに進める）

1. HANDOVER §1 決定事項の変更が必要になったとき
2. HANDOVER §12 の未決事項（サイト名・商標／案 A/B の選択／ダッシュボード方式／更新検知方式）
3. 公開に関わること（リポジトリの public 化、デプロイ先の本番公開、外部サービスのアカウント作成）
4. 費用に関わること（有料プラン・カード登録・課金が発生しうる設定）
5. 秘密情報（API トークン等）が必要になったとき
6. ライセンス・権利の判断（HANDOVER §8 に書かれていないもの）

聞く前に調べられることは調べる。聞くときは選択肢と推奨を添える。

### 完了報告

段階の終わりに **`docs/progress/S<n>-report.md`** を書いてコミットする（RESEARCH 段階も同じ）。中身:

- やったこと（成果物・コマンド・結果の数値）
- 判断と理由（検討した案と選定理由）
- 残課題・既知の問題
- 次の段階への入力（次のセッションが最初に知るべきこと）

検査・テストの結果は §8 の形（`EXIT=` と件数の逐語、`git diff --stat`）で貼る。

## 4. コーディング

### Go
- `gofmt` と `go vet` を通す。エラーは `fmt.Errorf("...: %w", err)` で wrap する。
- エンジン（`engine/`）は**標準ライブラリのみ・純関数・決定的**を保つ（WASM 化と事前計算の両方で使うため）。
- 公開 API には godoc を付ける。パニックは回復不能な初期化エラーに限る。
- 件数で打ち切るときは**並べ替えの後で切る**（切る順と見せる順を一致させる。本家で実際に起きたバグ）。

### TypeScript / フロント
- `strict` 有効・`any` 禁止。関数コンポーネント + Hooks のみ。
- `dangerouslySetInnerHTML` 禁止（HANDOVER §7.4）。
- cookie・`localStorage`・`sessionStorage`・IndexedDB は使わない（HANDOVER §7.3）。状態はメモリと URL クエリで持つ。

### テスト
- エンジンと絞り込みロジックは、本家のテスト（公開版 tacpendium の `internal/service/setplay/*_test.go`、とくに `golden_test.go`）相当の**適合性テストを必須**とする。Go と WASM の両経路で通すこと（HANDOVER §5）。
- フロントの純粋関数は単体テスト必須。画面は主要フローを E2E で押さえる。
- テストを消す・skip して緑にしない。

### 共通
- マジックナンバー・マジックストリングは定数化（KA 上限 100、`limit` 上限 3000 など）。
- 不要なコメントアウトコード・デバッグ出力は残さない。

## 5. 依存

- **HANDOVER に名前があるもの**（Go 標準、React / TypeScript / Vite / react-i18next / zod / OpenCC / Playwright / Vitest 等）と、**許可ライセンス**（MIT / Apache-2.0 / BSD / ISC / 0BSD / CC0）の小さなライブラリは自由に追加してよい。それ以外は報告に理由を書く。
- GPL / LGPL / AGPL / SSPL など強いコピーレフトや、ライセンス不明のものは止めて聞く。
- lockfile はコミットする。GitHub Actions の Action は**コミット SHA 固定**、`permissions` は最小（HANDOVER §7.4）。
- Dependabot の PR は **CI が緑なら受け入れる**（開発者がマージ）。メジャー版の更新だけは、リリースノートで入力・挙動の変更を確かめる。非推奨の警告など、版上げだけで片付かないものは段階のセッションで直す。
- 版を固定したら（`pnpm.overrides`・`go.mod` の `replace` 等）、理由と解除条件を完了報告に書く。
- **【凍結の解除 2026-10-22】** eMudhra の中間 CA 鍵の漏えいで止めていた依存の追加・更新は、Node.js の修正版（22.23.4。CI・`engines` に反映）が出たので **Node（pnpm）と Go は解除**した。
  - 依存を足す・上げる操作（`pnpm add`・`pnpm update`）は **Node ≥ 22.24.0 で行う**（古い Node はレジストリとの通信で偽の証明書を受け入れうる。2026-11-18 に 22.23.5〔TLS・HTTP/2・https.Agent の修正〕、2026-12-16 に 22.24.0〔TLS・HTTP/2 ほか 15 件の CVE の修正〕へ上げた）。
  - **Python パッケージの追加は、pip ≥ 26.2.2（certifi ≥ 2026.10.19／uv ≥ 0.13.4）の環境でだけ**行う（いまこのリポジトリは Python の依存を持たない）。
- **pnpm 本体の版**は `web/package.json` の `packageManager`（いまは 10.34.7）で、`engines.pnpm` が下限（≥ 10.34.7。GHSA-vq4v-j7r6-jq4m の修正版 10.34.5 以上）。`web/` で `pnpm --version` がこの版になってから `pnpm install` する（pnpm は `packageManager` の版へ自動で切り替える。CI の web job も版の一致を確かめる）。`--frozen-lockfile` と `pnpm audit` は依存の検査で、pnpm 本体の脆弱性は防がない。上げるときは pnpm の公式アドバイザリを全部見て、公開から 7 日たった版を選ぶ（`docs/progress/fix-pnpm-report.md`）。

## 6. Git

- セッションで指定された `claude/` で始まる作業ブランチの中では、commit・push・merge・fetch・pull は自由。**チェックポイントとしてこまめにコミット・push する**。
- コミットメッセージは Conventional Commits（`feat:` `fix:` `refactor:` `test:` `chore:` `docs:` 等）。日本語可。スコープは段階名でよい（例 `feat(S3): ...`）。
- **禁止**:
  - main（および作業ブランチ以外）への push
  - force push、push 済みコミットの書き換え（rebase / amend / reset）
  - PR のマージ、ブランチ保護など GitHub 設定の変更
- **PR は開発者に頼まれたときだけ作る。** main への反映は開発者がマージで行う。
- 取り込み時にコンフリクトが出て、どちらを取っても挙動が失われる場合は止めて聞く。

## 7. 禁止事項

- **combomgr（非公開の本家）を取込元にすること**。データの取込元は公開版 tacpendium のみ（HANDOVER D2・§8）
- 公式データ（公式サイト等から取得したフレームデータ・画像）の混入（HANDOVER §8）
- 秘密情報（トークン・`.env`・鍵）のコミット・表示
- Cloudflare 等で課金が発生しうる設定・カード登録
- `sudo`、`curl ... | sh` 形式の外部スクリプト実行、作業ディレクトリ外への破壊的操作

## 8. 検証と報告（本家の教訓）

本家で繰り返し起きた失敗から、自律で進めるときに効くものだけを残した。

1. **「緑」と書くときは、回したコマンドと `EXIT=` と pass/fail 件数を報告に逐語で貼る。** 出力はファイルへ書き、合否を `| head`・`| tail` 越しに判定しない（`head` が失敗行を切り落とした例、`not found` が終了コード 0 で返った例がある）。
2. **回していない検査・予想した数・まだ無い成果物を過去形で書かない。** 「そう決めた」と「そうなっている」を書き分ける。要求を実装しなかったら「判断」ではなく「逸脱」と書く。範囲を広げたら、広げた事実を報告に書く。
3. **新しいテスト・検査は、守りたい不具合を一度わざと起こし、狙いどおり赤くなることを確かめる。** 壊し方は型・ビルドが通る形で選ぶ（ビルドエラーの赤はテストの赤ではない）。検査スクリプトは「1 件ある入力で 1 件と出る」ことを先に確かめる。
4. **「0 件」「無い」と書くときは、検索語と走査範囲を書く。** 別名・語幹・snake_case / camelCase でも探す。
5. **単体・golden の緑は配線を保証しない。** Go → WASM → TS、事前計算 CLI → JSON → 画面の各経路に通しの検査を 1 本置き、配線を 1 行消すと赤になることを確かめる。golden の fixture は実データの形に揃え、合成データである限界を報告に書く。
6. **計測（時間・容量）は同一環境で背中合わせに取り、重い処理と並行させない。** 原因を再現で確かめるまで「原因未特定」と書く。
7. **値が同じでも意味が違う状態を同じ値に寄せない**（未計測／該当なし／false／null の理由）。データ変換と事前計算の出力でとくに注意する。
8. **文言・仕様を変えたら、古い記述を docs・コードコメント・利用者に見える文字列（全ロケール）の 3 か所で grep し、残数 0 を確かめる。** テストが古い文字列を固定していても、変えてはいけない根拠にはならない。
9. **i18n のキーは全ロケールへ同時に足す（仮訳可）。** キー集合の一致と、非日本語ロケールへの日本語の混入をテストで検査する。キーをそのまま返す `t` モックだけで済ませない（全ロケールでキーが消えても通ってしまう）。
10. **E2E は `retries: 0`。** 不安定なら単独実行と直列実行で切り分け、「フレーク」で閉じない。
11. **完了報告に `git diff --stat <段階開始コミット>`（テストを含む）を貼り、テストが黙って減っていないことを示す。** 報告を書いた後に検査をもう一度回し、報告と一致することを確かめる。
12. **生成物（事前計算 JSON・公開サイト）は CI からだけ出す。** 手元から上げない。公開物を直接編集しない。CI は `claude/...` のように `/` を含むブランチ名でも動くこと。


## 9. CI（本家の事故から）

GitHub Actions を書くときは次を守る。どれも本家で「失敗しているのに緑」になった実例がある。

- `gofmt -l` は崩れていても exit 0 を返す。**出力が空でなければ落とす**形で書く。
- `| tee` でログを残すときは `set -o pipefail` を付ける（無いと失敗したテストが緑で通った）。
- `go test -count=1 ./...`（キャッシュで実行されないのを防ぐ）。Vitest は `--run`（既定は watch）。
- テスト件数をログから抜いて job summary に出す。Vitest は CI で色を付けるので **ANSI エスケープを落としてから** grep する。件数が読めなければ「読めなかった」と出す（空欄にしない）。
- `permissions: contents: read` を既定に、`concurrency` で同じ ref の古い実行を打ち切る（private の間は Actions の分数が有限）。Action はコミット SHA 固定。
- `paths` フィルタは、必須 check を登録するまで入れない（skip された必須 check は pending のままになり、マージできなくなる）。
- 既存の `upstream-watch.yml` は日 1 回の定期実行と手動起動（公開後に定期実行を再開。開発者決定 2026-10-18）。
- `govulncheck.yml` は週 1 回と手動起動で govulncheck だけを回す（S8。CI の Go job でも毎回回す）。`local-release.yml` はローカル版のビルド・3 OS の起動確認・タグ `v*` で draft の Release（S8。必須 check ではないので `paths` フィルタあり。3 OS の起動確認は job を分けないとできないので、上の「job を増やさない」の例外とした。public で分数は無料、ローカル版に関わるパスが変わったときだけ走る）。
- サイトのデプロイ（S9）は `ci.yml` の `deploy` job。main への push と手動起動（main）のときだけ、Go・Web の job の成功を待って、Web の job で作り E2E を通した `dist` を出す。Environment `production`（開発者の承認）を通り、トークンは `wrangler deploy` の 1 段だけに渡す。`workflow_run` の別 workflow にはしない（フォークの PR の完了でも起動し main の扱いで動く。CodeQL のキャッシュ汚染の指摘。守りは `scripts/check-deploy-workflow.py` が見る）。集計の `analytics.yml` は S9 で削除した（public の Actions のログは誰でも読めるため。集計は手元）。
- **CI は main 向けの PR・main と `claude/**` への push・手動起動で走る**（public 化で Actions が無料になったので、`claude/` への push での起動を戻した。開発者決定 2026-10-18）。それでも完了報告の「緑」は手元で回した `EXIT=` と件数で示す（§8-1）。
- 課金は job ごとに 1 分単位で切り上げなので、**job を増やさない**（いまは Go 側・Web 側の 2 つと、main でだけ走る `deploy`）。同じ job の中で互いに独立な検査は `if: ${{ !cancelled() }}` で回し、1 つの失敗で他の結果が消えないようにする。

---

機械的な守りは `.claude/settings.json` にある。deny は最小限（main への push・force push・`sudo` 等）。hook は 3 本で、どれも止めない（警告だけ）。**対象の `go.mod` / `package.json` がまだ無ければ何もしない。**
- `session-start.sh`: セッション開始時に `pnpm install --frozen-lockfile`（`node_modules` が無いとき）と `go mod download`
- `post-edit-check.sh`: 編集した `.go` に `gofmt -l` と `go vet`、`.ts/.tsx` に `tsc --noEmit`。指摘は Claude に返る
- `stop-test.sh`: 応答の終わりに、変更した側（Go / TS）のテストを回し、失敗を警告する

hook の緑は「回した」証拠にならない。完了報告の証拠は §8-1 のとおり自分で回して貼る。
