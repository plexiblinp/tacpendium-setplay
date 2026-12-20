import { describe, expect, it } from "vitest";

import { formatAdvantage, isJumpAttackMove, meatyAdvantage } from "./advantage";
import type { Move } from "./data";
import type { Item } from "./engineTypes";
import { indexMoves } from "./notation";

const mv = (code: string, category: string, onHit: number | null, onBlock: number | null, isAerial = false): Move => ({
  code,
  category,
  damage: 300,
  onHit,
  onBlock,
  isAerial,
  notation: { nameJa: code, nameEn: code, srk: code, numeric: code },
});
const moves = indexMoves([
  mv("lp", "normal", 4, -1),
  mv("hp", "normal", 4, -2),
  mv("hado", "special", null, -6),
  mv("dp", "special", null, null),
  mv("throw", "throw", 20, null),
  // M54-04: ジャンプ攻撃(値は空)と、特殊技の is_aerial だけの技(ジャンプ攻撃でない)。
  mv("jumping_heavy_kick", "normal", null, null, true),
  mv("high_jumping_heavy_kick", "unique", null, null),
  mv("air_dive", "unique", null, null, true),
]);
const item = (target: string, n: number, mode: Item["mode"] = "meaty"): Pick<Item, "mode" | "n" | "steps"> => ({
  mode,
  n,
  steps: [
    { code: "lp", role: "filler", counted: true },
    { code: target, role: "target", counted: true },
  ],
});

describe("重ねたときの有利", () => {
  it("持続 1F 目はデータの値のまま", () => {
    expect(meatyAdvantage(item("hp", 1), moves)).toEqual({ block: -2, hit: 4 });
  });
  it("持続 N F目は N − 1 を足す", () => {
    expect(meatyAdvantage(item("hp", 3), moves)).toEqual({ block: 0, hit: 6 });
  });
  it("片方だけ値が無ければ、その側は null(ヒットでダウンする技など)", () => {
    expect(meatyAdvantage(item("hado", 4), moves)).toEqual({ block: -3, hit: null });
  });
  it("両方とも値が無い・投げ・当てる技が無い・知らない技は出さない", () => {
    expect(meatyAdvantage(item("dp", 2), moves)).toBeNull();
    expect(meatyAdvantage(item("throw", 1), moves)).toBeNull();
    expect(meatyAdvantage(item("nope", 1), moves)).toBeNull();
    expect(meatyAdvantage({ mode: "meaty", n: 1, steps: [{ code: "lp", role: "filler", counted: true }] }, moves)).toBeNull();
  });
  it("重ねない提案(gap・filler)には出さない", () => {
    expect(meatyAdvantage(item("hp", 3, "gap"), moves)).toBeNull();
    expect(meatyAdvantage(item("hp", 3, "filler"), moves)).toBeNull();
  });
  it("表示は符号つき、0 は ±0、値が無ければ —", () => {
    expect([3, -2, 0, null].map(formatAdvantage)).toEqual(["+3", "-2", "±0", "—"]);
  });
});

describe("ジャンプ攻撃の有利(M54-04)", () => {
  it("当てる技がジャンプ攻撃なら、値が空でも「有利（ジャンプ攻撃）」の印を返す", () => {
    expect(meatyAdvantage(item("jumping_heavy_kick", 1), moves)).toEqual({ block: null, hit: null, jumpAttack: true });
    expect(meatyAdvantage(item("high_jumping_heavy_kick", 1), moves)).toEqual({ block: null, hit: null, jumpAttack: true });
  });
  it("ジャンプ攻撃でない値の空の技は今までどおり出さない(特殊技の isAerial だけではジャンプ攻撃にしない)", () => {
    expect(meatyAdvantage(item("dp", 1), moves)).toBeNull();
    expect(meatyAdvantage(item("air_dive", 1), moves)).toBeNull();
  });
  it("重ねるモード以外では出さない", () => {
    expect(meatyAdvantage(item("jumping_heavy_kick", 1, "gap"), moves)).toBeNull();
  });
  it("isJumpAttackMove: 通常技の空中の技・特殊技の high_jumping_* だけ", () => {
    expect(isJumpAttackMove({ category: "normal", isAerial: true, code: "jumping_light_punch" })).toBe(true);
    expect(isJumpAttackMove({ category: "normal", isAerial: false, code: "standing_light_punch" })).toBe(false);
    expect(isJumpAttackMove({ category: "unique", isAerial: false, code: "high_jumping_light_punch" })).toBe(true);
    expect(isJumpAttackMove({ category: "target_combo", isAerial: true, code: "jumping_tc" })).toBe(false);
  });
});
