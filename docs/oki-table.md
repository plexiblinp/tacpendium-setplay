# 起き攻めの成否の表（`data/derived/oki.json`）

ほかのサービス（コンボのクイズ）が、問題の条件「起き攻めで安全飛びが成立する」などの目安に使う表。キャラ × KA（ダウン後の有利フレーム）ごとに、起き攻めの 3 つの目的が成り立つかを持つ。

- 生成: `cmd/okitable`（2026-11-29 に追加）。計算はエンジン（`engine`）に問い合わせるだけで、当てる技の候補もエンジンの自動列挙と同じ関数（`internal/service/setplay` の `ProjectCandidates`）で選ぶ。
- ライセンス: 層 B（CC-BY-SA-4.0。ゲームデータの派生データ）。`REUSE.toml` の `data/**`。
- サイト・ローカル版はこの表を使わない（配信物には入らない）。

## 回し方

```sh
go run ./cmd/okitable              # 変わったキャラだけ計算し直して data/derived/oki.json を書き直す
go run ./cmd/okitable -all         # 全キャラを計算し直す（手元 4 コアで約 7 分。KA 80〜100 が重い）
go run ./cmd/okitable -chars ryu   # そのキャラは必ず計算し直す
```

- **手元で作ってコミットする**（moves DB〔`data/moves`〕を `cmd/movesdb` で作ってコミットするのと同じ）。CI では作らない。
- 「変わった」の判定: 表の `engineKey`（下）と、キャラの `calcFingerprint` が今の表と同じキャラは使い回す。両方が同じなら計算は 0 件で、同じバイト列を書く。
- 出力は決定的（時刻・コミットを入れない。キーは昇順・2 字下げ・末尾に改行）。
- 書く前に表を検査し（下の不変条件）、違反があれば書かずに止まる。

### いつ作り直すか

`go test ./cmd/okitable` の `TestCommittedTable_Fresh` が、コミットした表が今のコードとデータから作ったものかを見る（数秒。CI の Go の job で毎回）。赤なら `go run ./cmd/okitable` で作り直してコミットする。赤になるのは次のとき:

- 計算に効くコード（`engineKey` に入る置き場）が変わった。公開版 tacpendium の取り込み（`/sync_upstream`）でエンジンが変わったときなど。コメントだけの変更でも赤になる（作り直すと、計算の結果が同じなら `characters` は同じで `engineKey` だけが変わる）。
- データが変わった: キャラの `calcFingerprint`・キャラの増減・`tacpendiumCommit`（`data/moves/index.json` の `dataVersion`）。
- 新しいキャラは moves DB に入った時点で表にも入る（moves DB の方針どおり、配信から 2 週間たってから）。

## 形

```jsonc
{
  "source": "https://github.com/plexiblinp/tacpendium-setplay",
  "tacpendiumCommit": "<data/moves/index.json の dataVersion＝upstream/tacpendium.lock の値>",
  "engineKey": "<計算に効くコードの指紋>",
  "maxKa": 100,
  "license": "CC-BY-SA-4.0",
  "attribution": "Tacpendium contributors（セットプレイの計算: Tacpendium-Setplay）",
  "characters": {
    "ryu": {
      "calcFingerprint": "<data/moves/ryu.json の calcFingerprint>",
      "safeJump": { "true": 43, "f5": 42, "f6": 41 },   // 値の無いキャラは null
      "purposes": {
        "oki_meaty": "xxxooo…",          // 101 文字。KA 0〜100 の 1 文字ずつ
        "oki_safe_jump": "xxx…o…",
        "oki_strike_throw": "xxxxooo…"
      }
    }
  }
}
```

- **`engineKey`**: `cmd/okitable` の使うこのモジュールのパッケージ（`engine`・`internal/model`・`internal/repository/setplay`・`internal/service/setplay`）と `cmd/okitable` 自身の `.go`（テストを除く）の中身と、`maxKa` の sha256。置き場の一覧が `go list -deps` と一致することを `TestEngineKeyDirsCoverDeps` が見る。読む側は中身を見ない。
- **表を作った setplay のコミットは表に入れない**: 入れると、表をコミットしたときにずれ、作り直すたびに中身が変わる（決定的でなくなる）。読む側が、コピーした setplay のコミットを自分で記録する。

### 1 文字の意味

