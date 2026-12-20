package seedgen

import (
	"sort"
	"strings"
	"testing"
)

// readCSVBeforeM5404 は 1 キャラの CSV を「000017 より前」の形で読む: 000017 が足した必殺技のラッシュ版の行
// (元技の category が special の rush_variant)を除き、RowIndex を startRowIndex から振り直す。
//
// ★000017 より前のマイグレ(第一波 〜 000015)を CSV から作り直す凍結 golden のテストは、これで読む。
// それらのマイグレの時点では CSV にこの行が無かったため、今の CSV のまま読むと、マイグレに無い行が生成物に
// 混ざって golden と食い違う(凍結 golden は適用済みのマイグレの写しであり、書き換えない)。
// ★000017 の行は CSV の各キャラの末尾に足してある(scripts/m54-04-append-special-rush.py)。⇒ 除いても
// 残りの行の順は変わらず、振り直した RowIndex は足す前の CSV の RowIndex と同じになる。
//
// ★【M43-17】000017 より前は 000019 よりも前である。⇒ まず readCSVBeforeM4317 で 2026-12-17 の調整の前の形
// (足した行を除き、変えた値を旧へ戻す)にしてから、000017 の行を除く。
func readCSVBeforeM5404(path string, startRowIndex int) ([]MoveRow, error) {
	rows, err := readCSVBeforeM4317(path, 0)
	if err != nil {
		return nil, err
	}
	cat := map[string]string{}
	for _, r := range rows {
		cat[r.MoveCode] = r.Category
	}
	out := make([]MoveRow, 0, len(rows))
	for _, r := range rows {
		if r.Category == "rush_variant" && r.isRush() && cat[r.OriginalMoveCode] == "special" {
			continue
		}
		r.RowIndex = startRowIndex + len(out)
		out = append(out, r)
	}
	return out, nil
}

// M54-04(必殺技のラッシュ版・マイグレ 000017)の生成器テスト。
//
//   - 生成物: 000017 の up / down が、今の CSV ＋ 既存の生成器 ＋ generate_m5404.go から作り直したものと byte 一致する
//     (★未固定のあいだ。固定済みになれば在ることだけを確かめる＝assertGeneratedMigration)
//   - 行の値: CSV の rush 行が「発生 ・全体は元技 +11F、ほかの値は元技のまま、印は元技から写す」になっている
//   - 別名: 足した行の表記が既存の行の表記を変えず、既存の表記と被らない

// m5404Want は M54-04 の Plan で数え直した行の数である(述語 584 − 除外 3 ＋ 追加 78)。
const m5404Want = 659

// m5404Rows は全キャラの CSV を読み、足した rush 行だけを取り出す。
func m5404Rows(t *testing.T) ([]string, map[string][]MoveRow, map[string][]MoveRow) {
	t.Helper()
	// ★【M43-17】000017 を作った時点の CSV(000019 の前の形)で読む。000019 が足した必殺技のラッシュ版
	// (エドの最大ホールド版 3 本 ・ヤスミンのホールド版 1 本)は 000017 の行ではない。
	order, all := readAllCharacterRowsWith(t, readCSVBeforeM4317)
	newOrder, newRows := SpecialRushRows(order, all)
	return newOrder, all, newRows
}

