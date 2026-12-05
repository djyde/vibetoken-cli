// Shiki highlighting for code in the docs, done at build time. Colors come out
// as CSS variables for both themes; prose.module.css picks one by theme.
import { createHighlighter } from "shiki";

const themes = { light: "github-light", dark: "github-dark" };
const langs = ["shellscript", "powershell", "json", "toml", "markdown"];
const highlighter = await createHighlighter({ themes: Object.values(themes), langs });

const esc = (s: string) => s.replace(/&/g, "&amp;").replace(/</g, "&lt;").replace(/>/g, "&gt;");

// Returns only the highlighted lines, for a <pre> the page already has.
export function highlightLines(code: string, lang: string): string {
  if (lang === "console") return consoleLines(code);
  if (lang === "sh" || lang === "bash") lang = "shellscript";
  if (!langs.includes(lang)) return code.split("\n").map((l) => `<span class="line">${esc(l)}</span>`).join("\n");
  return highlighter.codeToHtml(code, { lang, themes, defaultColor: false }).match(/<code>([\s\S]*)<\/code>/)![1];
}

// Returns a <pre class="shiki"><code>…</code></pre> for code in lang.
export function highlight(code: string, lang: string): string {
  return `<pre class="shiki"><code>${highlightLines(code, lang)}</code></pre>`;
}

// A terminal session: commands after "$ " are highlighted as shell, and their
// output is dimmed.
function consoleLines(code: string): string {
  return code
    .split("\n")
    .map((line) =>
      line.startsWith("$ ")
        ? `<span class="line"><span data-prompt>$ </span>${highlightLines(line.slice(2), "shellscript").replace(/^<span class="line">|<\/span>$/g, "")}</span>`
        : `<span class="line" data-output>${esc(line)}</span>`,
    )
    .join("\n");
}
