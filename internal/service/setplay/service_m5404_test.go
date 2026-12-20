package setplay

import (
	"testing"

	"github.com/plexiblinp/tacpendium-setplay/internal/model"
	setplayrepo "github.com/plexiblinp/tacpendium-setplay/internal/repository/setplay"
)

// M54-04: 当てる技の種別「必殺技のラッシュ」(special_rush)と、ジャンプ攻撃を当てる技の対象にする規則を固定する。
//
// ★どのテストも「在る条件」と「無い条件」の両方を置く(playbook §4.75)。
// ★破壊確認(指示書 §4.4 (2) ・(3))はここのテストを赤にする。

// targetCodeOf は提案の当てる技の code である(最後のステップ)。
func targetCodeOf(p Proposal) string { return p.Steps[len(p.Steps)-1].Code }

// targetsOf は提案の当てる技の code の集合である。
func targetsOf(res *SuggestResult) map[string]bool {
	out := map[string]bool{}
	for _, p := range res.Proposals {
		out[targetCodeOf(p)] = true
	}
	return out
}

// specialRushFixture: 元技 hadoken(special ・弾)と shoryuken(special ・非弾)、そのラッシュ版、
// 通常技のラッシュ版(対照)と繋ぎ 1 本。meaty KA=40 ・target startup 20 → 予算 21 ・繋ぎ total 18 で N を作る。
func specialRushFixture() []setplayrepo.MoveCandidate {
	return []setplayrepo.MoveCandidate{
		{ID: 1, Code: "hadoken", Category: model.MoveCategorySpecial, IsProjectile: true, Startup: ptr(9), Active: ptr(4), Total: ptr(40), Damage: ptr(600)},
		{ID: 2, Code: "shoryuken", Category: model.MoveCategorySpecial, Startup: ptr(9), Active: ptr(4), Total: ptr(50), Damage: ptr(1200)},
		{ID: 3, Code: "standing_medium_punch", Category: model.MoveCategoryNormal, Startup: ptr(9), Active: ptr(4), Total: ptr(30), Damage: ptr(600)},
		{ID: 11, Code: "rush_hadoken", Category: model.MoveCategoryRushVariant, OriginalMoveID: ptr64(1), IsProjectile: true,
			Startup: ptr(20), Active: ptr(4), Total: ptr(51), Damage: ptr(600), IsDerived: true, StartupBasis: model.MoveStartupBasisThrough},
		{ID: 12, Code: "rush_shoryuken", Category: model.MoveCategoryRushVariant, OriginalMoveID: ptr64(2),
			Startup: ptr(20), Active: ptr(4), Total: ptr(61), Damage: ptr(1200), IsDerived: true, StartupBasis: model.MoveStartupBasisThrough},
		{ID: 13, Code: "rush_standing_medium_punch", Category: model.MoveCategoryRushVariant, OriginalMoveID: ptr64(3),
			Startup: ptr(20), Active: ptr(4), Total: ptr(41), Damage: ptr(600), IsDerived: true, StartupBasis: model.MoveStartupBasisThrough},
		{ID: 30, Code: "f18", Category: model.MoveCategoryNormal, Startup: ptr(5), Active: ptr(3), Total: ptr(18), Damage: ptr(100)},
	}
}

func TestMoveTargetType_SpecialRush(t *testing.T) {
	cands := specialRushFixture()
	catByID := map[int64]string{}
	for _, m := range cands {
		catByID[m.ID] = m.Category
	}
	for _, tc := range []struct {
		code string
		want string
	}{
		{"rush_hadoken", TargetTypeSpecialRush},   // 元が special(弾)→ 弾 ・非弾を分けない
		{"rush_shoryuken", TargetTypeSpecialRush}, // 元が special(非弾)
		{"rush_standing_medium_punch", TargetTypeNormalRush},
		{"hadoken", TargetTypeSpecialProjectile}, // 元技そのものは今までどおり
	} {
		for _, m := range cands {
			if m.Code == tc.code {
				if got := moveTargetType(m, catByID); got != tc.want {
					t.Errorf("moveTargetType(%s) = %q, want %q", tc.code, got, tc.want)
				}
			}
		}
	}
	if !isRushTargetType(TargetTypeSpecialRush) {
		t.Error("special_rush は rush 種別(is_derived の除外を外す)であること")
	}
}

