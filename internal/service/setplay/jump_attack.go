package setplay

import (
	"sort"
	"strings"

	"github.com/plexiblinp/tacpendium-setplay/internal/model"
	setplayrepo "github.com/plexiblinp/tacpendium-setplay/internal/repository/setplay"
)

// ジャンプ攻撃を重ねる技にするときの計算(M69-02・開発者の決定 D-1437 と Plan の回答・2026-12-19)。
//
// # 当たる瞬間(重ねるモード)
//
// ジャンプ攻撃は「前ジャンプを始めたフレーム」から数え、前ジャンプの T 目に当たるとする。
//
//	T = J − d   (J = 前ジャンプの全体 ＝ データの jump_forward.total。d = jumpAttackHitBeforeLanding)
//	            (ハイジャンプ攻撃は J = high_jump.total − 着地硬直 3。highJumpCode の注記)
//
// エンジンへは Target{Startup: T, Active: 1} を渡す(エンジンは無改修)。受理帯は N=1 の 1 点になり、
// Σ繋ぎ = KA + 1 − T = KA + 1 − J + d ⇒ 前ジャンプは Σ繋ぎ+1 のフレームから始まり、起き上がり(KA+1)に当たる。
// ★繋ぎの費用は J(前ジャンプの全体)。前ジャンプは表記用親(計上ゼロ)として当てる技の直前に積み、費用は当てる技の T に含める
// (through の技の「親からの通し値」と同じ考え方＝二重に数えない)。
// ★技は、第 1 持続がちょうど T に来るように押す(押すのはジャンプの T − 発生 + 1 F 目)。⇒ N は常に 1。
//
// 数の例(リュウ J=43 ・KA 60): T=43 ・Σ繋ぎ=18(真の安全飛び 17 より 1F 多い)。
// (C・ヴァイパーのハイジャンプ攻撃 J=49−3=46 ・KA 60): T=46 ・Σ繋ぎ=15。
//
// # 実測(開発者・2026-12-19・トレーニングモードのフレームメーター)
//
//   - リュウのジャンプ弱P(発生 4)を深く当てると「ジャンプ 39 ／ 発生まで 3 ／ 持続 1(当たる)／ 硬直 3」＝合計 46。
//     当たったのは前ジャンプの 43F 目(＝J・空中の最後のフレーム)⇒ d = 0。
//   - 最速でジャンプ攻撃を押せるのはジャンプの 5F 目(踏み切り 4F)。ザンギエフとリリーだけ 6F 目(踏み切り 5F)。
//     全キャラを開発者が確かめた。
//   - 着地硬直は一律 3F。ジャンプ攻撃を出したときはキャンセルできない(出していなければほぼ全ての行動でキャンセルでき、
//     前ジャンプの全体 43 はその 3F を除いた値)。⇒ ジャンプ攻撃の行の total 46 ＝ 43 ＋ 3。
//     当てる技の後の行動は数えないため、本計算には入れない(有利を数字にするときに効く)。
//
// ★前ジャンプの全体は定数にしない(データから読む。M43-17 で変わりうる)。踏み切りはデータに列が無いため、
// 実測の値をここに置く(データへ移すかは設計卓へ申し送り＝設計伝達レポート)。

// jumpAttackHitBeforeLanding は d(当たるフレームが前ジャンプの全体の何 F 前か)。
// 実測で 0(前ジャンプの最後のフレームで当たる＝最も深い)。
const jumpAttackHitBeforeLanding = 0

// jumpTakeoffDefault は踏み切りの F 数の既定(この間は地上にいてジャンプ攻撃を押せない)。実測。
const jumpTakeoffDefault = 4

// jumpTakeoffByCharacter はキャラの code ごとの踏み切りの F 数のうち、既定と違うもの(実測。全キャラを確かめた)。
var jumpTakeoffByCharacter = map[string]int{
	"zangief": 5,
	"lily":    5,
}

// jumpLandingRecovery は着地硬直の F 数(実測・一律 3)。前ジャンプの全体(jump_forward.total)は含まない
// (攻撃を出さなければキャンセルできるため)が、ハイジャンプの全体(high_jump.total)は含む。
const jumpLandingRecovery = 3

// highJumpCode は C・ヴァイパーのハイジャンプ(特殊技)。ハイジャンプ攻撃(high_jumping_*)の元の動きである
// (派生の登録 move_derivations は無いため code で引く)。
//
// ハイジャンプの実測(開発者・2026-12-19・M69-02 レビュー 高-1 の取り込み):
//   - ハイジャンプは前方 ・垂直とも全体 49(後方は無い)。攻撃を出しても出さなくても 49 ＝ 着地硬直 3 を含む。
//     ⇒ 空中は 49 − 3 ＝ 46。ハイジャンプ弱P を深く当てると「発生まで 45 ／ 持続 1(当たる)／ 硬直 3」＝ 46F 目で当たる。
//     ⇒ J ＝ high_jump.total − jumpLandingRecovery。
//   - 最速で押せるのはハイジャンプの 8F 目(踏み切り 7F)。弱P・弱K・中P・中K・強P・強K の 6 本とも
//     「発生まで」＝ 7 ＋ 発生 − 1 で一致した(フレームメーターは特殊技扱いのためジャンプの水色を出さない)。
const highJumpCode = "high_jump"

