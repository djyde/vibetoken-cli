import { SiteFooter } from "@/components/arc/blocks/site-footer/site-footer";
import { SiteHeader } from "@/components/arc/blocks/site-header/site-header";
import { type Lang, github, langs } from "@/lib/i18n";

// The site mark: a terminal prompt, same as the favicon.
function Mark() {
  return (
    <svg width="22" height="22" viewBox="0 0 32 32" aria-hidden="true">
      <rect width="32" height="32" rx="8" fill="currentColor" />
      <path d="M9 11l5 5-5 5M16 22h7" stroke="var(--background)" strokeWidth="2.4" fill="none" strokeLinecap="round" strokeLinejoin="round" />
    </svg>
  );
}

// `otherHref` is this page in the other language.
export function Header({ lang, current, otherHref }: { lang: Lang; current?: "docs" | "plugins"; otherHref: string }) {
  const l = langs[lang];
  return (
    <SiteHeader
      variant="simple"
      brand={{ name: "imgplug", href: l.home, mark: <Mark /> }}
      items={[
        { value: "docs", label: l.nav.docs, href: l.docsBase },
        { value: "plugins", label: l.nav.plugins, href: `${l.home}providers/` },
        { value: "github", label: l.nav.github, href: github },
      ]}
      current={current}
      secondaryAction={{ label: l.otherLabel, href: otherHref }}
      primaryAction={{ label: l.nav.install, href: `${l.home}#install` }}
    />
  );
}

export function Footer({ lang }: { lang: Lang }) {
  const l = langs[lang];
  const f = l.footer;
  const doc = (slug: string) => `${l.docsBase}${slug}/`;
  return (
    <SiteFooter
      variant="columns"
      brand={{ name: "imgplug", href: l.home, mark: <Mark /> }}
      tagline={f.tagline}
      columns={[
        {
          title: f.product,
          links: [
            { label: f.links.install, href: `${l.home}#install` },
            { label: f.links.providers, href: `${l.home}providers/` },
            { label: f.links.llms, href: "/llms.txt" },
          ],
        },
        {
          title: f.docs,
          links: [
            { label: f.links.quickstart, href: doc("quickstart") },
            { label: f.links.commands, href: doc("commands") },
            { label: f.links.agents, href: doc("ai-agents") },
            { label: f.links.troubleshooting, href: doc("troubleshooting") },
          ],
        },
        {
          title: f.community,
          links: [
            { label: f.links.writing, href: doc("writing-providers") },
            { label: f.links.reference, href: doc("provider-reference") },
            { label: f.links.issues, href: `${github}/issues`, external: true },
            { label: f.links.releases, href: `${github}/releases`, external: true },
          ],
        },
      ]}
      legal={[{ label: l.otherLabel, href: langs[l.other].home }]}
      socials={[{ label: "GitHub", href: github, external: true }]}
      newsletter={null}
      status={null}
      year={2026}
    />
  );
}