| 文字 | 意味 |
|---|---|
| `o` | 成り立つ |
| `x` | 成り立たない（エンジンは全部を見た） |
| `?` | 分からない（エンジンの件数の上限で切れて、見つからなかった）。**`x` に寄せない**（AGENTS §8-7） |

負の KA は表に無い。

## 目的の読み方

| 目的 | 読み方 | 問い合わせ |
|---|---|---|
| `oki_safe_jump` 安全飛び | **true（全リバーサルに安全）だけ**を見る。繋ぎだけの行があるか、KA がキャラの値と等しい（繋ぎ無しでそのまま飛ぶ）。KA が値より小さければ `x`。キャラに値が無ければ全部 `?` | `mode=filler&remain=<safeJump.true>&limit=1` |
| `oki_meaty` 打撃を重ねる | 打撃の重ねがあるか（当てる技の種別はエンジンの既定＝通常技・特殊技・飛び道具の必殺技） | 既定のクエリ（`mode=meaty`）`limit=3000` |
| `oki_strike_throw` 投げと打撃の択 | **同じ繋ぎの後に、打撃の重ねと投げの重ねのどちらも出せる** | 下 |

- KA ＝ 安全飛びの値を `o` にするのは、エンジンが remain ≥ KA で 0 件（`remain_not_below_knockdown`）を返すため。
- 推測: この読み方（とくに安全飛びを true だけで見ること）は、表を使う側の問題の作り方に合わせたもの。サイトの画面の安全飛びの扱い（true・f5・f6 を選べる）とは別。

### 打投の数え方

- 全部の当てる技をまとめた 1 回の問い合わせは使わない。KA 60 台から件数の上限（3000）で切れて数え落ちる。
- 当てる技ごとに `target_move=<技>&limit=3000` で問い合わせ、繋ぎの部分（`recipeKey` の最後の `|` より前）が打撃と投げで一致する組があれば `o`。
- **当てる技の候補**: `target_move` で技を明示すると、エンジンは自動列挙の除外（種別・`fastestUnreachable`・単独で出せない技・through 以外の派生技・ダメージ 0）をかけない。そこで候補は、エンジンの自動列挙と同じ関数（`ProjectCandidates`）で選ぶ。打撃は既定の種別、投げは `target_types=throw`。条件を書き写さないので、エンジンの規則が変わっても候補が古くならない。
- **突き合わせ**: KA ごとに、自動列挙（打撃は既定のクエリ、投げは `target_types=throw`。どちらも `limit=3000`）の結果に出る当てる技の集合と、技ごとの問い合わせで行のあった技の集合が同じことを確かめ、違えば生成を止める。自動列挙が件数の上限で切れていない KA でだけ確かめられる。

## 検査

| 検査 | どこで |
|---|---|
| コミットした表が今のコード・データのもの（engineKey・tacpendiumCommit・キャラ・calcFingerprint・safeJump） | `TestCommittedTable_Fresh` |
| 形（3 つの目的・長さ 101・文字は `o` `x` `?`）と不変条件「`oki_strike_throw` が `o` なら `oki_meaty` も `o`」 | `TestCommittedTable_Invariants`（検査そのものは `TestCheckTable_FindsViolations`）。生成の時も書く前に見る |
| 計算 → 表の配線・決定性（alex の KA 0〜30 を計算し、表の先頭と同じ・2 回で同じバイト列） | `TestScan_MatchesCommitted` |
| 全キャラの KA 0〜50 を計算し直し、表の先頭と同じ（表の手での書き換え・作り直し忘れを CI で見つける。全キャラ直列で約 8 秒） | `TestScan_AllCharsPrefixMatchCommitted` |
| 候補の条件を 1 つ外すと止まる（`fastestUnreachable` の除外を外す → 打撃の突き合わせで止まる。投げの候補に打撃を混ぜる → 投げの突き合わせで止まる） | `TestScan_StopsWhenTargetRuleBreaks`・`TestScan_StopsWhenThrowRuleBreaks` |
| 変わっていなければ計算 0 件・同じバイト列 | `TestRun_ReusesUnchanged` |

- 限界: CI で計算し直すのは KA 0〜50 だけ（全キャラ・全 KA は約 7 分。KA 60 で約 27 秒、70 で約 100 秒）。KA 51〜100 のマスが今の計算と同じことは、作り直したときの差分（PR の表の差分）で見る。
