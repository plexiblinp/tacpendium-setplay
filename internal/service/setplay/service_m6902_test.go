package setplay

import (
	"context"
	"testing"

	"github.com/plexiblinp/tacpendium-setplay/internal/model"
	setplayrepo "github.com/plexiblinp/tacpendium-setplay/internal/repository/setplay"
)

// M69-02: ジャンプ攻撃を重ねる技にするときの計算(jump_attack.go)を固定する。
//
// ★どのテストも「在る条件」と「無い条件」の両方を置く(playbook §4.75)。
// ★破壊確認(指示書 §4.4)はここのテストを赤にする: (1) 当たる瞬間を今までの式(データの発生 ・持続)へ戻す
// ⇒ TestService_JumpAttackMeaty_RyuExample が赤 ／ (2) 汚連携の除外を外す ⇒ TestService_JumpAttackGapExcluded が赤。

// ryuJumpMoves: リュウの実データの値(前ジャンプ 43 ・ジャンプ弱P 発生 4 ・持続 10 ・全体 46)と、繋ぎ 18 の地上の技。
func ryuJumpMoves() []setplayrepo.MoveCandidate {
	return []setplayrepo.MoveCandidate{
		{ID: 1, Code: model.MoveCodeJumpForward, Category: model.MoveCategorySystem, Total: ptr(43)},
		{ID: 2, Code: "jumping_light_punch", Category: model.MoveCategoryNormal, IsAerial: true, FastestUnreachable: true,
			Startup: ptr(4), Active: ptr(10), Total: ptr(46), Damage: ptr(300)},
		{ID: 3, Code: "f18", Category: model.MoveCategoryNormal, Startup: ptr(5), Active: ptr(3), Total: ptr(18), Damage: ptr(100)},
	}
}

// newServiceWithCharCode はキャラの code を指定する版(踏み切りの F 数はキャラの code で引く)。
// 単体版: 本家の fakeComboReader ・fakeMoveReader.charCode の代わりに testService.charCode を使う(service_test.go)。
func newServiceWithCharCode(combo *testCombo, moves []setplayrepo.MoveCandidate, charCode string) testService {
	s := newService(combo, moves, nil)
	s.charCode = charCode
	return s
}

func jumpRows(res *SuggestResult, code string) []Proposal {
	var out []Proposal
	for _, p := range res.Proposals {
		if targetCodeOf(p) == code {
			out = append(out, p)
		}
	}
	return out
}

func TestJumpAttackTarget_Formula(t *testing.T) {
	jf := setplayrepo.MoveCandidate{ID: 1, Code: model.MoveCodeJumpForward, Category: model.MoveCategorySystem, Total: ptr(43)}
	hj := setplayrepo.MoveCandidate{ID: 2, Code: highJumpCode, Category: model.MoveCategoryUnique, Total: ptr(49)}
	js := jumpSources{jumpForward: &jf, highJump: &hj, takeoff: jumpTakeoffDefault}
	jump := func(code string, startup int) setplayrepo.MoveCandidate {
		cat := model.MoveCategoryNormal
		if code[:4] == "high" {
			cat = model.MoveCategoryUnique
		}
		return setplayrepo.MoveCandidate{Code: code, Category: cat, IsAerial: cat == model.MoveCategoryNormal, Startup: ptr(startup), Active: ptr(5)}
	}

	for _, tc := range []struct {
		name     string
		m        setplayrepo.MoveCandidate
		js       jumpSources
		wantOK   bool
		wantHit  int
		wantFrom string
	}{
		// 数の例: リュウ J=43 ・d=0 ⇒ T=43(前ジャンプの最後のフレーム)。持続は 1 点。
		{"リュウ ジャンプ弱P", jump("jumping_light_punch", 4), js, true, 43, model.MoveCodeJumpForward},
		// ハイジャンプ攻撃は high_jump の全体 49 から着地硬直 3 を引いた 46 で当たる(実測)。
		{"ヴァイパー ハイジャンプ強P", jump("high_jumping_heavy_punch", 11), js, true, 46, highJumpCode},
		// ハイジャンプの踏み切りは 7(キャラの踏み切りの既定 4 ではない): 7 ＋ 39 = 46 は間に合う ／ 40 は間に合わない。
		{"ハイジャンプの間に合う境目", jump("high_jumping_heavy_kick", 39), js, true, 46, highJumpCode},
		{"ハイジャンプの間に合わない", jump("high_jumping_heavy_kick", 40), js, false, 0, ""},
		// 境目: 踏み切り 4 ＋ 発生 39 = 43 ≤ 43 は間に合う ／ 発生 40 は間に合わない。
		{"間に合う境目", jump("jumping_heavy_kick", 39), js, true, 43, model.MoveCodeJumpForward},
		{"間に合わない", jump("jumping_heavy_kick", 40), js, false, 0, ""},
		// 踏み切り 5(ザンギエフ ・リリー): 5 ＋ 39 = 44 > 43 は間に合わない。
		{"踏み切り 5 で間に合わない", jump("jumping_heavy_kick", 39), jumpSources{jumpForward: &jf, takeoff: 5}, false, 0, ""},
		// 元の動きが無い ・全体が未入力なら候補にしない。
		{"前ジャンプが無い", jump("jumping_light_punch", 4), jumpSources{highJump: &hj, takeoff: 4}, false, 0, ""},
		{"ハイジャンプが無い", jump("high_jumping_light_punch", 5), jumpSources{jumpForward: &jf, takeoff: 4}, false, 0, ""},
		{"全体が未入力", jump("jumping_light_punch", 4), jumpSources{jumpForward: &setplayrepo.MoveCandidate{Code: model.MoveCodeJumpForward}, takeoff: 4}, false, 0, ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			target, src, ok := jumpAttackTarget(tc.m, tc.js)
			if ok != tc.wantOK {
				t.Fatalf("ok = %v, want %v", ok, tc.wantOK)
			}
			if !ok {
				return
			}
			if target.Startup != tc.wantHit || target.Active != 1 {
				t.Errorf("target = %+v, want Startup %d ・Active 1", target, tc.wantHit)
			}
			if src == nil || src.Code != tc.wantFrom {
				t.Errorf("元の動き = %v, want %s", src, tc.wantFrom)
			}
		})
	}
}