func TestService_SpecialRushTargetType(t *testing.T) {
	svc := newService(newCombo(ptr(40)), specialRushFixture(), nil)

	// 在る条件: special_rush を選ぶと必殺技のラッシュ版が当てる技に出る(弾 ・非弾とも)。通常技のラッシュ版は出ない。
	on := targetsOf(suggestAll(t, svc, SuggestParams{TargetTypes: []string{TargetTypeSpecialRush}}))
	if !on["rush_hadoken"] || !on["rush_shoryuken"] {
		t.Errorf("special_rush で必殺技のラッシュ版が当てる技に出ない: %v", on)
	}
	if on["rush_standing_medium_punch"] {
		t.Errorf("special_rush で通常技のラッシュ版が出た: %v", on)
	}

	// 無い条件: 既定の 3 種別(special_rush を選ばない)では出ない。
	def := targetsOf(suggestAll(t, svc, SuggestParams{TargetTypes: []string{TargetTypeNormal, TargetTypeUnique, TargetTypeSpecialProjectile}}))
	if def["rush_hadoken"] || def["rush_shoryuken"] {
		t.Errorf("既定の種別で必殺技のラッシュ版が当てる技に出た: %v", def)
	}
}

func TestService_SpecialRushIsFiller(t *testing.T) {
	// 繋ぎ: 必殺技のラッシュ版(total 51)は既存のゲートのまま繋ぎに入る(category で絞らない)。
	// KA=60 ・target f18 で予算 = 60 − 5 + 1 = 56 → 繋ぎ 51 が入る。
	moves := []setplayrepo.MoveCandidate{
		{ID: 1, Code: "hadoken", Category: model.MoveCategorySpecial, IsProjectile: true, Startup: ptr(9), Active: ptr(4), Total: ptr(40), Damage: ptr(600)},
		{ID: 11, Code: "rush_hadoken", Category: model.MoveCategoryRushVariant, OriginalMoveID: ptr64(1), IsProjectile: true,
			Startup: ptr(20), Active: ptr(4), Total: ptr(51), Damage: ptr(600), IsDerived: true, StartupBasis: model.MoveStartupBasisThrough},
		{ID: 30, Code: "f18", Category: model.MoveCategoryNormal, Startup: ptr(5), Active: ptr(8), Total: ptr(18), Damage: ptr(100)},
	}
	svc := newService(newCombo(ptr(60)), moves, nil)
	res := suggestAll(t, svc, SuggestParams{TargetTypes: []string{TargetTypeNormal}})
	var sawFiller bool
	for _, p := range res.Proposals {
		for _, st := range p.Steps {
			if st.Role == RoleFiller && st.Code == "rush_hadoken" {
				sawFiller = true
			}
		}
	}
	if !sawFiller {
		t.Errorf("必殺技のラッシュ版が繋ぎに入らない: %d 行", len(res.Proposals))
	}
}

// jumpFixture: ジャンプ攻撃(normal ・is_aerial ・fastest_unreachable ・on_block NULL)、特殊技の high_jumping_*、
// fastest_unreachable だがジャンプ攻撃でない地上の技(対照)、on_block を持つ地上の技(対照)。
// KA=5 ・startup 5 → 予算 1 → N=2。total 30 は予算を超えるため繋ぎにならない。
//
// ★M69-02: ジャンプ攻撃の当たる瞬間は前ジャンプの全体から数える(jump_attack.go)。
// ⇒ 前ジャンプを全体 6 で置く(KA=5 なら T=6 ・Σ繋ぎ=0)。high_jumping_* はハイジャンプの踏み切り 7 が
// この小さな KA に収まらないため提案には出ない ⇒ 自動列挙に入ることは collectTargets で直接確かめる。ジャンプ攻撃の発生は 2(踏み切り 4 ＋ 2 ≤ 6)。
// 全体 6 は地上の技の予算 1 を超えるため繋ぎにならない(地上の技の行は M54-04 の時と同じ)。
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
	svc := newService(newCombo(ptr(5)), jumpFixture(), nil)
	got := targetsOf(suggestAll(t, svc, SuggestParams{NMin: 1, TargetTypes: []string{TargetTypeNormal, TargetTypeUnique}}))
	// 在る条件: ジャンプ攻撃(通常技の空中の技)は fastest_unreachable でも自動列挙に入る。
	if !got["jumping_heavy_kick"] {
		t.Errorf("ジャンプ攻撃が自動の当てる技に出ない: %v", got)
	}
	// 在る条件: high_jumping_* も fastest_unreachable でも自動列挙に入る(提案の行はハイジャンプの踏み切り 7 が
	// KA=5 に収まらず出ないため、列挙を直接見る。ハイジャンプ攻撃の行は service_m6902_test.go)。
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
