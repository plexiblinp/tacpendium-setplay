package seedgen

import (
	"fmt"
	"strings"
)

// 本ファイルは M43-17(SF6 の 2026-12-17 のバランス調整・マイグレ 000019)の生成系を提供する。
//
//   - M4317Changes        … 既存の行の値の変更(旧 → 新)。★生成器 ・テストが読む表はこれ 1 本である(CSV はこの表の「新」を持つ)。
//                           値の出どころは下の「値の正本」
//   - M4317NewRowCodes    … 足した行(各キャラの CSV の末尾)
//   - M4317ValueSQL       … 値の UPDATE(旧の値のままの行だけを直す)と、忠実な down
//   - M4317MigrationPreamble … 000019 の冒頭のコメント(「何を戻さないか」を含む)
//   - M4317StripGamesBump / M4317VersionMigration … games.current_data_version の引き上げを 000020 へ分ける
//
// ★2 本に分けた理由(M43-17・2026-12-19)——games は層 A の表(アプリの設計物)である。
//   `_data_` を持つ 000019(層 B)へ games の UPDATE を入れると scripts/check-migration-license.sh の
//   規則 (4a) が赤になる(層 A の表への書き込みが CC-BY-SA へ解決する「静かな漏れ」)。
//   ⇒ 000019 は moves だけ(値 ・足した行 ・印)、000020(`_data_` 無し＝層 A)は games の 1 行だけ。
//   指示書 §9.4-1 が「同じマイグレか 000020 か」を製造に委ねていた。
//
// ★値の正本は 2 つある(どちらも M43-17 の Plan で開発者が承認した全行の表に写した。2026-12-19)。
//   - アルジュンの円筒 4 行の持続(42 ／ 79)と OD の発生(15 ／ 26)＝指示書 M43-17 §1.2 #3(D-1438)。
//     ★RESEARCH の HTML と §9.9 の 32 ／ 34 は暫定値であり、採らない。
//   - それ以外の全行＝docs/progress/M43-RESEARCH-01-report.md(§3.2 の A の表に §9 の回答を当てた形)。
// ★本ファイルは値を作らない。CSV(character_data/*.csv)と同じ値を SQL へ写すだけである。
//   CSV と本表の一致は TestM4317_CSVHoldsNewValuesAndMarks が、DB と CSV の一致は
//   internal/infra/migration の TestRun_HEAD_SeedValuesMatchCSV が見る。

// M4317Stem は M43-17 のマイグレの stem である。
const M4317Stem = "000019_data_sf6_1217_balance"

// M4317GameVersion は 2026-12-17 の調整のゲームバージョン(FR702 の印 ・games.current_data_version)。
const M4317GameVersion = "2026.12.17.01"

// M4317VersionStem は games.current_data_version を引き上げるマイグレの stem である(層 A。`_data_` を持たない)。
const M4317VersionStem = "000020_games_version_20261217"

// M4317PrevDataVersion は 000020 より前の games.current_data_version(000002 が入れた値)。down が戻す先。
const M4317PrevDataVersion = "2026.08.03.01"

// M4317Change は既存の 1 行 ・1 列の値の変更である。
type M4317Change struct {
	Char, Move, Col string
	Old, New        int
}

// m4317Row は 1 行ぶんの変更(列 → 旧 ・新)を短く書くための形。
type m4317Row struct {
	char, move string
	cols       [][3]any // {列, 旧, 新}
}

