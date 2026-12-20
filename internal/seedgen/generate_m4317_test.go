package seedgen

import (
	"strings"
	"testing"
)

// M43-17(SF6 の 2026-12-17 のバランス調整・マイグレ 000019)の生成器テスト。
//
//   - 生成物: 000019 の up / down が、今の CSV ＋ 既存の生成器 ＋ generate_m4317.go から作り直したものと byte 一致する
//     (★未固定のあいだ。固定済みになれば在ることだけを確かめる＝assertGeneratedMigration)
//   - CSV: M4317Changes の「新」を持ち、値の変わった行 ・足した行にだけ印が付いている
//   - 足した行: 値 ・型が M43-17 の Plan で承認した形
//   - 円筒の例外: 一覧の 4 行だけが検算を外れ、一覧から外すと生成が止まる

// m4317Want は M43-17 の Plan の件数(既存の行 64 ・値 98 ・足した行 8)。
const (
	m4317WantRows    = 64
	m4317WantChanges = 98
	m4317WantNew     = 8
)

// renderM4317Migration は 000019 の up / down の全文を作る。
//
// up  ＝ 値 → 足した行(moves ＋ official_ja_move の別名 ・original_move_id)→ is_derived → 手書きの列 → 印
// down＝ 印 → 足した行 → 値
// ★版(games.current_data_version)は 000019 に無い。000020 が持つ(M4317VersionMigration)。
func renderM4317Migration(t *testing.T) (string, string) {
	t.Helper()
	order, all := readAllCharacterRowsCurrent(t)
	newOrder, newRows := M4317NewRows(order, all)
	nNew := 0
	for _, c := range newOrder {
		nNew += len(newRows[c])
	}
	valUp, valDown, err := M4317ValueSQL(M4317SectionHeader("moves: 値の変更(旧の値のままの行だけ)"))
	if err != nil {
		t.Fatalf("M4317ValueSQL: %v", err)
	}
	moves, err := GenerateWithHeader(newOrder, newRows, M4317SectionHeader("moves: 足した行(CSV。official_ja_move の別名 ・original_move_id を含む)"))
	if err != nil {
		t.Fatalf("GenerateWithHeader: %v", err)
	}
	derived, err := GenerateDerivedBackfill(newOrder, newRows, M4317SectionHeader("moves.is_derived: 足した行(CSV)"))
	if err != nil {
		t.Fatalf("GenerateDerivedBackfill: %v", err)
	}
	cols, err := M4317SeedColumnsSQL(newOrder, newRows, M4317SectionHeader("moves: seedgen が SQL へ出さない列(足した行。値は CSV)"))
	if err != nil {
		t.Fatalf("SeedColumnsSQL: %v", err)
	}
	marks, err := GenerateGameVersion(order, all, M4317SectionHeader("moves.last_changed_game_version: FR702 の印(CSV)"))
	if err != nil {
		t.Fatalf("GenerateGameVersion: %v", err)
	}
	marksUp, err := M4317StripGamesBump(marks.UpSQL)
	if err != nil {
		t.Fatalf("M4317StripGamesBump: %v", err)
	}
	nRows := len(m4317Rows())
	nChanges := len(M4317Changes())
	up := M4317MigrationPreamble("up", nChanges, nRows, nNew) +
		valUp +
		moves.UpSQL +
		derived.UpSQL +
		cols +
		marksUp
	down := M4317MigrationPreamble("down", nChanges, nRows, nNew) +
		marks.DownSQL +
		moves.DownSQL +
		valDown
	return up, down
}

// TestM4317_MigrationIsGenerated は 000019 を固定の一覧の基準で扱う(M43-07 の型)。
func TestM4317_MigrationIsGenerated(t *testing.T) {
	assertGeneratedMigration(t, M4317Stem, func() (string, string) { return renderM4317Migration(t) })
}

// TestM4317_VersionMigrationIsGenerated は 000020(games の版の引き上げ ・層 A)を固定の一覧の基準で扱う。
func TestM4317_VersionMigrationIsGenerated(t *testing.T) {
	assertGeneratedMigration(t, M4317VersionStem, func() (string, string) {
		return M4317VersionMigration("up"), M4317VersionMigration("down")
	})
}

// TestM4317_MigrationWritesNoGamesTable は 000019(層 B)が games へ書かないこと ・000020 が games だけへ書くことを見る。
// ★scripts/check-migration-license.sh の規則 (4a) と同じ境界を、生成の段で先に止める。
func TestM4317_MigrationWritesNoGamesTable(t *testing.T) {
	up, down := renderM4317Migration(t)
	for name, body := range map[string]string{"000019 up": up, "000019 down": down} {
		if strings.Contains(body, "UPDATE games") || strings.Contains(body, "INSERT INTO games") {
			t.Errorf("%s が games へ書いている(層 A の表。000020 へ置くこと)", name)
		}
	}
	for _, dir := range []string{"up", "down"} {
		body := M4317VersionMigration(dir)
		if strings.Count(body, "UPDATE games SET current_data_version") != 1 || strings.Contains(body, "UPDATE moves") {
			t.Errorf("000020 %s は games の UPDATE ちょうど 1 文だけを持つこと:\n%s", dir, body)
		}
	}
}