func TestJumpTakeoffFor(t *testing.T) {
	// 実測: 既定 4 ・ザンギエフ ・リリーだけ 5。
	for code, want := range map[string]int{"ryu": 4, "zangief": 5, "lily": 5, "dhalsim": 4, "": 4} {
		if got := jumpTakeoffFor(code); got != want {
			t.Errorf("jumpTakeoffFor(%q) = %d, want %d", code, got, want)
		}
	}
}

func TestService_JumpAttackMeaty_RyuExample(t *testing.T) {
	// 在る条件: KA 60 ⇒ Σ繋ぎ = KA + 1 − J + d = 18 ⇒ 「f18 ＞ 前ジャンプ ＞ ジャンプ弱P」が N=1 ・S=61(起き上がり)で出る。
	svc := newService(newCombo(ptr(60)), ryuJumpMoves(), nil)
	rows := jumpRows(suggestAll(t, svc, SuggestParams{TargetTypes: []string{TargetTypeNormal}}), "jumping_light_punch")
	if len(rows) != 1 {
		t.Fatalf("ジャンプ弱P の行 = %d, want 1: %+v", len(rows), rows)
	}
	p := rows[0]
	if p.S != 61 || p.N != 1 || p.Landing != 61 {
		t.Errorf("S/N/Landing = %d/%d/%d, want 61/1/61", p.S, p.N, p.Landing)
	}
	want := []ProposalStep{
		{MoveID: 3, Code: "f18", Role: RoleFiller, Counted: true},
		{MoveID: 1, Code: model.MoveCodeJumpForward, Role: RoleParent, Counted: false},
		{MoveID: 2, Code: "jumping_light_punch", Role: RoleTarget, Counted: true},
	}
	if len(p.Steps) != len(want) {
		t.Fatalf("steps = %+v, want %+v", p.Steps, want)
	}
	for i := range want {
		if p.Steps[i] != want[i] {
			t.Errorf("step[%d] = %+v, want %+v", i, p.Steps[i], want[i])
		}
	}
	if p.sumFiller != 18 {
		t.Errorf("Σ繋ぎ = %d, want 18", p.sumFiller)
	}
	if !p.hasApproach {
		t.Error("前ジャンプを含む行は接近の印が立つこと")
	}

	// 無い条件: KA 59 ⇒ Σ繋ぎ 17 は作れない ⇒ ジャンプ攻撃の行は無い
	// (今までの式＝発生 4 ・持続 10 なら Σ 46〜55 の予算で行が出うる)。
	svc59 := newService(newCombo(ptr(59)), ryuJumpMoves(), nil)
	if rows := jumpRows(suggestAll(t, svc59, SuggestParams{TargetTypes: []string{TargetTypeNormal}}), "jumping_light_punch"); len(rows) != 0 {
		t.Errorf("KA 59 でジャンプ弱P の行が出た: %+v", rows)
	}
}