func m4317Rows() []m4317Row {
	c := func(col string, o, n int) [3]any { return [3]any{col, o, n} }
	return []m4317Row{
		{"ryu", "standing_heavy_punch", [][3]any{c("on_block", -2, -3)}},
		{"ryu", "rush_standing_heavy_punch", [][3]any{c("on_block", 2, 1)}},
		{"ryu", "standing_heavy_kick", [][3]any{c("on_block", 1, 3)}},
		{"ryu", "rush_standing_heavy_kick", [][3]any{c("on_block", 5, 7)}},
		{"ryu", "high_double_strike", [][3]any{c("on_block", -8, 3)}},
		{"ken", "standing_heavy_kick", [][3]any{c("on_block", -5, -4)}},
		{"ken", "rush_standing_heavy_kick", [][3]any{c("on_block", -1, 0)}},
		{"ken", "forward_step_kick", [][3]any{c("on_hit", 3, 2)}},
		{"ken", "crouching_light_kick", [][3]any{c("chain_cancel_total", 13, 12)}},
		{"ingrid", "crouching_medium_kick", [][3]any{c("on_hit", 1, 2)}},
		{"ingrid", "rush_crouching_medium_kick", [][3]any{c("on_hit", 5, 6)}},
		{"ingrid", "sun_flare_lv1", [][3]any{c("active", 6, 8), c("recovery", 21, 19)}},
		{"ingrid", "rush_sun_flare_lv1", [][3]any{c("active", 6, 8), c("recovery", 21, 19)}},
		{"c_viper", "crouching_medium_kick", [][3]any{c("recovery", 17, 19), c("total", 27, 29)}},
		{"c_viper", "rush_crouching_medium_kick", [][3]any{c("recovery", 17, 19), c("total", 38, 40)}},
		{"terry", "sa2_twin_geyser", [][3]any{c("recovery", 43, 42), c("total", 70, 69)}},
		{"lily", "crouching_medium_punch", [][3]any{c("startup", 8, 7), c("total", 28, 27), c("on_block", -3, -2)}},
		{"lily", "rush_crouching_medium_punch", [][3]any{c("startup", 19, 18), c("total", 39, 38), c("on_block", 1, 2)}},
		{"lily", "horn_breaker", [][3]any{c("recovery", 18, 20), c("total", 35, 37)}},
		{"lily", "rush_horn_breaker", [][3]any{c("recovery", 18, 20), c("total", 46, 48)}},
		{"kimberly", "standing_heavy_kick", [][3]any{c("on_block", 2, 3)}},
		{"kimberly", "rush_standing_heavy_kick", [][3]any{c("on_block", 6, 7)}},
		{"kimberly", "hisen_kick", [][3]any{c("on_block", -3, -2)}},
		{"kimberly", "rush_hisen_kick", [][3]any{c("on_block", 1, 2)}},
		{"mai", "crouching_medium_punch", [][3]any{c("on_hit", 5, 4)}},
		{"mai", "rush_crouching_medium_punch", [][3]any{c("on_hit", 9, 8)}},
		{"zangief", "german_suplex", [][3]any{c("startup", 5, 8), c("total", 30, 33)}},
		{"zangief", "brain_buster", [][3]any{c("startup", 5, 8), c("total", 30, 33)}},
		{"zangief", "siberian_express", [][3]any{c("recovery", 41, 55), c("total", 70, 84)}},
		{"zangief", "siberian_express_od", [][3]any{c("recovery", 44, 55), c("total", 68, 79)}},
		{"zangief", "rush_siberian_express", [][3]any{c("recovery", 41, 55), c("total", 81, 95)}},
		{"zangief", "rush_siberian_express_od", [][3]any{c("recovery", 44, 55), c("total", 79, 90)}},
		{"manon", "degage_heavy", [][3]any{c("on_block", -9, -10)}},
		{"manon", "rush_degage_heavy", [][3]any{c("on_block", -9, -10)}},
		{"m_bison", "crouching_heavy_punch", [][3]any{c("on_block", -9, -4)}},
		{"m_bison", "rush_crouching_heavy_punch", [][3]any{c("on_block", -5, 0)}},
		{"jamie", "intoxicated_assault_1hit", [][3]any{c("on_block", -11, -10)}},
		{"alex", "standing_heavy_kick_holding", [][3]any{c("on_block", 2, 3)}},
		{"alex", "rush_standing_heavy_kick_holding", [][3]any{c("on_block", 6, 7)}},
		{"blanka", "aerial_rolling_attack_od", [][3]any{c("recovery", 15, 19), c("total", 40, 44), c("on_block", 1, -3)}},
		{"blanka", "lightning_beast_od_aerial_rolling_attack", [][3]any{c("recovery", 15, 19), c("total", 40, 44), c("on_block", 1, -3)}},
		{"chun_li", "hakkei", [][3]any{c("on_block", -1, 1)}},
		{"chun_li", "rush_hakkei", [][3]any{c("on_block", 3, 5)}},
		{"chun_li", "serenity_stream_cancel", [][3]any{c("active", 37, 32), c("total", 37, 32)}},
		{"chun_li", "sa1_aerial_kikosho", [][3]any{c("on_block", -20, -18)}},
		{"dee_jay", "waning_moon", [][3]any{c("on_block", 1, 2)}},
		{"e_honda", "crouching_medium_punch", [][3]any{c("on_hit", 3, 5)}},
		{"e_honda", "rush_crouching_medium_punch", [][3]any{c("on_hit", 7, 9)}},
		{"e_honda", "crouching_heavy_punch", [][3]any{c("startup", 11, 10), c("active", 4, 5), c("recovery", 19, 18), c("total", 33, 32)}},
		{"e_honda", "rush_crouching_heavy_punch", [][3]any{c("startup", 22, 21), c("active", 4, 5), c("recovery", 19, 18), c("total", 44, 43)}},
		{"ed", "crouching_light_punch", [][3]any{c("on_hit", 3, 4)}},
		{"ed", "rush_crouching_light_punch", [][3]any{c("on_hit", 7, 8)}},
		{"elena", "trunk_slap_2hits", [][3]any{c("on_block", -11, -17)}},
		{"yasmine", "standing_heavy_punch", [][3]any{c("damage", 800, 900)}},
		{"yasmine", "rush_standing_heavy_punch", [][3]any{c("damage", 800, 900)}},
		{"yasmine", "bayani_od_alon", [][3]any{c("on_block", -1, 1)}},
		{"yasmine", "talim_ng_hangin_od", [][3]any{c("startup", 20, 17), c("total", 49, 46)}},
		{"yasmine", "rush_talim_ng_hangin_od", [][3]any{c("startup", 31, 28), c("total", 60, 57)}},
		{"yasmine", "linya_ng_liwanag", [][3]any{c("startup", 22, 20), c("total", 54, 52)}},
		{"yasmine", "rush_linya_ng_liwanag", [][3]any{c("startup", 33, 31), c("total", 65, 63)}},
		// ★円筒の 4 行は持続に「画面に残るフレーム」を入れる(D-1438 #3)。全体は本体が動けるまで(48 ／ 59)のまま
		//   ⇒ 式の検算に合わない。理由つきの例外は totalFormulaExceptions(generate.go)。
		{"arjun", "breathing_ring", [][3]any{c("active", 32, 42)}},
		{"arjun", "rush_breathing_ring", [][3]any{c("active", 32, 42)}},
		{"arjun", "breathing_ring_od", [][3]any{c("startup", 17, 15), c("active", 32, 79)}},
		{"arjun", "rush_breathing_ring_od", [][3]any{c("startup", 28, 26), c("active", 32, 79)}},
	}
}

