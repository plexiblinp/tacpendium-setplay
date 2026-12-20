// 条件の欄(未適用)。数値の欄は文字列のまま持つ(本家 M47-04 追補②: 数値で持つと空にした瞬間に最小値へ戻る)。
// 「提案を出す」で validateForm を通った条件だけを計算に渡す。
import {
  FILLER_REMAIN_MIN,
  GAP_G_MAX,
  GAP_G_MIN,
  KA_MAX_SITE,
  KA_MIN,
  N_MIN_LOWER,
} from "./constants";
import {
  defaultConditions,
  engineModeOf,
  isFillerOnly,
  parseIntInRange,
  SAFE_JUMP_KINDS,
  SAFE_JUMP_MODE,
  uiModeOf,
  type Conditions,
  type SafeJumpKind,
  type Sort,
  type TargetType,
  type UiMode,
} from "./conditions";
import type { SafeJump } from "./data";

export interface FormState {
  character: string;
  kaText: string;
  /** 画面のモード(安全飛びを含む 4 つ)。 */
  mode: UiMode;
  /** 安全飛びのモードで選んだ種類。null は既定(値のある最初の種類 5F → 6F → 真)。 */
  safeJumpKind: SafeJumpKind | null;
  nMinText: string;
  nMaxText: string;
  gMinText: string;
  gMaxText: string;
  remainText: string;
  targetTypes: TargetType[];
  includeZeroDamage: boolean;
  targetMove: string | null;
  sort: Sort;
  approachOnly: boolean;
  blockSafeOnly: boolean;
  chainCancelOnly: boolean;
}

/** 欄の誤り(i18n のキーの末尾に当たる名前)。 */
export type FormError =
  | "characterRequired"
  | "kaInvalid"
  | "nMinInvalid"
  | "nMaxInvalid"
  | "nMaxBelowMin"
  | "gapRangeInvalid"
  | "gapMaxBelowMin"
  | "fillerRemainRequired"
  | "targetTypesRequired"
  | "safeJumpUnavailable";

export function formFromConditions(c: Conditions): FormState {
  return {
    character: c.character,
    kaText: String(c.ka),
    mode: uiModeOf(c),
    safeJumpKind: c.safeJump,
    nMinText: String(c.nMin),
    nMaxText: c.nMax > 0 ? String(c.nMax) : "",
    gMinText: String(c.gMin),
    gMaxText: String(c.gMax),
    remainText: String(c.remain),
    targetTypes: [...c.targetTypes],
    includeZeroDamage: c.includeZeroDamage,
    targetMove: c.targetMove,
    sort: c.sort,
    approachOnly: c.approachOnly,
    blockSafeOnly: c.blockSafeOnly,
    chainCancelOnly: c.chainCancelOnly,
  };
}

/** 最初の欄(キャラ未選択・KA は空)。 */
export function initialForm(): FormState {
  return { ...formFromConditions(defaultConditions("", KA_MIN)), kaText: "" };
}

export interface Validated {
  /** 誤りが無ければ計算に渡す条件。 */
  conditions: Conditions | null;
  errors: FormError[];
}

/** 数の欄を読んだ値(読めなければ null)と、安全飛びのモードで使う種類。 */
interface ParsedFields {
  nMin: number | null;
  nMax: number | null;
  gMin: number | null;
  gMax: number | null;
  remain: number | null;
  /** 安全飛びのモードのときだけ。値の無いキャラでは null。 */
  safeJumpKind: SafeJumpKind | null;
}

function parseFields(f: FormState, safeJump: SafeJump | null): ParsedFields {
  return {
    nMin: parseIntInRange(f.nMinText, N_MIN_LOWER),
    // 空欄は 0(= 上限なし)。
    nMax: f.nMaxText.trim() === "" ? 0 : parseIntInRange(f.nMaxText, 0),
    gMin: parseIntInRange(f.gMinText, GAP_G_MIN, GAP_G_MAX),
    gMax: parseIntInRange(f.gMaxText, GAP_G_MIN, GAP_G_MAX),
    remain: parseIntInRange(f.remainText, FILLER_REMAIN_MIN),
    safeJumpKind: f.mode === SAFE_JUMP_MODE ? resolveSafeJumpKind(f.safeJumpKind, safeJump) : null,
  };
}