// highJumpTakeoff はハイジャンプの踏み切りの F 数(実測)。
const highJumpTakeoff = 7

// neutralJumpAttackMarker は垂直ジャンプからしか出ないジャンプ攻撃の code が含む語である
// (neutral_jumping_* ・high_jumping_neutral_*)。前ジャンプからは出せないため重ねる技にしない(Plan の回答)。
const neutralJumpAttackMarker = "neutral_"

// jumpTakeoffFor はキャラの踏み切りの F 数を返す。
func jumpTakeoffFor(charCode string) int {
	if v, ok := jumpTakeoffByCharacter[charCode]; ok {
		return v
	}
	return jumpTakeoffDefault
}

// isNeutralJumpAttack は垂直ジャンプからしか出ないジャンプ攻撃か。isJumpAttack が true の技にだけ意味がある。
func isNeutralJumpAttack(m setplayrepo.MoveCandidate) bool {
	return strings.Contains(m.Code, neutralJumpAttackMarker)
}

// jumpSources はキャラのジャンプの元の動き(前ジャンプ ・ハイジャンプ)と前ジャンプの踏み切りの F 数である。
type jumpSources struct {
	jumpForward *setplayrepo.MoveCandidate // 前ジャンプ(system の jump_forward)。無ければ nil
	highJump    *setplayrepo.MoveCandidate // ハイジャンプ(特殊技の high_jump)。無ければ nil
	takeoff     int
}

// newJumpSources はキャラの候補から前ジャンプ ・ハイジャンプを引く。
func newJumpSources(cands []setplayrepo.MoveCandidate, charCode string) jumpSources {
	js := jumpSources{takeoff: jumpTakeoffFor(charCode)}
	for i := range cands {
		m := &cands[i]
		switch {
		case m.Code == model.MoveCodeJumpForward && m.Category == model.MoveCategorySystem:
			js.jumpForward = m
		case m.Code == highJumpCode && m.Category == model.MoveCategoryUnique:
			js.highJump = m
		}
	}
	return js
}

// jumpAttackTarget はジャンプ攻撃 tc を重ねる技にするときのエンジンの当てる技と、前に置く元の動きを返す。
// 次のときは ok=false(候補にしない):
//   - 元の動き(前ジャンプ ／ ハイジャンプ)が無い ・全体が未入力
//   - T = J − d が 1 未満
//   - 発生が間に合わない(踏み切り ＋ 発生 > T＝踏み切りの間は押せないため、第 1 持続を T に置けない)
func jumpAttackTarget(tc setplayrepo.MoveCandidate, js jumpSources) (Target, *setplayrepo.MoveCandidate, bool) {
	src, landing, takeoff := js.jumpForward, 0, js.takeoff
	if strings.HasPrefix(tc.Code, jumpAttackUniquePrefix) {
		// ハイジャンプの全体は着地硬直を含むため引く(highJumpCode の注記)。
		src, landing, takeoff = js.highJump, jumpLandingRecovery, highJumpTakeoff
	}
	if src == nil || src.Total == nil || tc.Startup == nil {
		return Target{}, nil, false
	}
	hit := *src.Total - landing - jumpAttackHitBeforeLanding
	if hit < 1 {
		return Target{}, nil, false
	}
	if takeoff+*tc.Startup > hit {
		return Target{}, nil, false
	}
	return Target{Name: tc.Code, Startup: hit, Active: 1}, src, true
}

// HighJumpCode は highJumpCode を返す(検査用。M69-02 レビュー 低-4)。ハイジャンプが C・ヴァイパーの seed に
// 在ることを実 DB で確かめる(code を書き間違えると、ハイジャンプ攻撃は黙って候補から消える)。
func HighJumpCode() string { return highJumpCode }

// JumpTakeoffCharacters は踏み切りが既定と違うキャラの code を昇順で返す(検査用。M69-02 レビュー 低-4)。
// キャラの code が seed に在ることを実 DB で確かめるテスト(internal/infra/migration の
// TestCanary_JumpTakeoffCharactersExistInSeed)が使う。code を書き間違えると黙って既定の 4 に落ちるため。
func JumpTakeoffCharacters() []string {
	out := make([]string, 0, len(jumpTakeoffByCharacter))
	for ch := range jumpTakeoffByCharacter {
		out = append(out, ch)
	}
	sort.Strings(out)
	return out
}