// M4317Changes は既存の行の値の変更を 1 列ずつ返す(m4317Rows の順。キャラ内は CSV の行の順ではない)。
func M4317Changes() []M4317Change {
	var out []M4317Change
	for _, r := range m4317Rows() {
		for _, c := range r.cols {
			out = append(out, M4317Change{Char: r.char, Move: r.move, Col: c[0].(string), Old: c[1].(int), New: c[2].(int)})
		}
	}
	return out
}

// M4317NewRowCodes は M43-17 が CSV の末尾に足した行(キャラ → move_code。CSV の行の順)。
//
// ★command は空 ・is_derived=true(豪鬼の【最大ホールド】豪波動拳と同じ形＝M43-17 §9.4-2 の回答)。
//
//	⇒ コマンドの索引 ・numeric / srk の表記を持たず、既存の行の表記と被らない。
var M4317NewRowCodes = map[string][]string{
	"ed": {
		"psycho_flicker_max_holding_light", "psycho_flicker_max_holding_medium", "psycho_flicker_max_holding_heavy",
		"rush_psycho_flicker_max_holding_light", "rush_psycho_flicker_max_holding_medium", "rush_psycho_flicker_max_holding_heavy",
	},
	"yasmine": {"linya_ng_liwanag_holding", "rush_linya_ng_liwanag_holding"},
}