// TestM4317_Counts は変更の表の件数を固定する(Plan の件数と同じ)。
func TestM4317_Counts(t *testing.T) {
	if got := len(m4317Rows()); got != m4317WantRows {
		t.Errorf("既存の行 = %d, want %d", got, m4317WantRows)
	}
	if got := len(M4317Changes()); got != m4317WantChanges {
		t.Errorf("値 = %d, want %d", got, m4317WantChanges)
	}
	n := 0
	for _, codes := range M4317NewRowCodes {
		n += len(codes)
	}
	if n != m4317WantNew {
		t.Errorf("足した行 = %d, want %d", n, m4317WantNew)
	}
	seen := map[string]bool{}
	for _, r := range m4317Rows() {
		k := r.char + "/" + r.move
		if seen[k] {
			t.Errorf("%s が表に 2 度ある", k)
		}
		seen[k] = true
	}
}

// TestM4317_CSVHoldsNewValuesAndMarks は CSV が表の「新」を持ち、印が「値の変わった行 ・足した行」にだけ付いていることを見る。
//
// ★C の技(データに無い性質だけが変わった技)には印を付けない(M43-17 §1.2 #2)。⇒ 印の付いた行の集合が
// 表 ＋ 足した行とちょうど一致することを主張する(多くても少なくても赤)。
func TestM4317_CSVHoldsNewValuesAndMarks(t *testing.T) {
	order, all := readAllCharacterRowsCurrent(t)
	want := map[string]bool{}
	for _, r := range m4317Rows() {
		want[r.char+"/"+r.move] = true
	}
	for c, codes := range M4317NewRowCodes {
		for _, m := range codes {
			want[c+"/"+m] = true
		}
	}
	byKey := map[string]MoveRow{}
	for _, c := range order {
		for _, r := range all[c] {
			k := c + "/" + r.MoveCode
			byKey[k] = r
			v := strings.TrimSpace(r.LastChangedGameVersion)
			switch {
			case want[k] && v != M4317GameVersion:
				t.Errorf("%s: 印 = %q, want %s", k, v, M4317GameVersion)
			case !want[k] && v != "":
				t.Errorf("%s: 値の変わっていない行に印 %q がある", k, v)
			}
		}
	}
	for _, ch := range M4317Changes() {
		r, ok := byKey[ch.Char+"/"+ch.Move]
		if !ok {
			t.Errorf("%s/%s が CSV に無い", ch.Char, ch.Move)
			continue
		}
		if p := m4317Col(&r, ch.Col); p == nil || *p == nil || **p != ch.New {
			t.Errorf("%s/%s %s: CSV が表の新 %d を持たない", ch.Char, ch.Move, ch.Col, ch.New)
		}
	}
}

