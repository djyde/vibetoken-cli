import { ArrowUpRight } from "lucide-react";
import { CodeBlock } from "@/components/arc/code-block/code-block";
import { CopyButton } from "@/components/arc/copy-button/copy-button";
import { highlightLines } from "@/lib/highlight";
import { type Lang, langs, pluginCode } from "@/lib/i18n";
import { officialProviders } from "@/lib/providers";
import { Footer, Header } from "./chrome";
import home from "./home.module.css";
import styles from "./providers-page.module.css";

export function ProvidersPage({ lang }: { lang: Lang }) {
  const l = langs[lang];
  const c = l.providersPage;
  const providers = officialProviders();
  const titles = new Map(providers.map((p) => [p.slug, p.title]));
  return (
    <>
      <Header lang={lang} current="plugins" otherHref={`${langs[l.other].home}providers/`} />
      <main>
        <section className={home.section}>
          <div className={home.sectionHead}>
            <h1 className={styles.h1}>{c.title}</h1>
            <p className={home.lead}>{c.description}</p>
          </div>
          <div className={styles.list}>
            {providers.map((p) => {
              const d = c.details[p.slug];
              const cmd = `imgplug provider add ${p.slug}`;
              return (
                <article key={p.slug} id={p.slug} className={styles.provider}>
                  <div className={styles.info}>
                    <div className={styles.titleRow}>
                      <h2 className={styles.h2}>{p.title}</h2>
                      {d?.kinds.map((k) => (
                        <span key={k} className={styles.kind}>
                          {c.kindLabels[k as keyof typeof c.kindLabels] ?? k}
                        </span>
                      ))}
                    </div>
                    {d && <p className={styles.body}>{d.body}</p>}
                    <dl className={styles.meta}>
                      <dt>API</dt>
                      <dd>
                        <code>{p.baseUrl}</code>
                      </dd>
                      {p.hosts.length > 0 && (
                        <>
                          <dt>{c.hosts}</dt>
                          <dd>{p.hosts.join(", ")}</dd>
                        </>
                      )}
                      {p.extends && (
                        <>
                          <dt>{c.extends}</dt>
                          <dd>
                            <a href={`#${p.extends}`}>{titles.get(p.extends) ?? p.extends}</a>
                          </dd>
                        </>
                      )}
                    </dl>
                    <div className={styles.links}>
                      {d?.website && (
                        <a href={d.website} target="_blank" rel="noopener">
                          {c.website} <ArrowUpRight size={13} strokeWidth={1.75} aria-hidden="true" />
                        </a>
                      )}
                      {p.keyUrl && (
                        <a href={p.keyUrl} target="_blank" rel="noopener">
                          {c.key} <ArrowUpRight size={13} strokeWidth={1.75} aria-hidden="true" />
                        </a>
                      )}
                      <a href={p.file} target="_blank" rel="noopener">
                        {c.file} <ArrowUpRight size={13} strokeWidth={1.75} aria-hidden="true" />
                      </a>
                    </div>
                  </div>
                  <div className={styles.install}>
                    <span className={styles.installLabel}>{c.install}</span>
                    <div className={styles.cmd}>
                      <code>{cmd}</code>
                      <CopyButton value={cmd} label={c.install} iconOnly variant="plain" />
                    </div>
                  </div>
                </article>
              );
            })}
          </div>
        </section>

        <section className={home.section} id="write" aria-labelledby="write-title">
          <div className={home.split}>
            <div className={home.sectionHead}>
              <h2 id="write-title" className={home.h2}>
                {c.write.title}
              </h2>
              <p className={home.lead}>{c.write.description}</p>
              <ol className={styles.steps}>
                {c.write.steps.map((s) => (
                  <li key={s.title}>
                    <strong>{s.title}</strong>
                    <span>{s.body}</span>
                  </li>
                ))}
              </ol>
              <div className={home.links}>
                <a className={home.textLink} href={`${l.docsBase}writing-providers/`}>
                  {c.write.guide} <span aria-hidden="true">→</span>
                </a>
                <a className={home.textLink} href={`${l.docsBase}provider-reference/`}>
                  {c.write.reference} <span aria-hidden="true">→</span>
                </a>
                <a className={home.textLink} href={`${l.docsBase}writing-providers/#${c.write.shareAnchor}`}>
                  {c.write.share} <span aria-hidden="true">→</span>
                </a>
              </div>
            </div>
            <CodeBlock code={pluginCode} html={highlightLines(pluginCode, "toml")} filename="grsai.toml" language="toml" maxLines={18} />
          </div>
        </section>
      </main>
      <Footer lang={lang} />
    </>
  );
}

