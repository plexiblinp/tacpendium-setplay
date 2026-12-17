// 告知(開発者の要望 2026-12-17)。期限内の告知があるときだけ、ページの最上部に枠付きで出す。
import { useTranslation } from "react-i18next";

import { ANNOUNCEMENTS, activeAnnouncements, todayJst } from "../lib/announcements";

export function Announcements() {
  const { t } = useTranslation();
  const active = activeAnnouncements(ANNOUNCEMENTS, todayJst());
  if (active.length === 0) return null;
  return (
    <section className="announcement" role="status" aria-label={t("announcement.label")} data-testid="announcement">
      {active.map((a) => (
        <p key={a.key} data-testid="announcement-item">
          {t(`announcement.items.${a.key}`)}
        </p>
      ))}
    </section>
  );
}
