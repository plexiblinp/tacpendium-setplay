package seedgen

import (
	"fmt"
	"strings"
)

// 本ファイルは M54-04(必殺技のラッシュ版・マイグレ 000017)の生成系を提供する。
//
//   - SpecialRushRows        … CSV から「元技が special の rush_variant」の行だけを取り出す
//   - M5404MigrationPreamble … 000017 の冒頭のコメント(「何を戻さないか」を含む)
//   - SeedColumnsSQL         … seedgen が SQL へ出さない列(is_projectile ・startup_basis ・fastest_unreachable)を
//     CSV の値で当てる UPDATE(ArjunSeedColumnsSQL を任意のキャラへ広げた形。rush 行は連キャン ・初段の発生を持たない)
//   - SpecialRushAliasSQL    … numeric / srk の別名(全行で解決し、足した rush 行の分だけを出す)
//
// ★行そのもの(CSV の 659 行)は scripts/m54-04-append-special-rush.py が一度だけ足した。値の規則＝発生 ・全体は
// 元技 +11F、有利は元技のまま(開発者の実測 2026-11-29)。本ファイルは CSV の行を SQL へ写すだけで、値を作らない。

// M5404Stem は M54-04 のマイグレの stem である。
const M5404Stem = "000017_data_seed_special_rush_variants"

// SpecialRushRows は rowsByChar のうち「元技の category が special の rush_variant」の行だけを返す。
// 戻り値の順はキャラごとの CSV の行の順のまま。行を持たないキャラは返さない。
func SpecialRushRows(charOrder []string, rowsByChar map[string][]MoveRow) ([]string, map[string][]MoveRow) {
	var order []string
	out := map[string][]MoveRow{}
	for _, code := range charOrder {
		cat := map[string]string{}
		for _, r := range rowsByChar[code] {
			cat[r.MoveCode] = r.Category
		}
		var rows []MoveRow
		for _, r := range rowsByChar[code] {
			if r.Category == "rush_variant" && r.isRush() && cat[r.OriginalMoveCode] == "special" {
				rows = append(rows, r)
			}
		}
		if len(rows) == 0 {
			continue
		}
		order = append(order, code)
		out[code] = rows
	}
	return order, out
}

// M5404SectionHeader は 000017 の塊の見出しを返す(生成器の header 引数に渡す)。
func M5404SectionHeader(title string) func(dir string) string {
	return func(string) string { return "-- ===== " + title + " =====\n" }
}

// M5404MigrationPreamble は 000017 の冒頭のコメントである(playbook §4.17＝「何を戻さないか」を書く)。
func M5404MigrationPreamble(dir string, n int) string {
	h := "-- " + M5404Stem + "." + dir + ".sql\n" +
		fmt.Sprintf("-- M54-04: 必殺技のラッシュ版(元技が special の rush_variant)%d 行を足す。\n", n) +
		"-- ★層 B(CC-BY-SA-4.0)。SF6 の事実であり GAME_TABLES へ書くため `_data_` を持つ。\n" +
		"-- ★スキーマ変更なし。★既存のマイグレ(000001〜000016)と既存の行は書き換えない(ラッシュ版の行だけを足す)。\n" +
		"-- ★値＝発生 ・全体は元技 +11F、持続 ・硬直 ・ダメージ ・ヒット ・ガードの有利は元技のまま(開発者の実測 2026-11-29)。\n" +
		"--   通常技 ・特殊技のラッシュ版の一律 +4F とは違う。is_projectile ・fastest_unreachable は元技から写す。\n" +
		"-- 本ファイルは internal/seedgen が character_data/*.csv から生成した成果物(手編集しない)。\n" +
		"--   CSV から出す分: moves(＋official_ja_move の別名 ・original_move_id)・is_derived ・\n" +
		"--   seedgen が SQL へ出さない列(is_projectile ・startup_basis ・fastest_unreachable)・numeric / srk の別名。\n" +
		"--   再生成: TACPENDIUM_UPDATE_GOLDEN=1 go test ./internal/seedgen/ -run TestM5404_MigrationIsGenerated\n" +
		"--   ★適用済み(internal/migrationpin/applied.sha256 に載った後)は再生成しない(character_data/seed-progress.md)。\n" +
		"-- FK 依存順 moves → preset_aliases。\n"
	if dir == "down" {
		h += "-- down は up の逆である(FK の逆順に、本マイグレが足した code の行だけを消す)。\n" +
			"-- ★忠実に戻せないもの:\n" +
			"--   (1) sqlite_sequence(moves ・preset_aliases の AUTOINCREMENT の採番の位置)は戻さない。\n" +
			"--   (2) 利用者が up の後にこれらの技で作った行(コンボのステップ ・セットプレイ等)は消さない。\n" +
			"--       マイグレは FK=OFF の接続で走るため down は止まらず、それらの move_id は宙吊りになる\n" +
			"--       (既存の生成器の down と同じ扱い)。カスタムプリセットの別名だけは、これらの技を指す行を消す。\n" +
			"-- ★利用者の行は消さない: 利用者がラッシュ版を作る API は元技が normal ・unique の技しか受けない\n" +
			"--   (internal/service/move の rushEligible)。⇒ rush_<必殺技> の code を利用者の手で作る道は無く、\n" +
			"--   down が code の一覧で消す行は本マイグレが足した行だけである。\n"
	} else {
		h += "-- ★利用者の行との衝突: moves は UNIQUE(character_id, code)。同じ code の行が既に在れば up は失敗し、\n" +
			"--   既存の行を上書きしない(利用者が rush_<必殺技> の code を作る道は無い＝down の注記を見ること)。\n"
	}
	return h + "\n"
}