/** モードごとの欄の検査。そのモードが使う欄だけを見る(使わない欄が誤っていても押せる。本家と同じ)。 */
const MODE_FIELD_CHECKS: Record<UiMode, (p: ParsedFields) => FormError[]> = {
  meaty: ({ nMin, nMax }) => {
    const e: FormError[] = [];
    if (nMin == null) e.push("nMinInvalid");
    if (nMax == null) e.push("nMaxInvalid");
    // 最小 > 最大は受理帯が空になり必ず 0 件のため押せなくする(本家 M47-04 追補④)。
    if (nMin != null && nMax != null && nMax > 0 && nMax < nMin) e.push("nMaxBelowMin");
    return e;
  },
  gap: ({ gMin, gMax }) => {
    if (gMin == null || gMax == null) return ["gapRangeInvalid"];
    return gMax < gMin ? ["gapMaxBelowMin"] : [];
  },
  filler: ({ remain }) => (remain == null ? ["fillerRemainRequired"] : []),
  [SAFE_JUMP_MODE]: ({ safeJumpKind }) => (safeJumpKind == null ? ["safeJumpUnavailable"] : []),
};

/**
 * 欄を検査して条件にする。いまのモードが使う欄だけを検査する(MODE_FIELD_CHECKS)。
 * 使わない欄の値は既定値で埋める(エンジンには送らない＝toEngineQuery)。
 * 安全飛びのモードは、有利調整(filler)を remain ＝そのキャラの値(safeJump の表)で出す(本家と同じ計算)。
 * 表が無いキャラ(値が未登録)では押せない(safeJumpUnavailable)。
 * kaMax は KA の上限(既定はサイトの 100。ローカル版は呼び出し側が kaMaxFor("local") を渡す。既定を残す理由は conditions.ts の parseSearch と同じ)。
 */
export function validateForm(f: FormState, kaMax: number = KA_MAX_SITE, safeJump: SafeJump | null = null): Validated {
  const errors: FormError[] = [];
  if (f.character === "") errors.push("characterRequired");
  const ka = parseIntInRange(f.kaText, KA_MIN, kaMax);
  if (ka == null) errors.push("kaInvalid");
  const p = parseFields(f, safeJump);
  errors.push(...MODE_FIELD_CHECKS[f.mode](p));
  // 繋ぎだけの計算(有利調整・安全飛び)は当てる技を持たない。
  const fillerOnly = isFillerOnly(f.mode);
  // ★単体版の変更: 種別が 0 個だと本家のクエリは target_types が空になり、エンジンが既定の種別に戻す
  //   (押した条件と違う結果が出る)。特定の技を選んでいないときは押せなくする(S5 報告)。
  if (!fillerOnly && f.targetMove == null && f.targetTypes.length === 0) {
    errors.push("targetTypesRequired");
  }

  if (errors.length > 0 || ka == null) return { conditions: null, errors };
  const d = defaultConditions(f.character, KA_MIN);
  return {
    conditions: {
      character: f.character,
      ka,
      mode: engineModeOf(f.mode),
      nMin: p.nMin ?? d.nMin,
      nMax: p.nMax ?? d.nMax,
      gMin: p.gMin ?? d.gMin,
      gMax: p.gMax ?? d.gMax,
      remain: remainFor(p, safeJump) ?? d.remain,
      safeJump: p.safeJumpKind,
      targetTypes: [...f.targetTypes],
      includeZeroDamage: f.includeZeroDamage,
      targetMove: fillerOnly ? null : f.targetMove,
      sort: f.sort,
      approachOnly: f.approachOnly,
      blockSafeOnly: f.blockSafeOnly,
      chainCancelOnly: f.chainCancelOnly,
    },
    errors,
  };
}

/** 計算に渡す remain: 安全飛びならそのキャラの値、それ以外は欄の値(読めなければ null)。 */
function remainFor(p: ParsedFields, safeJump: SafeJump | null): number | null {
  if (p.safeJumpKind != null && safeJump != null) return safeJump[p.safeJumpKind];
  return p.remain;
}

/** 安全飛びの種類を決める: 選んだ種類に値があればそれ、無ければ値のある最初の種類(5F → 6F → 真)。表が無ければ null。 */
export function resolveSafeJumpKind(pick: SafeJumpKind | null, table: SafeJump | null | undefined): SafeJumpKind | null {
  if (table == null) return null;
  if (pick != null && table[pick] != null) return pick;
  return SAFE_JUMP_KINDS.find((k) => table[k] != null) ?? null;
}
