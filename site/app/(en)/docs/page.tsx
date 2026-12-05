import type { Metadata } from "next";
import { DocPage } from "@/components/site/doc-page";
import { getDoc } from "@/lib/docs";
import { langs } from "@/lib/i18n";
import { htmlToText, pageMetadata } from "@/lib/seo";

export function generateMetadata(): Metadata {
  const doc = getDoc("en", "");
  return pageMetadata("en", "/docs/", `${doc.title} · imgplug`, doc.lead ? htmlToText(doc.lead) : langs.en.meta.description);
}

export default function Page() {
  return <DocPage lang="en" slug="" />;
}
