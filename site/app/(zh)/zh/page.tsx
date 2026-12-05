import { Home } from "@/components/site/home";
import { langs, github, site } from "@/lib/i18n";
import { localePath, pageMetadata } from "@/lib/seo";

const l = langs.zh;
export const metadata = pageMetadata("zh", "/", l.meta.title, l.meta.description);

const jsonLd = {
  "@context": "https://schema.org",
  "@type": "SoftwareApplication",
  name: "imgplug",
  description: l.meta.description,
  url: site + localePath("zh", "/"),
  image: site + "/og.jpg",
  applicationCategory: "DeveloperApplication",
  operatingSystem: "macOS, Linux, Windows",
  inLanguage: l.html,
  codeRepository: github,
  offers: { "@type": "Offer", price: "0" },
};

export default function Page() {
  return (
    <>
      <script type="application/ld+json" dangerouslySetInnerHTML={{ __html: JSON.stringify(jsonLd) }} />
      <Home lang="zh" />
    </>
  );
}
