import type { Metadata } from "next";
import { DocPage } from "@/components/site/doc-page";
import { docSlugs, getDoc } from "@/lib/docs";
import { langs } from "@/lib/i18n";
import { htmlToText, pageMetadata } from "@/lib/seo";

type Props = { params: Promise<{ slug: string[] }> };

export const dynamicParams = false;
export const generateStaticParams = () => docSlugs.filter(Boolean).map((slug) => ({ slug: slug.split("/") }));

export async function generateMetadata({ params }: Props): Promise<Metadata> {
  const slug = (await params).slug.join("/");
  const doc = getDoc("zh", slug);
  const description = doc.lead ? htmlToText(doc.lead) : langs.zh.meta.description;
  return pageMetadata("zh", `/docs/${slug}/`, `${doc.title} · imgplug`, description);
}

export default async function Page({ params }: Props) {
  return <DocPage lang="zh" slug={(await params).slug.join("/")} />;
}