// renderM5404Migration は 000017 の up / down の全文を作る。
//
// up  ＝ moves(＋official_ja_move ・original_move_id)→ is_derived → 手書きの列 → numeric → srk
// down＝ srk → numeric → moves(official_ja_move を含む別名 ・moves)
func renderM5404Migration(t *testing.T) (string, string, map[string]*SpecialRushAliasResult) {
	t.Helper()
	order, all, rows := m5404Rows(t)
	n := 0
	for _, c := range order {
		n += len(rows[c])
	}
	moves, err := GenerateWithHeader(order, rows, M5404SectionHeader("moves: 必殺技のラッシュ版(CSV。official_ja_move の別名 ・original_move_id を含む)"))
	if err != nil {
		t.Fatalf("GenerateWithHeader: %v", err)
	}
	derived, err := GenerateDerivedBackfill(order, rows, M5404SectionHeader("moves.is_derived: 必殺技のラッシュ版(CSV)"))
	if err != nil {
		t.Fatalf("GenerateDerivedBackfill: %v", err)
	}
	cols, err := SeedColumnsSQL(order, rows, M5404SectionHeader("moves: seedgen が SQL へ出さない列(値は CSV)"))
	if err != nil {
		t.Fatalf("SeedColumnsSQL: %v", err)
	}
	aliases := map[string]*SpecialRushAliasResult{}
	for _, rule := range []AliasPresetRule{NumericRule, SRKRule} {
		res, err := SpecialRushAliasSQL(rule, order, all, rows, M5404SectionHeader("preset "+rule.PresetCode+": 必殺技のラッシュ版(CSV)"))
		if err != nil {
			t.Fatalf("SpecialRushAliasSQL(%s): %v", rule.PresetCode, err)
		}
		aliases[rule.PresetCode] = res
	}
	up := M5404MigrationPreamble("up", n) +
		moves.UpSQL +
		derived.UpSQL +
		cols +
		aliases["numeric"].UpSQL +
		aliases["srk"].UpSQL
	down := M5404MigrationPreamble("down", n) +
		aliases["srk"].DownSQL +
		aliases["numeric"].DownSQL +
		moves.DownSQL
	return up, down, aliases
}

// TestM5404_MigrationIsGenerated は 000017 を固定の一覧の基準で扱う(M43-07 の型)。
func TestM5404_MigrationIsGenerated(t *testing.T) {
	assertGeneratedMigration(t, M5404Stem, func() (string, string) {
		up, down, _ := renderM5404Migration(t)
		return up, down
	})
}

// TestM5404_RushRowsFollowTheRule は CSV の必殺技のラッシュ版の行が開発者の決めた規則どおりかを固定する。
//
// ★今の CSV を読む。固定後に CSV を直すと赤になりうる(そのときは新しい連番のマイグレと本テストを直す)。
func TestM5404_RushRowsFollowTheRule(t *testing.T) {
	order, all, rows := m5404Rows(t)
	got := 0
	for _, code := range order {
		byMove := map[string]MoveRow{}
		for _, r := range all[code] {
			byMove[r.MoveCode] = r
		}
		for _, r := range rows[code] {
			got++
			o, ok := byMove[r.OriginalMoveCode]
			if !ok {
				t.Errorf("%s/%s: 元技 %s が CSV に無い", code, r.MoveCode, r.OriginalMoveCode)
				continue
			}
			plus11 := func(name string, rv, ov *int) {
				if rv == nil || ov == nil || *rv != *ov+11 {
					t.Errorf("%s/%s: %s = %s, want 元技 %s + 11", code, r.MoveCode, name, intStr(rv), intStr(ov))
				}
			}
			plus11("startup", r.Startup, o.Startup)
			plus11("total", r.Total, o.Total)
			same := func(name string, rv, ov *int) {
				if intStr(rv) != intStr(ov) {
					t.Errorf("%s/%s: %s = %s, want 元技のまま %s", code, r.MoveCode, name, intStr(rv), intStr(ov))
				}
			}
			same("active", r.Active, o.Active)
			same("recovery", r.Recovery, o.Recovery)
			same("damage", r.Damage, o.Damage)
			same("on_hit", r.OnHit, o.OnHit)
			same("on_block", r.OnBlock, o.OnBlock)
			if r.MoveCode != "rush_"+o.MoveCode || r.NameJA != o.NameJA+"(ラッシュ)" {
				t.Errorf("%s/%s: code ・名前が既存のラッシュ版の型と違う(%s)", code, r.MoveCode, r.NameJA)
			}
			if r.IsProjectile != o.IsProjectile || r.FastestUnreachable != o.FastestUnreachable {
				t.Errorf("%s/%s: is_projectile ・fastest_unreachable が元技から写っていない", code, r.MoveCode)
			}
			if !r.IsDerived || r.IsAerial || r.StartupBasis != "through" || r.Command != "" {
				t.Errorf("%s/%s: is_derived ・is_aerial ・startup_basis ・command が既存のラッシュ版の型と違う", code, r.MoveCode)
			}
		}
	}
	if got != m5404Want {
		t.Errorf("必殺技のラッシュ版 = %d 行, want %d", got, m5404Want)
	}
}

