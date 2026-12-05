// Renders the repository's Markdown docs into site pages at build time, so
// docs/**/*.md stay the single source.
//
//   docs/index.md                 -> /docs/
//   docs/<page>.md                -> /docs/<page>/
//   docs/commands/<command>.md    -> /docs/commands/<command>/
//   docs/zh-CN/...                -> /zh/docs/...
import fs from "node:fs";
import path from "node:path";
import MarkdownIt from "markdown-it";
import anchor from "markdown-it-anchor";
import { highlight } from "./highlight";
import { type Lang, langs } from "./i18n";

const repo = path.resolve(process.cwd(), "..");
const github = "https://github.com/djyde/vibetoken-cli/blob/main/";

// Sidebar order, in groups. The file is docs/<file>.md, or docs/<slug>.md
// when file is not given. The home page has the empty slug and no group.
export type Group = "start" | "concepts" | "guides" | "plugins" | "commands" | "resources";
const pages: { slug: string; group?: Group; file?: string }[] = [
  { slug: "", file: "index" },
  { slug: "introduction", group: "start" },
  { slug: "installation", group: "start" },
  { slug: "authentication", group: "start" },
  { slug: "quickstart", group: "start" },
  { slug: "how-it-works", group: "concepts" },
  { slug: "models", group: "concepts" },
  { slug: "tasks", group: "concepts" },
  { slug: "output", group: "concepts" },
  { slug: "images", group: "guides" },
  { slug: "video", group: "guides" },
  { slug: "speech", group: "guides" },
  { slug: "ai-agents", group: "guides" },
  { slug: "ci", group: "guides" },
  { slug: "providers", group: "plugins" },
  { slug: "writing-providers", group: "plugins" },
  { slug: "provider-reference", group: "plugins" },
  { slug: "commands", group: "commands", file: "commands/overview" },
  ...["image", "video", "speech", "provider", "models", "task", "balance"].map((c) => ({ slug: `commands/${c}`, group: "commands" as Group })),
  { slug: "faq", group: "resources" },
  { slug: "troubleshooting", group: "resources" },
];

export const docSlugs = pages.map((p) => p.slug);
export const docHref = (lang: Lang, slug: string) => langs[lang].docsBase + (slug ? slug + "/" : "");
const docFile = (lang: Lang, p: (typeof pages)[number]) => path.join(repo, "docs", lang === "zh" ? "zh-CN" : "", (p.file ?? p.slug) + ".md");

const slugify = (s: string) =>
  s
    .trim()
    .toLowerCase()
    .replace(/[^\p{L}\p{N}]+/gu, "-")
    .replace(/^-|-$/g, "");

// Every source file, mapped to its URL, for link rewriting.
const urls = new Map<string, string>();
for (const p of pages) for (const lang of ["en", "zh"] as const) urls.set(docFile(lang, p), docHref(lang, p.slug));

const md = new MarkdownIt({
  html: false,
  linkify: true,
  highlight: (code, lang) => (lang ? highlight(code.replace(/\n$/, ""), lang) : ""),
}).use(anchor, { level: [2, 3], slugify });

// Resolve a relative .md link to its site URL, or to GitHub for files the site
// does not render. Absolute URLs, anchors, and root paths stay as they are.
function resolveLink(href: string, fromFile: string): string {
  if (/^[a-z]+:|^#|^\//i.test(href)) return href;
  const [file, hash] = href.split("#");
  const abs = path.resolve(path.dirname(fromFile), file);
  const url = urls.get(abs) ?? github + path.relative(repo, abs);
  return url + (hash ? "#" + hash : "");
}

type Rule = NonNullable<typeof md.renderer.rules.link_open>;
const renderLink: Rule = md.renderer.rules.link_open ?? ((t, i, o, _e, self) => self.renderToken(t, i, o));
const linkOpen: Rule = (tokens, i, opts, env, self) => {
  const href = tokens[i].attrGet("href") as string | null;
  if (href) tokens[i].attrSet("href", resolveLink(href, (env as { file: string }).file));
  return renderLink(tokens, i, opts, env, self);
};
md.renderer.rules.link_open = linkOpen;

function source(file: string): string {
  // The header has a language switch; drop the one at the top of each doc.
  return fs.readFileSync(file, "utf8").replace(/^\[(中文|English)\]\([^)]*\)\n+/m, "");
}

export type DocLink = { slug: string; title: string; group: Group };
export type Doc = { slug: string; title: string; lead?: string; html: string; toc: { id: string; title: string }[] };

const titleOf = (text: string) => text.match(/^# (.+)$/m)![1];

// The sidebar: every page but the home page.
export function docNav(lang: Lang): DocLink[] {
  return pages.flatMap((p) => (p.group ? [{ slug: p.slug, group: p.group, title: titleOf(source(docFile(lang, p))) }] : []));
}

// Every doc page in one language as a single Markdown file, in sidebar order,
// with relative links made absolute so it reads on its own (served as /llms.txt).
export function allDocsMarkdown(lang: Lang, site: string): string {
  return pages
    .map((p) => {
      const file = docFile(lang, p);
      const text = source(file).replace(/\]\(([^)\s]+)\)/g, (_, href: string) => {
        const url = resolveLink(href, file);
        return `](${url.startsWith("/") ? site + url : url})`;
      });
      return `<!-- ${site}${docHref(lang, p.slug)} -->\n${text.trim()}\n`;
    })
    .join("\n");
}

export function getDoc(lang: Lang, slug: string): Doc {
  const page = pages.find((p) => p.slug === slug);
  if (!page) throw new Error(`unknown doc ${slug}`);
  const file = docFile(lang, page);
  let text = source(file);
  // The page header renders the title and the first paragraph, as Arc docs do.
  const title = titleOf(text);
  text = text.replace(/^# .+\n+/m, "");
  const leadMatch = text.match(/^(?!#|```|[-*>|]|\d+\.)(.+(?:\n(?!\n).+)*)\n\n/);
  const env = { file };
  const lead = leadMatch ? md.renderInline(leadMatch[1], env) : undefined;
  if (leadMatch) text = text.slice(leadMatch[0].length);
  const html = md.render(text, env);
  const toc = [...html.matchAll(/<h2 id="([^"]+)"[^>]*>([\s\S]*?)<\/h2>/g)].map((m) => ({ id: m[1], title: m[2].replace(/<[^>]+>/g, "").replace(/&amp;/g, "&") }));
  return { slug, title, lead, html, toc };
}