func TestService_JumpAttackMeaty_GroundUnchanged(t *testing.T) {
	// 地上の技の計算は変わらない: f18(発生 5 ・持続 3)は S = Σ繋ぎ + 5 ・N = KA + 2 − S。
	svc := newService(newCombo(ptr(60)), ryuJumpMoves(), nil)
	rows := jumpRows(suggestAll(t, svc, SuggestParams{TargetTypes: []string{TargetTypeNormal}}), "f18")
	if len(rows) == 0 {
		t.Fatal("前提: 地上の技の行が出る")
	}
	for _, p := range rows {
		if p.S != p.sumFiller+5 || p.N != 60+2-p.S || p.N < 1 || p.N > 3 {
			t.Errorf("地上の技の行の値がずれた: S=%d N=%d Σ=%d", p.S, p.N, p.sumFiller)
		}
		for _, st := range p.Steps {
			if st.Role == RoleParent {
				t.Errorf("地上の技の行に表記用親が出た: %+v", p.Steps)
			}
		}
	}
}

func TestService_JumpAttackGapExcluded(t *testing.T) {
	// 繋ぎ 10 を足す: 除外が無ければ、ジャンプ攻撃(T=43 ・持続 1)は汚連携の帯 G=1〜13 で Σ繋ぎ=10(G=8)の行を作れる。
	// ⇒ 除外を外すとこのテストが赤になる(破壊確認 (2))。f18 だけでは帯に入る Σ(5〜17)を作れず、赤にならなかった。
	moves := append(ryuJumpMoves(),
		setplayrepo.MoveCandidate{ID: 9, Code: "f10", Category: model.MoveCategoryUnique, Startup: ptr(3), Active: ptr(2), Total: ptr(10), Damage: ptr(100)})
	svc := newService(newCombo(ptr(60)), moves, nil)
	// 無い条件: 汚連携の自動列挙にジャンプ攻撃は出ない。
	gap := targetsOf(suggestAll(t, svc, SuggestParams{Mode: ModeGap, TargetTypes: []string{TargetTypeNormal}}))
	if gap["jumping_light_punch"] {
		t.Errorf("汚連携でジャンプ攻撃が当てる技に出た: %v", gap)
	}
	// 在る条件(対照): 地上の技は汚連携でも出る。
	if !gap["f18"] {
		t.Errorf("前提: 汚連携でも地上の技は出る: %v", gap)
	}
	// 無い条件: 名指ししても出ない(Plan の回答 Q6)。
	id := int64(2)
	named := suggestAll(t, svc, SuggestParams{Mode: ModeGap, TargetMoveID: &id})
	if len(named.Proposals) != 0 {
		t.Errorf("汚連携でジャンプ攻撃を名指しして行が出た: %d 行", len(named.Proposals))
	}
	// 在る条件(対照): 重ねるモードでは名指しで出る。
	if meaty := suggestAll(t, svc, SuggestParams{TargetMoveID: &id}); len(meaty.Proposals) == 0 {
		t.Error("重ねるモードでジャンプ攻撃を名指しして行が出ない")
	}
}

func TestService_NeutralJumpAttackExcluded(t *testing.T) {
	moves := append(ryuJumpMoves(),
		setplayrepo.MoveCandidate{ID: 4, Code: "neutral_jumping_heavy_kick", Category: model.MoveCategoryNormal, IsAerial: true, FastestUnreachable: true,
			Startup: ptr(4), Active: ptr(10), Total: ptr(46), Damage: ptr(800)})
	svc := newService(newCombo(ptr(60)), moves, nil)
	got := targetsOf(suggestAll(t, svc, SuggestParams{TargetTypes: []string{TargetTypeNormal}}))
	// 無い条件: 垂直ジャンプからしか出ない技は出ない。在る条件: 前ジャンプの技は出る。
	if got["neutral_jumping_heavy_kick"] {
		t.Errorf("垂直ジャンプの技が当てる技に出た: %v", got)
	}
	if !got["jumping_light_punch"] {
		t.Errorf("前提: 前ジャンプの技は出る: %v", got)
	}
	id := int64(4)
	if named := suggestAll(t, svc, SuggestParams{TargetMoveID: &id}); len(named.Proposals) != 0 {
		t.Errorf("垂直ジャンプの技を名指しして行が出た: %d 行", len(named.Proposals))
	}
}

func TestService_JumpAttackTakeoffByCharacter(t *testing.T) {
	// 発生 39: 踏み切り 4 なら 43 ≤ 43 で間に合い、ザンギエフ(5)なら 44 > 43 で外れる。KA 42 ⇒ Σ繋ぎ 0。
	moves := []setplayrepo.MoveCandidate{
		{ID: 1, Code: model.MoveCodeJumpForward, Category: model.MoveCategorySystem, Total: ptr(43)},
		{ID: 2, Code: "jumping_heavy_kick_holding", Category: model.MoveCategoryNormal, IsAerial: true, FastestUnreachable: true,
			Startup: ptr(39), Active: ptr(6), Total: ptr(46), Damage: ptr(1500)},
	}
	params := SuggestParams{TargetTypes: []string{TargetTypeNormal}}
	if got := targetsOf(suggestAll(t, newServiceWithCharCode(newCombo(ptr(42)), moves, "ryu"), params)); !got["jumping_heavy_kick_holding"] {
		t.Errorf("踏み切り 4 で間に合う技が出ない: %v", got)
	}
	if got := targetsOf(suggestAll(t, newServiceWithCharCode(newCombo(ptr(42)), moves, "zangief"), params)); got["jumping_heavy_kick_holding"] {
		t.Errorf("踏み切り 5 で間に合わない技が出た: %v", got)
	}
}