// TestM5404_AliasesDoNotDisturbExistingRows は、足した行の表記が既存の行の表記を変えず、
// 既存の表記とも被らないことを固定する(被ると UNIQUE(preset_id, character_id, alias_text) で up が落ちる)。
func TestM5404_AliasesDoNotDisturbExistingRows(t *testing.T) {
	order, all, rows := m5404Rows(t)
	newCode := map[string]map[string]bool{}
	for _, c := range order {
		newCode[c] = map[string]bool{}
		for _, r := range rows[c] {
			newCode[c][r.MoveCode] = true
		}
	}
	format := resolveOptions(nil).format
	for _, rule := range []AliasPresetRule{NumericRule, SRKRule} {
		for _, c := range order {
			var before []MoveRow
			for _, r := range all[c] {
				if !newCode[c][r.MoveCode] {
					before = append(before, r)
				}
			}
			old, _, _, _, _ := resolveCharacter(rule, c, before, format)
			cur, _, _, _, _ := resolveCharacter(rule, c, all[c], format)
			oldText := map[string]string{}
			used := map[string]string{}
			for _, a := range old {
				oldText[a.MoveCode] = a.AliasText
				used[a.AliasText] = a.MoveCode
			}
			for _, a := range cur {
				if newCode[c][a.MoveCode] {
					if prev, dup := used[a.AliasText]; dup {
						t.Errorf("%s %s/%s: 表記 %q が既存の %s と被る", rule.PresetCode, c, a.MoveCode, a.AliasText, prev)
					}
					continue
				}
				if oldText[a.MoveCode] != a.AliasText {
					t.Errorf("%s %s/%s: 既存の行の表記が変わる %q → %q", rule.PresetCode, c, a.MoveCode, oldText[a.MoveCode], a.AliasText)
				}
				delete(oldText, a.MoveCode)
			}
			var lost []string
			for code := range oldText {
				lost = append(lost, code)
			}
			sort.Strings(lost)
			if len(lost) > 0 {
				t.Errorf("%s %s: 既存の行の表記が消える %v", rule.PresetCode, c, lost)
			}
		}
	}
}

// TestM5404_GenerationMeasurements は 000017 の生成の実測を固定する(完了報告の数と同じ)。
func TestM5404_GenerationMeasurements(t *testing.T) {
	up, down, aliases := renderM5404Migration(t)
	if strings.Contains(up, "INSERT INTO characters") || strings.Contains(down, "DELETE FROM characters") {
		t.Error("000017 は characters に触れない")
	}
	// ★被りが 0 であること: 取込の被りの表(internal/aliascollision/table_gen.go)は 000017 より前の CSV から
	// 作る(TestM4305_CollisionTableIsGenerated ・readAllCharacterRows)。足した行が被りを作らない限り、表は今の
	// 組み込みの行と一致する。被りが出たら、表の生成を今の CSV へ切り替えること。
	// ★出した行 ・作れなかった行の数は完了報告の値(元技が numeric / srk の表記を持たない行は rush も作らない)。
	for preset, wantEmitted := range map[string]int{"numeric": 591, "srk": 591} {
		res := aliases[preset]
		if len(res.Collisions) != 0 {
			t.Errorf("%s: 足した行の被り = %d, want 0", preset, len(res.Collisions))
		}
		if len(res.Emitted) != wantEmitted || len(res.Emitted)+len(res.Unfilled) != m5404Want {
			t.Errorf("%s: 出した %d ・作れなかった %d, want %d ・%d", preset, len(res.Emitted), len(res.Unfilled), wantEmitted, m5404Want-wantEmitted)
		}
	}
	for preset, res := range aliases {
		t.Logf("%s: 出した %d 行 ・表記を作れなかった %d 行 ・被り %d 件", preset, len(res.Emitted), len(res.Unfilled), len(res.Collisions))
		for _, u := range res.Unfilled {
			t.Logf("  unfilled %s/%s %s %s", u.CharCode, u.MoveCode, u.Reason, u.Detail)
		}
	}
}
