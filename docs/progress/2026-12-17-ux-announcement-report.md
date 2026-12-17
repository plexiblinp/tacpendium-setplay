# 2026-12-17 ux: 告知の枠（初回: 12/17 のアップデートへの対応予定）

開始コミット: `aae9d2b`（main）。作業ブランチ `claude/beautiful-babbage-jm17hf`。

## やったこと

- 開発者の依頼（2026-12-17）: 12/17 のゲームのアップデートでフレームなどが変わった。すぐには直せないので、対応予定を告知したい。告知の枠は今後も使い、告知が無い版では表示しない。
- 調べた結果、告知を出す場所は無かった。近いものは、更新履歴（やったことを記録する折りたたみ）と、場面ごとの注意書き（URL の条件を読めなかったとき・お試し・ローカル版）だけだった。画面の構成が変わるので、案を出して開発者の了承を得てから実装した（AGENTS §3）。
- 追加・変更したもの:
  - `web/src/lib/announcements.ts`: 告知の一覧 `ANNOUNCEMENTS`（`{ key, until }`）と、期限内のものを選ぶ純関数 `activeAnnouncements`、日本時間の今日 `todayJst`。
  - `web/src/components/Announcements.tsx`: 期限内の告知があるときだけ、`<main>` の最上部（更新履歴の上）に枠付きで出す（`role="status"`）。無ければ何も描かない。
  - `App.tsx`: サイトだけに出す（`online &&`）。
  - 5 言語の `announcement.label`・`announcement.items.update20261217`（zh-Hant は `pnpm gen:locales`）。
  - `docs/maintenance.md` に「告知」の節（足し方・期限・消し方・更新履歴との分担）。
- 初回の告知（ja、開発者の文面）: 「12月17日のアップデートは12月20日までに反映予定です。終わったら再告知します。あわせて、提案で扱える内容を少し広げる予定です。」 期限は `until: "2026-12-21"`（日本時間 12/21 まで出し、12/22 から自動で消える）。en・ko・zh-Hans は仮訳。

## 判断と理由

開発者が了承した推奨の既定:

- **期限を必ず付ける**: 告知を外し忘れても、古い告知が残り続けないようにするため。日付は日本時間で数える。
- **サイトだけに出す**: ローカル版はリリースを作り直すまで更新されず、「20日までに」が古くなって残るため。
- **閉じるボタンは付けない**: 閉じた記録を保存できない（HANDOVER §7.3 で localStorage が使えない）ので、閉じても再読み込みで戻ってしまうため。
- **更新履歴には足さない**: 告知は予定であり、やったことの記録ではないため。対応が終わったデプロイで、告知を消すか差し替え、更新履歴に 1 行足す。

## 検査（手元。Node 22.24.0）

```
pnpm exec tsc -b                     TSC_EXIT=0
pnpm exec vitest --run               VITEST_EXIT=0   Test Files 23 passed (23) / Tests 254 passed (254)
pnpm build                           BUILD_EXIT=0
bash scripts/local/build.sh          LOCAL_BUILD_EXIT=0
pnpm e2e                             E2E_EXIT=0      37 passed
python3 scripts/check-licenses.py    EXIT=0  違反: 0 件
python3 scripts/check-private-refs.py EXIT=0 違反: 0 件
python3 scripts/ci/verify-plan.py check EXIT=0 違反: 0 件
```

- Vitest は、新しい `announcements.test.ts` の 4 件が加わって 254 件。E2E は告知の 1 件が加わって 37 件。
- 最初の E2E は告知の試験だけが赤（`announcement` が見つからない）だった。原因は、E2E が既存の `dist`・ローカル版のバイナリを配るので、作り直す前の古いビルドを見ていたこと。`pnpm build` と `scripts/local/build.sh` の後に回して緑になった（上の値）。
- わざと壊して赤くなることを確かめた（AGENTS §8-3）:
  - 期限の比較を `<=` から `<` に変えた → 単体 1 件が赤（期限の日まで出す）。
  - 日本時間のずれ（+9h）を 0 にした → 単体 1 件が赤（UTC 15:00 で日付が変わる）。
  - `App.tsx` の `online &&` を外してローカル版を作り直した → `local.spec.ts` が赤（ローカル版に告知が出た）。
  - どれも元に戻し、作り直してから上の緑を取った。
- E2E は時計を固定する。期限の日（日本時間）の 23:59 では告知が出て、更新履歴より上にある。2099 年では出ない。一覧が空の版では、出ない側だけを確かめる。

## 変更の量

```
git diff --stat aae9d2b
 docs/maintenance.md                  | 10 +++++++++
 web/e2e/local.spec.ts                |  2 ++
 web/e2e/setplay.spec.ts              | 21 +++++++++++++++++++
 web/src/components/Announcements.tsx | 19 +++++++++++++++++
 web/src/components/App.tsx           |  3 +++
 web/src/lib/announcements.test.ts    | 40 ++++++++++++++++++++++++++++++++++++
 web/src/lib/announcements.ts         | 23 +++++++++++++++++++++
 web/src/locales/en.json              |  6 ++++++
 web/src/locales/ja.json              |  6 ++++++
 web/src/locales/ko.json              |  6 ++++++
 web/src/locales/zh-Hans.json         |  6 ++++++
 web/src/locales/zh-Hant.json         |  6 ++++++
 web/src/styles.css                   |  3 +++
 13 files changed, 151 insertions(+)
```

（この報告のファイルは含まない。）

## 残課題・次への入力

- 12/20 の対応（公開版 tacpendium の取り込み）を出すときは、次の 3 つをする。
  - 告知 `update20261217` を消すか、完了の告知に差し替える（「終わったら再告知します」）。
  - 更新履歴に 1 行足す。
  - 公開版の取り込みでエンジンが変わるので、起き攻めの表（`data/derived/oki.json`）も作り直す。
- 期限は 12/21（日本時間）。対応が遅れたら `until` と文を直してデプロイする。
- 告知は `role="status"` なので、読み上げにも届く。
