package setplay

import (
	"testing"

	"github.com/plexiblinp/tacpendium-setplay/internal/model"
	setplayrepo "github.com/plexiblinp/tacpendium-setplay/internal/repository/setplay"
)

// 当てる技の種別「必殺技のラッシュ」(special_rush。本家 M54-04)を固定する。本家の試験のうち、special_rush の分だけを移した。
//
// ★ジャンプ攻撃を当てる技にする規則(本家 M54-04 の後半)は、本家で計算を直している途中のため、まだ移していない
// (直しの後にまとめて取り込む)。必殺技のラッシュ版の行も、公開版 tacpendium のデータに入るまで単体版には無い
// (HANDOVER D2)。そのため、ここは合成の技で判定だけを確かめる。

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