// TestM4317_NewRows は足した 8 行の値 ・型を固定する(M43-17 の Plan で承認した値＝報告 §9.6 ・§9.10 ・§9.12)。
func TestM4317_NewRows(t *testing.T) {
	order, all := readAllCharacterRowsCurrent(t)
	_, rows := M4317NewRows(order, all)
	type want struct {
		cat, name, orig    string
		s, a, r, tot, dmg  int
		onHit, onBlock     string // 空＝NULL
		basis              string
		fastestUnreachable bool
	}
	wants := map[string]want{
		"yasmine/linya_ng_liwanag_holding":      {"special", "【ホールド】リニャ・ン・リワナグ", "", 22, 13, 20, 54, 1100, "NULL", "-3", "standalone", false},
		"yasmine/rush_linya_ng_liwanag_holding": {"rush_variant", "【ホールド】リニャ・ン・リワナグ(ラッシュ)", "linya_ng_liwanag_holding", 33, 13, 20, 65, 1100, "NULL", "-3", "through", false},
		"ed/psycho_flicker_max_holding_light":   {"special", "【最大ホールド】弱サイコフリッカー", "", 89, 5, 24, 117, 1200, "NULL", "4", "standalone", false},
		"ed/psycho_flicker_max_holding_medium":  {"special", "【最大ホールド】中サイコフリッカー", "", 89, 5, 24, 117, 1200, "NULL", "4", "standalone", false},
		"ed/psycho_flicker_max_holding_heavy":   {"special", "【最大ホールド】強サイコフリッカー", "", 89, 10, 19, 117, 1200, "NULL", "NULL", "standalone", true},
		"ed/rush_psycho_flicker_max_holding_light": {"rush_variant", "【最大ホールド】弱サイコフリッカー(ラッシュ)", "psycho_flicker_max_holding_light",
			100, 5, 24, 128, 1200, "NULL", "4", "through", false},
		"ed/rush_psycho_flicker_max_holding_medium": {"rush_variant", "【最大ホールド】中サイコフリッカー(ラッシュ)", "psycho_flicker_max_holding_medium",
			100, 5, 24, 128, 1200, "NULL", "4", "through", false},
		"ed/rush_psycho_flicker_max_holding_heavy": {"rush_variant", "【最大ホールド】強サイコフリッカー(ラッシュ)", "psycho_flicker_max_holding_heavy",
			100, 10, 19, 128, 1200, "NULL", "NULL", "through", true},
	}
	got := 0
	for c, rs := range rows {
		for _, r := range rs {
			got++
			k := c + "/" + r.MoveCode
			w, ok := wants[k]
			if !ok {
				t.Errorf("%s: 期待表に無い", k)
				continue
			}
			if r.Category != w.cat || r.NameJA != w.name || r.OriginalMoveCode != w.orig {
				t.Errorf("%s: category/name/original = %s/%s/%s", k, r.Category, r.NameJA, r.OriginalMoveCode)
			}
			for _, f := range []struct {
				col string
				got *int
				w   int
			}{{"startup", r.Startup, w.s}, {"active", r.Active, w.a}, {"recovery", r.Recovery, w.r}, {"total", r.Total, w.tot}, {"damage", r.Damage, w.dmg}} {
				if f.got == nil || *f.got != f.w {
					t.Errorf("%s %s = %s, want %d", k, f.col, intStr(f.got), f.w)
				}
			}
			if intStr(r.OnHit) != w.onHit || intStr(r.OnBlock) != w.onBlock {
				t.Errorf("%s on_hit/on_block = %s/%s, want %s/%s", k, intStr(r.OnHit), intStr(r.OnBlock), w.onHit, w.onBlock)
			}
			// ★command は空 ・is_derived=true(豪鬼の【最大ホールド】豪波動拳と同じ形＝§9.4-2 の回答)。
			if r.Command != "" || !r.IsDerived || r.IsAerial || r.IsProjectile || r.StartupBasis != w.basis || r.FastestUnreachable != w.fastestUnreachable {
				t.Errorf("%s: command/is_derived/is_aerial/is_projectile/startup_basis/fastest_unreachable が承認した形と違う", k)
			}
			if r.ChainCancelTotal != nil || r.FirstHitStartup != nil {
				t.Errorf("%s: chain_cancel_total ・first_hit_startup は空のはず", k)
			}
		}
	}
	if got != m4317WantNew {
		t.Errorf("足した行 = %d, want %d", got, m4317WantNew)
	}
}

// TestM4317_BreathingRingFormulaException は検算の例外が円筒の 4 行だけであることを固定する(§4.3 ・破壊確認 (2))。
//
// ★一覧から 1 行を外すと、その行だけが検算に落ちて生成が止まる。ほかの行は落ちない。
func TestM4317_BreathingRingFormulaException(t *testing.T) {
	wantKeys := []string{"arjun/breathing_ring", "arjun/breathing_ring_od", "arjun/rush_breathing_ring", "arjun/rush_breathing_ring_od"}
	if len(totalFormulaExceptions) != len(wantKeys) {
		t.Fatalf("totalFormulaExceptions = %d 行, want %d(円筒の 4 行だけ)", len(totalFormulaExceptions), len(wantKeys))
	}
	for _, k := range wantKeys {
		if strings.TrimSpace(totalFormulaExceptions[k]) == "" {
			t.Errorf("%s: 例外の理由が無い", k)
		}
	}
	order, all := readAllCharacterRowsCurrent(t)
	if err := validate(order, all); err != nil {
		t.Fatalf("今の CSV が検算を通らない: %v", err)
	}
	// 破壊確認: 1 行ずつ外す ⇒ その行だけで落ちる。
	for _, k := range wantKeys {
		reason := totalFormulaExceptions[k]
		delete(totalFormulaExceptions, k)
		err := validate(order, all)
		totalFormulaExceptions[k] = reason
		if err == nil {
			t.Errorf("%s を一覧から外しても検算が通る(例外が効いていない)", k)
			continue
		}
		msg := err.Error()
		if !strings.Contains(msg, "(1 issue(s))") || !strings.Contains(msg, k+": total mismatch") {
			t.Errorf("%s を外したとき、その行だけが落ちるはず: %v", k, err)
		}
	}
}
