// The official providers, read from providers/*.toml at build time, so a new
// file in that folder shows up on the Providers page without code changes.
import fs from "node:fs";
import path from "node:path";
import { github } from "./i18n";

const dir = path.resolve(process.cwd(), "..", "providers");
const order = ["vibetoken", "routerbase", "grsai", "laozhang"];

export type ProviderInfo = {
  slug: string;
  title: string;
  baseUrl: string;
  keyUrl?: string;
  extends?: string;
  hosts: string[];
  file: string;
};

// The value of `key = "..."` in one TOML section ("" is the top level).
function value(sections: Map<string, string>, section: string, key: string): string | undefined {
  return sections.get(section)?.match(new RegExp(`^${key}\\s*=\\s*"([^"]*)"`, "m"))?.[1];
}

function parse(slug: string, text: string): ProviderInfo {
  // split() with a capture group returns [top, name1, body1, name2, body2, ...].
  const parts = text.split(/^\[([^\]\n]+)\]\s*$/m);
  const sections = new Map<string, string>([["", parts[0]]]);
  for (let i = 1; i < parts.length; i += 2) sections.set(parts[i].trim(), parts[i + 1]);
  const hosts = [...(sections.get("hosts") ?? "").matchAll(/^([\w-]+)\s*=/gm)].map((m) => m[1]);
  return {
    slug,
    title: value(sections, "", "title") ?? slug,
    baseUrl: value(sections, "", "base_url") ?? "",
    keyUrl: value(sections, "auth", "key_url"),
    extends: value(sections, "", "extends"),
    hosts,
    file: `${github}/blob/main/providers/${slug}.toml`,
  };
}

export function officialProviders(): ProviderInfo[] {
  const rank = (s: string) => (order.includes(s) ? order.indexOf(s) : order.length);
  return fs
    .readdirSync(dir)
    .filter((f) => f.endsWith(".toml"))
    .map((f) => f.replace(/\.toml$/, ""))
    .sort((a, b) => rank(a) - rank(b) || a.localeCompare(b))
    .map((slug) => parse(slug, fs.readFileSync(path.join(dir, `${slug}.toml`), "utf8")));
}
