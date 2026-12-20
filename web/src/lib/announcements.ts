// 告知(開発者の要望 2026-12-17)。ページの最上部に出す短いお知らせ。告知が無いときは何も出さない。
// 文は全ロケールの `announcement.items.<key>`(AGENTS §8-9)。足し方・消し方は docs/maintenance.md「告知」。
// ★サイトだけに出す(ローカル版は作り直すまで更新されず、古い告知が残るため)。`until` を過ぎたら自動で消える。

export interface Announcement {
  /** 文言のキー(`announcement.items.<key>`)。 */
  key: string;
  /** 出す最後の日(日本時間、YYYY-MM-DD。この日まで出す)。 */
  until: string;
}

export const ANNOUNCEMENTS: readonly Announcement[] = [{ key: "update20261217Done", until: "2026-12-27" }];

/** 日本時間(UTC+9)の今日(YYYY-MM-DD)。 */
export const JST_OFFSET_MS = 9 * 60 * 60 * 1000;
export function todayJst(now: Date = new Date()): string {
  return new Date(now.getTime() + JST_OFFSET_MS).toISOString().slice(0, 10);
}

/** 期限内のものだけ、書いた順に返す。 */
export function activeAnnouncements(entries: readonly Announcement[], today: string): Announcement[] {
  return entries.filter((e) => today <= e.until);
}
