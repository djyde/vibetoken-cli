import type { MetadataRoute } from "next";
import { docSlugs } from "@/lib/docs";
import { site } from "@/lib/i18n";
import { localePath } from "@/lib/seo";

export const dynamic = "force-static";

// Every page in both languages, each listing the other as an alternate.
export default function sitemap(): MetadataRoute.Sitemap {
  const paths = ["/", "/providers/", ...docSlugs.map((slug) => (slug ? `/docs/${slug}/` : "/docs/"))];
  return paths.flatMap((path) => {
    const languages = { en: site + path, "zh-CN": site + localePath("zh", path) };
    return (["en", "zh"] as const).map((lang) => ({
      url: site + localePath(lang, path),
      changeFrequency: "weekly" as const,
      priority: path === "/" ? 1 : 0.7,
      alternates: { languages },
    }));
  });
}