// SeedColumnsSQL は seedgen が SQL へ出さない 3 列(is_projectile ・startup_basis ・fastest_unreachable)を
// CSV の値で当てる UPDATE を返す(up だけ。down は行ごと消すので要らない)。
//
// ★ArjunSeedColumnsSQL(000015)と同じ形。既定値(0 ・'unknown' ・0)と同じ値の行は出さない。
// ★chain_cancel_total ・first_hit_startup は出さない(rush 行は CSV で常に空。持っていたら生成を止める)。
func SeedColumnsSQL(charOrder []string, rowsByChar map[string][]MoveRow, header func(dir string) string) (string, error) {
	var b strings.Builder
	b.WriteString(header("up"))
	for _, code := range charOrder {
		rows := rowsByChar[code]
		where := fmt.Sprintf("WHERE character_id IN (SELECT c.id FROM characters c WHERE %s)", charFilter("c", code))
		group := func(set, cond string, pick func(MoveRow) bool) {
			var codes []string
			for _, r := range rows {
				if pick(r) {
					codes = append(codes, sqlStr(r.MoveCode))
				}
			}
			if len(codes) == 0 {
				return
			}
			fmt.Fprintf(&b, "UPDATE moves SET %s\n%s\n  AND %s AND code IN (%s);\n", set, where, cond, strings.Join(codes, ", "))
		}
		for _, r := range rows {
			if r.ChainCancelTotal != nil || r.FirstHitStartup != nil {
				return "", fmt.Errorf("%s/%s: rush 行が chain_cancel_total ・first_hit_startup を持つ(本生成器は出さない)", code, r.MoveCode)
			}
			if r.StartupBasis != "through" {
				return "", fmt.Errorf("%s/%s: rush 行の startup_basis = %q, want through", code, r.MoveCode, r.StartupBasis)
			}
		}
		fmt.Fprintf(&b, "-- ===== %s (%d moves) =====\n", code, len(rows))
		group("is_projectile = 1", "is_projectile = 0", func(r MoveRow) bool { return r.IsProjectile })
		group("startup_basis = 'through'", "startup_basis = 'unknown'", func(r MoveRow) bool { return true })
		group("fastest_unreachable = 1", "fastest_unreachable = 0", func(r MoveRow) bool { return r.FastestUnreachable })
	}
	b.WriteString("\n")
	return b.String(), nil
}

// SpecialRushAliasResult は 1 つのプリセットの別名の生成結果である。
type SpecialRushAliasResult struct {
	UpSQL      string
	DownSQL    string
	Emitted    []AliasRow    // 出した行(足した rush 行の分だけ)
	Unfilled   []UnfilledRow // 足した rush 行のうち表記を作れなかった行
	Collisions []AliasCollision
}

// SpecialRushAliasSQL は numeric / srk の別名のうち、足した rush 行の分だけを出す。
//
// ★解決は全行で回す(resolveCharacter)——rush の表記は元技の表記から合成され、衝突の判定には同じキャラの
// 全行の表記が要るため。出力だけを newRows の code へ絞る。★既存の行の表記が変わっていないこと、新しい表記が
// 既存の表記と被らないことは generate_m5404_test.go が確かめる(UNIQUE(preset_id, character_id, alias_text))。
// ★GenerateAliases を使わない理由: 移動系 9 code の別名を一緒に出し、その down が既存の移動系の別名まで消すため。
func SpecialRushAliasSQL(rule AliasPresetRule, charOrder []string, allRows, newRows map[string][]MoveRow,
	header func(dir string) string) (*SpecialRushAliasResult, error) {
	if err := validate(charOrder, allRows); err != nil {
		return nil, err
	}
	format := resolveOptions(nil).format
	res := &SpecialRushAliasResult{}
	var up, down strings.Builder
	up.WriteString(header("up"))
	down.WriteString(header("down"))
	var downBlocks []string
	for _, code := range charOrder {
		want := map[string]bool{}
		for _, r := range newRows[code] {
			want[r.MoveCode] = true
		}
		if len(want) == 0 {
			continue
		}
		resolved, unfilled, _, _, collisions := resolveCharacter(rule, code, allRows[code], format)
		var emit []AliasRow
		for _, r := range resolved {
			if want[r.MoveCode] {
				emit = append(emit, r)
			}
		}
		for _, u := range unfilled {
			if want[u.MoveCode] {
				res.Unfilled = append(res.Unfilled, u)
			}
		}
		for _, c := range collisions {
			involved := want[c.Kept]
			for _, d := range c.Dropped {
				involved = involved || want[d]
			}
			if involved {
				res.Collisions = append(res.Collisions, c)
			}
		}
		res.Emitted = append(res.Emitted, emit...)
		if len(emit) == 0 {
			continue
		}
		writeCharAliasInsert(&up, rule, code, emit, format)
		downBlocks = append(downBlocks, buildCharAliasDown(rule, code, emit))
	}
	for i := len(downBlocks) - 1; i >= 0; i-- {
		down.WriteString(downBlocks[i])
	}
	res.UpSQL = up.String()
	res.DownSQL = down.String()
	return res, nil
}