// M4317NewRows は rowsByChar から M43-17 が足した行だけを返す(M4317NewRowCodes に無い行は返さない)。
func M4317NewRows(charOrder []string, rowsByChar map[string][]MoveRow) ([]string, map[string][]MoveRow) {
	var order []string
	out := map[string][]MoveRow{}
	for _, code := range charOrder {
		want := map[string]bool{}
		for _, m := range M4317NewRowCodes[code] {
			want[m] = true
		}
		var rows []MoveRow
		for _, r := range rowsByChar[code] {
			if want[r.MoveCode] {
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

// m4317Columns は M4317Change が直してよい moves の列(CSV の列名と同名)。ほかの列名は誤りとして止める。
var m4317Columns = map[string]bool{
	"startup": true, "active": true, "recovery": true, "total": true,
	"on_hit": true, "on_block": true, "damage": true, "chain_cancel_total": true,
}

// M4317ValueSQL は値の UPDATE(up)と元へ戻す UPDATE(down)を返す。
//
// ★1 列につき 1 文。`AND <列> = <旧>` を条件に置き、seed の値のままの行だけを直す(000011 の豪鬼のジャンプと同じ)。
//
//	利用者が技の画面で別の値へ編集した行は上書きしない(その行は CSV と食い違ったまま残る＝利用者の値が勝つ)。
//
// ★down は `AND <列> = <新>` の行だけを旧へ戻す(本マイグレの後に利用者が編集した行は戻さない)。
func M4317ValueSQL(header func(dir string) string) (string, string, error) {
	changes := M4317Changes()
	var up, down strings.Builder
	up.WriteString(header("up"))
	down.WriteString(header("down"))
	stmt := func(c M4317Change, set, where int) string {
		return fmt.Sprintf("UPDATE moves SET %s = %d\nWHERE character_id IN (SELECT c.id FROM characters c WHERE %s)\n  AND code = %s AND %s = %d;\n",
			c.Col, set, charFilter("c", c.Char), sqlStr(c.Move), c.Col, where)
	}
	for _, c := range changes {
		if !m4317Columns[c.Col] {
			return "", "", fmt.Errorf("%s/%s: unknown column %q", c.Char, c.Move, c.Col)
		}
		up.WriteString(stmt(c, c.New, c.Old))
	}
	for i := len(changes) - 1; i >= 0; i-- {
		down.WriteString(stmt(changes[i], changes[i].Old, changes[i].New))
	}
	up.WriteString("\n")
	down.WriteString("\n")
	return up.String(), down.String(), nil
}

// M4317DataVersionDownSQL は games.current_data_version を 000020 の前の値へ戻す(000020 の down)。
//
// ★GenerateGameVersion の down は版を戻さない(戻す先を記録していないため)。000020 では戻す先が分かっている
// (000002 の値＝M4317PrevDataVersion)ので戻す。本マイグレが上げた値のままのときだけ戻す。
func M4317DataVersionDownSQL(header func(dir string) string) string {
	return header("down") + fmt.Sprintf(
		"UPDATE games SET current_data_version = %s\nWHERE code = 'sf6' AND current_data_version = %s;\n\n",
		sqlStr(M4317PrevDataVersion), sqlStr(M4317GameVersion))
}

// m4317GamesBumpSQL は GenerateGameVersion が up の末尾に出す games の引き上げと同じ文である。
func m4317GamesBumpSQL() string {
	return fmt.Sprintf(
		"-- 現在のデータバージョンを引き上げる(★マーカーより古いままにしない)\n"+
			"UPDATE games SET current_data_version = %s\nWHERE code = 'sf6' AND current_data_version < %s;\n\n",
		sqlStr(M4317GameVersion), sqlStr(M4317GameVersion))
}

// M4317StripGamesBump は GenerateGameVersion の up から games の引き上げを外す(000019 は moves だけを書く)。
//
// ★外すのはちょうど 1 か所。無い ・2 か所以上なら止める(生成器の出力の形が変わったら黙って残さない)。
func M4317StripGamesBump(up string) (string, error) {
	bump := m4317GamesBumpSQL()
	if n := strings.Count(up, bump); n != 1 {
		return "", fmt.Errorf("games の引き上げが %d か所(want 1)。GenerateGameVersion の出力の形が変わった", n)
	}
	out := strings.Replace(up, bump, "", 1)
	if strings.Contains(out, "UPDATE games") {
		return "", fmt.Errorf("games の引き上げを外した後にも UPDATE games が残る")
	}
	return out, nil
}

// M4317VersionMigration は 000020(games.current_data_version の引き上げ ・層 A)の本文を返す。
func M4317VersionMigration(dir string) string {
	h := "-- " + M4317VersionStem + "." + dir + ".sql\n" +
		"-- M43-17: SF6 の 2026-12-17 のバランス調整の版を games.current_data_version へ入れる(FR702)。\n" +
		"-- ★層 A(AGPL-3.0-or-later)。games はアプリの設計物であり、`_data_` を持たない。\n" +
		"--   調整の中身(moves の値 ・足した行 ・印)は 000019_data_sf6_1217_balance(層 B)にある。\n" +
		"--   2 本に分けたのは scripts/check-migration-license.sh の規則 (4a) のため(層 B のファイルは層 A の表へ書かない)。\n" +
		"-- ★スキーマ変更なし。\n" +
		"-- 本ファイルは internal/seedgen が生成した成果物(手編集しない)。\n" +
		"--   再生成: TACPENDIUM_UPDATE_GOLDEN=1 go test ./internal/seedgen/ -run TestM4317_VersionMigrationIsGenerated\n" +
		"--   ★適用済み(internal/migrationpin/applied.sha256 に載った後)は再生成しない(character_data/seed-progress.md)。\n"
	if dir == "down" {
		return h + "-- down は 000002 の値へ戻す。★本マイグレが上げた値のままのときだけ戻す(それより後に上がっていれば触らない)。\n\n" +
			M4317DataVersionDownSQL(M4317SectionHeader("games.current_data_version: 000020 の前の値へ"))
	}
	return h + "-- ★引き上げだけをする(引き下げはしない)。既に同じか新しい版なら何もしない。\n\n" +
		M4317SectionHeader("games.current_data_version")("up") + m4317GamesBumpSQL()
}

// M4317SectionHeader は 000019 の塊の見出しを返す(生成器の header 引数に渡す)。
func M4317SectionHeader(title string) func(dir string) string {
	return func(string) string { return "-- ===== " + title + " =====\n" }
}

// M4317MigrationPreamble は 000019 の冒頭のコメントである(playbook §4.17＝「何を戻さないか」を書く)。
func M4317MigrationPreamble(dir string, nChanges, nRows, nNew int) string {
	h := "-- " + M4317Stem + "." + dir + ".sql\n" +
		"-- M43-17: SF6 の 2026-12-17 のバランス調整を反映する(D-1434 ・D-1438)。\n" +
		fmt.Sprintf("--   既存の行 %d 行の値 %d 個を直し、新しい行 %d 行を足し、値が変わった行に FR702 の印 %s を付ける。\n", nRows, nChanges, nNew, M4317GameVersion) +
		"--   ★games.current_data_version の引き上げは 000020_games_version_20261217(層 A)が行う。\n" +
		"-- ★層 B(CC-BY-SA-4.0)。SF6 の事実であり GAME_TABLES へ書くため `_data_` を持つ。\n" +
		"-- ★スキーマ変更なし。★既存のマイグレ(000001〜000018)は書き換えない。\n" +
		"-- ★値の正本: アルジュンの円筒 4 行の持続 42 ／ 79 ・OD の発生 15 ／ 26 は指示書 M43-17 §1.2 #3(D-1438)。\n" +
		"--   それ以外は docs/progress/M43-RESEARCH-01-report.md。どちらも M43-17 の Plan で開発者が承認した全行の表に写した。\n" +
		"--   (RESEARCH の円筒の 32 ／ 34 は暫定値であり、採らない)\n" +
		"-- ★アルジュンの息吹の円筒 4 行は持続に画面に残るフレームを入れる(全体は本体が動けるまで)。\n" +
		"--   ⇒ 発生 ＋ 持続 − 1 ＋ 硬直 ＝ 全体 に合わない。理由つきの例外(internal/seedgen の totalFormulaExceptions)。\n" +
		"-- 本ファイルは internal/seedgen が character_data/*.csv と generate_m4317.go から生成した成果物(手編集しない)。\n" +
		"--   再生成: TACPENDIUM_UPDATE_GOLDEN=1 go test ./internal/seedgen/ -run TestM4317_MigrationIsGenerated\n" +
		"--   ★適用済み(internal/migrationpin/applied.sha256 に載った後)は再生成しない(character_data/seed-progress.md)。\n"
	if dir == "down" {
		h += "-- down は up の逆である(印 → 足した行 → 値の順に戻す。版は 000020 の down が戻す)。\n" +
			"-- ★忠実に戻せないもの:\n" +
			"--   (1) sqlite_sequence(moves ・preset_aliases の AUTOINCREMENT の採番の位置)は戻さない。\n" +
			"--   (2) 利用者が up の後に足した行の技で作った行(コンボのステップ ・セットプレイ等)は消さない。\n" +
			"--       マイグレは FK=OFF の接続で走るため down は止まらず、それらの move_id は宙吊りになる\n" +
			"--       (000017 の down と同じ扱い)。\n" +
			"--   (3) 値は列ごとに「本マイグレが入れた値と同じ」行だけを戻す。up の後に利用者が別の値へ編集した列は戻さない。\n" +
			"--       ★ただし利用者が up の後にたまたま新しい値と同じ値を入れた列は、区別できずに旧へ戻る。\n" +
			"--   (4) 印(last_changed_game_version)は NULL へ戻す(000019 より前は全行 NULL＝CSV の列はすべて空だった)。\n"
	} else {
		h += "-- ★利用者の行は上書きしない: 値の UPDATE は列ごとに seed の値のままの列だけを直す(利用者が編集した値は残る)。\n" +
			"--   ★列ごとに判定するため、利用者が 1 列だけ編集した行では残りの列だけが新しくなり、\n" +
			"--     発生 ＋ 持続 − 1 ＋ 硬直 ＝ 全体 に合わない行が残りうる(例＝リリー しゃがみ中P の startup だけを編集してあると total だけが 27 になる)。\n" +
			"-- ★利用者の行との衝突: moves は UNIQUE(character_id, code)。足す行と同じ code の行が既に在れば up は失敗する。\n"
	}
	return h + "\n"
}

// M4317SeedColumnsSQL は足した行の、seedgen が SQL へ出さない 3 列(is_projectile ・startup_basis ・
// fastest_unreachable)を CSV の値で当てる UPDATE を返す(up だけ。down は行ごと消すので要らない)。
//
// ★SeedColumnsSQL(000017)は rush 行だけ(startup_basis は through だけ)を受ける。足した行には
// 元技(standalone)も在るため、startup_basis を値ごとに分けて出す。形は SeedColumnsSQL と同じ。
// ★chain_cancel_total ・first_hit_startup は出さない(足した行は CSV で空。持っていたら生成を止める)。
func M4317SeedColumnsSQL(charOrder []string, rowsByChar map[string][]MoveRow, header func(dir string) string) (string, error) {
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
				return "", fmt.Errorf("%s/%s: 足した行が chain_cancel_total ・first_hit_startup を持つ(本生成器は出さない)", code, r.MoveCode)
			}
			if r.StartupBasis != "standalone" && r.StartupBasis != "through" {
				return "", fmt.Errorf("%s/%s: startup_basis = %q, want standalone か through", code, r.MoveCode, r.StartupBasis)
			}
		}
		fmt.Fprintf(&b, "-- ===== %s (%d moves) =====\n", code, len(rows))
		group("is_projectile = 1", "is_projectile = 0", func(r MoveRow) bool { return r.IsProjectile })
		group("startup_basis = 'standalone'", "startup_basis = 'unknown'", func(r MoveRow) bool { return r.StartupBasis == "standalone" })
		group("startup_basis = 'through'", "startup_basis = 'unknown'", func(r MoveRow) bool { return r.StartupBasis == "through" })
		group("fastest_unreachable = 1", "fastest_unreachable = 0", func(r MoveRow) bool { return r.FastestUnreachable })
	}
	b.WriteString("\n")
	return b.String(), nil
}
