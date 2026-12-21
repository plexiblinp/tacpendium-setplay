import { describe, expect, it } from "vitest";

import { defaultConditions } from "./conditions";
import { KA_MAX_LOCAL } from "./constants";
import { formFromConditions, initialForm, resolveSafeJumpKind, validateForm, type FormState } from "./formState";

const base = (): FormState => ({ ...formFromConditions(defaultConditions("ryu", 40)) });

const SJ = { f5: 42, f6: 41, true: 43 };

describe("validateForm", () => {
  it("モードが使わない欄は誤っていても見ない(4 つのモードそれぞれ)", () => {
    const broken = { ...base(), nMinText: "x", nMaxText: "x", gMinText: "x", gMaxText: "x", remainText: "x" };
    expect(validateForm(broken).errors).toEqual(["nMinInvalid", "nMaxInvalid"]);
    expect(validateForm({ ...broken, mode: "gap" }).errors).toEqual(["gapRangeInvalid"]);
    expect(validateForm({ ...broken, mode: "filler" }).errors).toEqual(["fillerRemainRequired"]);
    expect(validateForm({ ...broken, mode: "safe_jump" }, undefined, SJ).errors).toEqual([]);
  });
  it("隙間は片方だけ読めなくても範囲の誤り(最大 < 最小は両方読めたときだけ)", () => {
    expect(validateForm({ ...base(), mode: "gap", gMinText: "5", gMaxText: "" }).errors).toEqual(["gapRangeInvalid"]);
    expect(validateForm({ ...base(), mode: "gap", gMinText: "", gMaxText: "4" }).errors).toEqual(["gapRangeInvalid"]);
  });
  it("既定の欄はそのまま条件になる", () => {
    expect(validateForm(base())).toEqual({ conditions: defaultConditions("ryu", 40), errors: [] });
  });
  it("最初の欄はキャラ・KA が無いので押せない", () => {
    expect(validateForm(initialForm()).errors).toEqual(["characterRequired", "kaInvalid"]);
  });
  it("KA は 0〜100 の整数", () => {
    for (const k of ["-1", "101", "4.5", "", "abc"]) expect(validateForm({ ...base(), kaText: k }).errors).toEqual(["kaInvalid"]);
    expect(validateForm({ ...base(), kaText: "0" }).conditions?.ka).toBe(0);
    expect(validateForm({ ...base(), kaText: "100" }).conditions?.ka).toBe(100);
  });
  it("ローカル版は KA の上限を外す(エンジンの受ける最大まで)", () => {
    expect(validateForm({ ...base(), kaText: "101" }, KA_MAX_LOCAL).conditions?.ka).toBe(101);
    expect(validateForm({ ...base(), kaText: String(KA_MAX_LOCAL) }, KA_MAX_LOCAL).conditions?.ka).toBe(KA_MAX_LOCAL);
    expect(validateForm({ ...base(), kaText: String(KA_MAX_LOCAL + 1) }, KA_MAX_LOCAL).errors).toEqual(["kaInvalid"]);
    expect(validateForm({ ...base(), kaText: "-1" }, KA_MAX_LOCAL).errors).toEqual(["kaInvalid"]);
    expect(validateForm({ ...base(), mode: "safe_jump", kaText: "150" }, KA_MAX_LOCAL, SJ).conditions?.ka).toBe(150);
    expect(validateForm({ ...base(), mode: "safe_jump", kaText: "150" }, undefined, SJ).conditions).toBeNull();
  });
  it("いまのモードの欄だけを検査する", () => {
    const f = { ...base(), gMinText: "x", remainText: "" };
    expect(validateForm(f).errors).toEqual([]);
    expect(validateForm({ ...f, mode: "gap" }).errors).toEqual(["gapRangeInvalid"]);
    expect(validateForm({ ...f, mode: "filler" }).errors).toEqual(["fillerRemainRequired"]);
  });
  it("最大 < 最小は押せない(重ねる: 空欄の最大は上限なし)", () => {
    expect(validateForm({ ...base(), nMinText: "3", nMaxText: "2" }).errors).toEqual(["nMaxBelowMin"]);
    expect(validateForm({ ...base(), nMinText: "3", nMaxText: "" }).conditions?.nMax).toBe(0);
    expect(validateForm({ ...base(), mode: "gap", gMinText: "5", gMaxText: "4" }).errors).toEqual(["gapMaxBelowMin"]);
  });
  it("種別が 0 個なら押せない(特定の技を選んでいるとき・有利調整では問わない)", () => {
    const f = { ...base(), targetTypes: [] };
    expect(validateForm(f).errors).toEqual(["targetTypesRequired"]);
    expect(validateForm({ ...f, targetMove: "hadoken_light" }).errors).toEqual([]);
    expect(validateForm({ ...f, mode: "filler" }).errors).toEqual([]);
  });
  it("有利調整では特定の技を渡さない", () => {
    expect(validateForm({ ...base(), mode: "filler", targetMove: "hadoken_light" }).conditions?.targetMove).toBeNull();
  });
});

describe("安全飛びのモード(公開版 0.5.0 ＝本家 M54-01)", () => {
  it("有利調整を remain = そのキャラの値で、種類つきで出す(欄の remain ・技は使わない)", () => {
    const r = validateForm({ ...base(), mode: "safe_jump", safeJumpKind: "f6", remainText: "", targetMove: "hadoken_light" }, undefined, SJ);
    expect(r).toEqual({ conditions: expect.objectContaining({ mode: "filler", remain: 41, safeJump: "f6", targetMove: null }), errors: [] });
  });
  it("種類を選んでいなければ値のある最初の種類(5F)", () => {
    expect(validateForm({ ...base(), mode: "safe_jump" }, undefined, SJ).conditions).toMatchObject({ remain: 42, safeJump: "f5" });
    expect(resolveSafeJumpKind(null, SJ)).toBe("f5");
    expect(resolveSafeJumpKind("true", SJ)).toBe("true");
  });
  it("値の無いキャラは押せない(safeJumpUnavailable)", () => {
    expect(validateForm({ ...base(), mode: "safe_jump" }).errors).toEqual(["safeJumpUnavailable"]);
    expect(resolveSafeJumpKind("f5", null)).toBeNull();
  });
  it("種別が 0 個でも押せる(当てる技を持たない)", () => {
    expect(validateForm({ ...base(), mode: "safe_jump", targetTypes: [] }, undefined, SJ).errors).toEqual([]);
  });
  it("KA が誤りなら出さない", () => {
    expect(validateForm({ ...base(), mode: "safe_jump", kaText: "" }, undefined, SJ).conditions).toBeNull();
  });
  it("条件 → 欄 → 条件で、安全飛びのモードと種類が保たれる", () => {
    const c = validateForm({ ...base(), mode: "safe_jump", safeJumpKind: "true" }, undefined, SJ).conditions;
    expect(c).not.toBeNull();
    const f = formFromConditions(c!);
    expect(f).toMatchObject({ mode: "safe_jump", safeJumpKind: "true" });
    expect(validateForm(f, undefined, SJ).conditions).toEqual(c);
  });
});
