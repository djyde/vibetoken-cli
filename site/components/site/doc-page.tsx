import { Fragment } from "react";
import { ArrowLeft, ArrowRight, ArrowUp } from "lucide-react";
import { Breadcrumb } from "@/components/arc/breadcrumb/breadcrumb";
import { type Group, docHref, docNav, getDoc } from "@/lib/docs";
import { type Lang, langs } from "@/lib/i18n";
import { htmlToText } from "@/lib/seo";
import { Footer, Header } from "./chrome";
import styles from "./docs.module.css";

export function DocPage({ lang, slug }: { lang: Lang; slug: string }) {
  const l = langs[lang];
  const nav = docNav(lang);
  const doc = getDoc(lang, slug);
  const i = nav.findIndex((p) => p.slug === slug);
  const prev = nav[i - 1];
  const next = nav[i + 1];
  const href = (s: string) => docHref(lang, s);
  // The docs home lists the guides and commands as cards, as asc's docs do.
  const cardGroups: Group[] = slug ? [] : ["guides", "commands"];
  return (
    <>
      <Header lang={lang} current={nav[i]?.group === "plugins" ? "plugins" : "docs"} otherHref={docHref(l.other, slug)} />
      <div className={styles.layout}>
        <aside className={styles.sidebar}>
          <nav aria-label={l.docs.title}>
            {nav.map((p, j) => (
              <Fragment key={p.slug}>
                {p.group !== nav[j - 1]?.group && <p className={styles.sideGroup}>{l.docs.groups[p.group]}</p>}
                <a href={href(p.slug)} className={styles.sideLink} aria-current={p.slug === slug ? "page" : undefined}>
                  {p.title}
                </a>
              </Fragment>
            ))}
          </nav>
        </aside>

        <main className={styles.main}>
          {slug && <Breadcrumb items={[{ label: l.docs.title, href: href("") }, { label: doc.title }]} />}
          <h1 className={styles.title}>{doc.title}</h1>
          {doc.lead && <p className={styles.lead} dangerouslySetInnerHTML={{ __html: doc.lead }} />}
          <article className={styles.prose} dangerouslySetInnerHTML={{ __html: doc.html }} />
          {cardGroups.map((g) => (
            <section key={g} className={styles.cardGroup}>
              <h2 className={styles.cardGroupTitle}>{l.docs.groups[g]}</h2>
              <div className={styles.cards}>
                {nav
                  .filter((p) => p.group === g)
                  .map((p) => {
                    const lead = getDoc(lang, p.slug).lead;
                    return (
                      <a key={p.slug} href={href(p.slug)} className={styles.card}>
                        <span className={styles.cardTitle}>{p.title}</span>
                        {lead && <span className={styles.cardBody}>{htmlToText(lead)}</span>}
                      </a>
                    );
                  })}
              </div>
            </section>
          ))}
          <nav className={styles.pager}>
            {prev ? (
              <a href={href(prev.slug)} className={styles.pagerLink}>
                <span>
                  <ArrowLeft size={14} strokeWidth={1.75} aria-hidden="true" /> {l.docs.previous}
                </span>
                {prev.title}
              </a>
            ) : (
              <span />
            )}
            {next && (
              <a href={href(next.slug)} className={`${styles.pagerLink} ${styles.pagerNext}`}>
                <span>
                  {l.docs.next} <ArrowRight size={14} strokeWidth={1.75} aria-hidden="true" />
                </span>
                {next.title}
              </a>
            )}
          </nav>
        </main>

        <aside className={styles.toc}>
          {doc.toc.length > 0 && (
            <nav aria-label={l.docs.onThisPage}>
              <p className={styles.tocTitle}>{l.docs.onThisPage}</p>
              {doc.toc.map((h) => (
                <a key={h.id} href={`#${h.id}`} className={styles.tocLink}>
                  {h.title}
                </a>
              ))}
              <a href="#" className={styles.top}>
                {l.docs.backToTop} <ArrowUp size={12} strokeWidth={1.75} aria-hidden="true" />
              </a>
            </nav>
          )}
        </aside>
      </div>
      <Footer lang={lang} />
    </>
  );
}
