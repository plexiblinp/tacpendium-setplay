// 重ねたときの有利フレーム(開発者の要望 2026-10-25)。moves DB の onHit・onBlock は持続 1F 目を当てたときの値
// (docs/data/moves-db.md)なので、持続 N F目を重ねたら N − 1 を足す。
// ★計算上の値。多段技(値は最後のヒット)・持続のどこで当てても有利が変わらない技・飛び道具の距離による差は考えない
//   (開発者決定 2026-10-25。画面の「注意と対策」に書く)。
import type { Move } from "./data";
import type { Item } from "./engineTypes";
import type { MovesByCode } from "./notation";

/** 有利を出さない区分(投げは重ねる打撃ではない)。 */
const NO_ADVANTAGE_CATEGORY: Move["category"] = "throw";

/** 特殊技のうちジャンプ攻撃として扱う code の接頭辞(M54-04＝C・ヴァイパーの high_jumping_*)。 */
export const JUMP_ATTACK_UNIQUE_PREFIX = "high_jumping_";

/**
 * ジャンプ攻撃か(M54-04)。通常技の空中の技(category=normal・isAerial)と、特殊技の high_jumping_*。
 * ★engine の isJumpAttack(internal/service/setplay)と同じ規則。target_combo は含めない。
 */
export function isJumpAttackMove(move: Pick<Move, "category" | "isAerial" | "code">): boolean {
  if (move.category === "normal") return move.isAerial;
  if (move.category === "unique") return move.code.startsWith(JUMP_ATTACK_UNIQUE_PREFIX);
  return false;
}

/**
 * 重ねたときの有利。null は「データに値が無い」(ヒットでダウンする技のヒット側など)。
 * jumpAttack が true の行は数字を出さず「有利（ジャンプ攻撃）」と出す(M54-04＝ジャンプ攻撃は有利を取れる前提。値は空)。
 */
export interface MeatyAdvantage {
  block: number | null;
  hit: number | null;
  jumpAttack?: boolean;
}

/** 重ねる提案(mode=meaty)の当てる技の、持続 N F目を重ねたときの有利。出せない行は null。当てる技がジャンプ攻撃なら値を見ずに { jumpAttack: true }(M54-04)。 */
export function meatyAdvantage(item: Pick<Item, "mode" | "n" | "steps">, moves: MovesByCode): MeatyAdvantage | null {
  if (item.mode !== "meaty") return null;
  const target = item.steps.find((s) => s.role === "target");
  const move = target == null ? undefined : moves.get(target.code);
  if (move == null || move.category === NO_ADVANTAGE_CATEGORY) return null;
  if (isJumpAttackMove(move)) return { block: null, hit: null, jumpAttack: true };
  if (move.onBlock == null && move.onHit == null) return null;
  const shift = item.n - 1;
  return {
    block: move.onBlock == null ? null : move.onBlock + shift,
    hit: move.onHit == null ? null : move.onHit + shift,
  };
}

/** 有利の表示(+3・-2・±0。値が無ければ —)。 */
export function formatAdvantage(v: number | null): string {
  if (v == null) return "—";
  if (v === 0) return "±0";
  return v > 0 ? `+${v}` : `${v}`;
}
