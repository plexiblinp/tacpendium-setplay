package setplay

import (
	"context"
	"testing"

	"github.com/plexiblinp/tacpendium-setplay/internal/model"
	setplayrepo "github.com/plexiblinp/tacpendium-setplay/internal/repository/setplay"
)

// ジャンプ攻撃を当てる技にする規則(本家 M54-04 の後半と M69-02)を固定する。本家の試験を移した。
//
// ★単体版: 規則は jumpAttackTargetsEnabled が true のときだけ効く(公開版 tacpendium が出すまで false)。
// ここのテストは enableJumpAttack で true にして本家の挙動を確かめる。false の挙動(取り込み前と同じ)は
// TestJumpAttack_DisabledKeepsOldBehavior と、適合性テスト(engine の TestConformance_UpstreamOracle)が見る。

// enableJumpAttack はテストの間だけジャンプ攻撃の規則を有効にする。
func enableJumpAttack(t *testing.T) {
	t.Helper()
	orig := jumpAttackTargetsEnabled
	jumpAttackTargetsEnabled = true
	t.Cleanup(func() { jumpAttackTargetsEnabled = orig })
}

// newServiceWithCharCode はキャラの code を指定する版(踏み切りの F 数はキャラの code で引く)。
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

func TestJumpAttack_DisabledKeepsOldBehavior(t *testing.T) {
	// 無い条件: 規則が無効なら、ジャンプ攻撃は fastest_unreachable のとおり自動列挙から外れ、ガード時の絞り込みも通らない。
	if jumpAttackTargetsEnabled {
		t.Fatal("前提: 公開版が出すまで jumpAttackTargetsEnabled は false")
	}
	m := setplayrepo.MoveCandidate{Code: "jumping_light_punch", Category: model.MoveCategoryNormal, IsAerial: true}
	if isJumpAttack(m) {
		t.Error("無効のときに isJumpAttack が true")
	}
	got := targetsOf(suggestAll(t, newService(newCombo(ptr(60)), ryuJumpMoves(), nil), SuggestParams{TargetTypes: []string{TargetTypeNormal}}))
	if got["jumping_light_punch"] || !got["f18"] {
		t.Errorf("無効のときにジャンプ攻撃が出た(または地上の技が出ない): %v", got)
	}
	// 在る条件(対照): 有効にすると出る。
	enableJumpAttack(t)
	got = targetsOf(suggestAll(t, newService(newCombo(ptr(60)), ryuJumpMoves(), nil), SuggestParams{TargetTypes: []string{TargetTypeNormal}}))
	if !got["jumping_light_punch"] {
		t.Errorf("有効にしてもジャンプ攻撃が出ない: %v", got)
	}
}

// jumpFixture: ジャンプ攻撃(normal ・is_aerial ・fastest_unreachable ・on_block NULL)、特殊技の high_jumping_*、
// fastest_unreachable だがジャンプ攻撃でない地上の技(対照)、on_block を持つ地上の技(対照)。
// KA=5 ・startup 5 → 予算 1 → N=2。total 30 は予算を超えるため繋ぎにならない。
//
// ★本家 M69-02: ジャンプ攻撃の当たる瞬間は前ジャンプの全体から数える(jump_attack.go)。
// ⇒ 前ジャンプを全体 6 で置く(KA=5 なら T=6 ・Σ繋ぎ=0)。high_jumping_* はハイジャンプの踏み切り 7 が
// この小さな KA に収まらないため提案には出ない ⇒ 自動列挙に入ることは collectTargets で直接確かめる。ジャンプ攻撃の発生は 2(踏み切り 4 ＋ 2 ≤ 6)。
// 全体 6 は地上の技の予算 1 を超えるため繋ぎにならない(地上の技の行は本家 M54-04 の時と同じ)。
func jumpFixture() []setplayrepo.MoveCandidate {
	return []setplayrepo.MoveCandidate{
		{ID: 1, Code: "jumping_heavy_kick", Category: model.MoveCategoryNormal, IsAerial: true, FastestUnreachable: true,
			Startup: ptr(2), Active: ptr(5), Total: ptr(30), Damage: ptr(800)},
		{ID: 2, Code: "high_jumping_heavy_kick", Category: model.MoveCategoryUnique, FastestUnreachable: true,
			Startup: ptr(2), Active: ptr(5), Total: ptr(30), Damage: ptr(800)},
		{ID: 5, Code: model.MoveCodeJumpForward, Category: model.MoveCategorySystem, Total: ptr(6)},
		{ID: 6, Code: "high_jump", Category: model.MoveCategoryUnique, Total: ptr(6)},
		{ID: 3, Code: "anti_air_only", Category: model.MoveCategoryUnique, FastestUnreachable: true,
			Startup: ptr(5), Active: ptr(5), Total: ptr(30), Damage: ptr(800), OnBlock: ptr(5)},
		{ID: 4, Code: "ground_minus2", Category: model.MoveCategoryUnique,
			Startup: ptr(5), Active: ptr(5), Total: ptr(30), Damage: ptr(800), OnBlock: ptr(-2)},
	}
}

