import { describe, expect, it } from "vitest";

import { ANNOUNCEMENTS, activeAnnouncements, todayJst } from "./announcements";
import { LANGS, RESOURCES } from "./i18n";

type Res = { announcement: { label: string; items: Record<string, string> } };

describe("告知", () => {
  it("期限は YYYY-MM-DD・キーは重ならない・全ロケールに文がある", () => {
    expect(new Set(ANNOUNCEMENTS.map((e) => e.key)).size).toBe(ANNOUNCEMENTS.length);
    for (const e of ANNOUNCEMENTS) {
      expect(e.until).toMatch(/^\d{4}-\d{2}-\d{2}$/);
      expect(Number.isNaN(Date.parse(`${e.until}T00:00:00Z`)), e.until).toBe(false);
      for (const l of LANGS) {
        expect((RESOURCES[l] as unknown as Res).announcement.items[e.key], `${l} ${e.key}`).toBeTruthy();
      }
    }
  });
  it("ロケールの文は ANNOUNCEMENTS のキーと過不足なく一致する(消し忘れ・足し忘れ)", () => {
    for (const l of LANGS) {
      expect(Object.keys((RESOURCES[l] as unknown as Res).announcement.items).sort(), l).toEqual(
        ANNOUNCEMENTS.map((e) => e.key).sort(),
      );
    }
  });
  it("期限の日までは出し、翌日から出さない。空なら出さない", () => {
    const entries = [
      { key: "a", until: "2026-12-21" },
      { key: "b", until: "2026-12-19" },
    ];
    expect(activeAnnouncements(entries, "2026-12-19").map((e) => e.key)).toEqual(["a", "b"]);
    expect(activeAnnouncements(entries, "2026-12-21").map((e) => e.key)).toEqual(["a"]);
    expect(activeAnnouncements(entries, "2026-12-22")).toEqual([]);
    expect(activeAnnouncements([], "2026-12-19")).toEqual([]);
  });
  it("今日は日本時間で数える(UTC 15:00 で日付が変わる)", () => {
    expect(todayJst(new Date("2026-12-21T14:59:59Z"))).toBe("2026-12-21");
    expect(todayJst(new Date("2026-12-21T15:00:00Z"))).toBe("2026-12-22");
  });
});