func TestService_JumpAttackWithoutJumpForward(t *testing.T) {
	// 前ジャンプの行が無いキャラ(データの欠け)では、ジャンプ攻撃を当てる技にしない(定数で補わない)。
	moves := ryuJumpMoves()[1:]
	res, err := newService(newCombo(ptr(60)), moves, nil).SuggestForCombo(context.Background(), 1, SuggestParams{TargetTypes: []string{TargetTypeNormal}, Limit: maxLimit})
	if err != nil {
		t.Fatal(err)
	}
	if got := targetsOf(res); got["jumping_light_punch"] || !got["f18"] {
		t.Errorf("前ジャンプが無いのにジャンプ攻撃が出た(または地上の技が出ない): %v", got)
	}
}

// ヴァイパーの実データの値: ハイジャンプ 49(着地硬直込み)・ハイジャンプ弱P 発生 5 ・持続 6 ・全体 49 と、繋ぎ 15 の地上の技。
func viperHighJumpMoves() []setplayrepo.MoveCandidate {
	return []setplayrepo.MoveCandidate{
		{ID: 1, Code: highJumpCode, Category: model.MoveCategoryUnique, Total: ptr(49)},
		{ID: 2, Code: "high_jumping_light_punch", Category: model.MoveCategoryUnique, FastestUnreachable: true,
			Startup: ptr(5), Active: ptr(6), Total: ptr(49), Damage: ptr(300)},
		{ID: 3, Code: "f15", Category: model.MoveCategoryNormal, Startup: ptr(5), Active: ptr(3), Total: ptr(15), Damage: ptr(100)},
	}
}

func TestService_HighJumpAttackMeaty_ViperExample(t *testing.T) {
	// 在る条件: KA 60 ⇒ T = 49 − 3 = 46 ⇒ Σ繋ぎ = 61 − 46 = 15 ⇒ 「f15 ＞ ハイジャンプ ＞ ハイジャンプ弱P」が N=1 ・S=61。
	id := int64(2)
	params := SuggestParams{TargetTypes: []string{TargetTypeNormal, TargetTypeUnique}, TargetMoveID: &id}
	svc := newServiceWithCharCode(newCombo(ptr(60)), viperHighJumpMoves(), "c_viper")
	rows := jumpRows(suggestAll(t, svc, params), "high_jumping_light_punch")
	if len(rows) != 1 {
		t.Fatalf("ハイジャンプ弱P の行 = %d, want 1: %+v", len(rows), rows)
	}
	p := rows[0]
	if p.S != 61 || p.N != 1 || p.sumFiller != 15 {
		t.Errorf("S/N/Σ繋ぎ = %d/%d/%d, want 61/1/15", p.S, p.N, p.sumFiller)
	}
	want := []ProposalStep{
		{MoveID: 3, Code: "f15", Role: RoleFiller, Counted: true},
		{MoveID: 1, Code: highJumpCode, Role: RoleParent, Counted: false},
		{MoveID: 2, Code: "high_jumping_light_punch", Role: RoleTarget, Counted: true},
	}
	if len(p.Steps) != len(want) {
		t.Fatalf("steps = %+v, want %+v", p.Steps, want)
	}
	for i := range want {
		if p.Steps[i] != want[i] {
			t.Errorf("step[%d] = %+v, want %+v", i, p.Steps[i], want[i])
		}
	}

	// 無い条件: 着地硬直を引かない(J=49)なら Σ繋ぎ 12 で当たる計算になる。KA 63 ⇒ Σ繋ぎ 18 は f15 では作れない
	// ⇒ 行は無い(J=49 なら KA 63 は Σ15 で行が出る＝着地硬直を引き忘れると赤)。
	svc63 := newServiceWithCharCode(newCombo(ptr(63)), viperHighJumpMoves(), "c_viper")
	if rows := jumpRows(suggestAll(t, svc63, params), "high_jumping_light_punch"); len(rows) != 0 {
		t.Errorf("KA 63 でハイジャンプ弱P の行が出た(着地硬直を引いていない): %+v", rows)
	}
}