func TestService_JumpAttackIsAutoTarget(t *testing.T) {
	enableJumpAttack(t)
	svc := newService(newCombo(ptr(5)), jumpFixture(), nil)
	got := targetsOf(suggestAll(t, svc, SuggestParams{NMin: 1, TargetTypes: []string{TargetTypeNormal, TargetTypeUnique}}))
	// 在る条件: ジャンプ攻撃(通常技の空中の技)は fastest_unreachable でも自動列挙に入る。
	if !got["jumping_heavy_kick"] {
		t.Errorf("ジャンプ攻撃が自動の当てる技に出ない: %v", got)
	}
	// 在る条件: high_jumping_* も fastest_unreachable でも自動列挙に入る(提案の行はハイジャンプの踏み切り 7 が
	// KA=5 に収まらず出ないため、列挙を直接見る。ハイジャンプ攻撃の行は このファイルの TestService_HighJumpAttackMeaty_ViperExample)。
	listed := map[string]bool{}
	for _, m := range collectTargets(jumpFixture(), nil, SuggestParams{NMin: 1, TargetTypes: []string{TargetTypeNormal, TargetTypeUnique}}) {
		listed[m.Code] = true
	}
	if !listed["high_jumping_heavy_kick"] {
		t.Errorf("ハイジャンプ攻撃が自動列挙に入らない: %v", listed)
	}
	// 無い条件: ジャンプ攻撃でない fastest_unreachable の技は今までどおり外れる。
	if got["anti_air_only"] {
		t.Errorf("ジャンプ攻撃でない fastest_unreachable の技が出た: %v", got)
	}
	if !got["ground_minus2"] {
		t.Errorf("前提: 地上の技は出る: %v", got)
	}
}

func TestRefine_BlockSafeOnly_PassesJumpAttack(t *testing.T) {
	enableJumpAttack(t)
	svc := newService(newCombo(ptr(5)), jumpFixture(), nil)
	on := targetsOf(suggestAll(t, svc, SuggestParams{NMin: 1, TargetTypes: []string{TargetTypeNormal, TargetTypeUnique}, BlockSafeOnly: true}))
	// 在る条件: ジャンプ攻撃は on_block が NULL でも「ガード時 0F 以上だけ」を通る。
	if !on["jumping_heavy_kick"] {
		t.Errorf("ガード時 0F 以上だけでジャンプ攻撃が残らない: %v", on)
	}
	// 無い条件: 地上の −2(−2 + 2 − 1 = −1)は今までどおり消える。
	if on["ground_minus2"] {
		t.Errorf("ガード時 0F 以上だけで −1F の行が残った: %v", on)
	}
}

func TestIsJumpAttack(t *testing.T) {
	enableJumpAttack(t)
	for _, tc := range []struct {
		m    setplayrepo.MoveCandidate
		want bool
	}{
		{setplayrepo.MoveCandidate{Code: "jumping_light_punch", Category: model.MoveCategoryNormal, IsAerial: true}, true},
		{setplayrepo.MoveCandidate{Code: "standing_light_punch", Category: model.MoveCategoryNormal}, false},
		{setplayrepo.MoveCandidate{Code: "high_jumping_light_punch", Category: model.MoveCategoryUnique}, true},
		// unique の is_aerial(ラッシュ版を作らない印)だけではジャンプ攻撃にしない。
		{setplayrepo.MoveCandidate{Code: "air_dive", Category: model.MoveCategoryUnique, IsAerial: true}, false},
		{setplayrepo.MoveCandidate{Code: "jumping_heavy_punch_tc", Category: model.MoveCategoryTargetCombo, IsAerial: true}, false},
	} {
		if got := isJumpAttack(tc.m); got != tc.want {
			t.Errorf("isJumpAttack(%s/%s) = %v, want %v", tc.m.Category, tc.m.Code, got, tc.want)
		}
	}
}

// ryuJumpMoves: リュウの実データの値(前ジャンプ 43 ・ジャンプ弱P 発生 4 ・持続 10 ・全体 46)と、繋ぎ 18 の地上の技。
func ryuJumpMoves() []setplayrepo.MoveCandidate {
	return []setplayrepo.MoveCandidate{
		{ID: 1, Code: model.MoveCodeJumpForward, Category: model.MoveCategorySystem, Total: ptr(43)},
		{ID: 2, Code: "jumping_light_punch", Category: model.MoveCategoryNormal, IsAerial: true, FastestUnreachable: true,
			Startup: ptr(4), Active: ptr(10), Total: ptr(46), Damage: ptr(300)},
		{ID: 3, Code: "f18", Category: model.MoveCategoryNormal, Startup: ptr(5), Active: ptr(3), Total: ptr(18), Damage: ptr(100)},
	}
}

func TestJumpAttackTarget_Formula(t *testing.T) {
	enableJumpAttack(t)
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
	enableJumpAttack(t)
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
	enableJumpAttack(t)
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
	enableJumpAttack(t)
	// 繋ぎ 10 を足す: 除外が無ければ、ジャンプ攻撃(T=43 ・持続 1)は汚連携の帯 G=1〜13 で Σ繋ぎ=10(G=8)の行を作れる。
	// ⇒ 除外を外すとこのテストが赤になる。f18 だけでは帯に入る Σ(5〜17)を作れず、赤にならなかった。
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
	// 無い条件: 名指ししても出ない。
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
	enableJumpAttack(t)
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
	enableJumpAttack(t)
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
	enableJumpAttack(t)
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
	enableJumpAttack(t)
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
