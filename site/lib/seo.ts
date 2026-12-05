// Page metadata shared by every page: canonical URL, hreflang alternates, and
// Open Graph and Twitter cards with the risograph image in public/og.jpg.
import type { Metadata } from "next";
import { type Lang, langs } from "./i18n";

const ogImage = {
  url: "/og.jpg",
  width: 1200,
  height: 630,
  alt: "imgplug: one CLI for every image, video, and speech API",
};

const locales = { en: "en_US", zh: "zh_CN" } as const;

// path is the page's path in English, such as "/" or "/docs/quickstart/".
export const localePath = (lang: Lang, path: string) => (lang === "zh" ? "/zh" + path : path);

export function pageMetadata(lang: Lang, path: string, title: string, description: string): Metadata {
  const url = localePath(lang, path);
  return {
    title,
    description,
    alternates: {
      canonical: url,
      languages: { en: path, "zh-CN": localePath("zh", path), "x-default": path },
    },
    openGraph: {
      type: "website",
      siteName: "imgplug",
      title,
      description,
      url,
      locale: locales[lang],
      alternateLocale: locales[langs[lang].other],
      images: [ogImage],
    },
    twitter: { card: "summary_large_image", title, description, images: [ogImage] },
  };
}

// Plain text of rendered inline HTML, such as a doc's lead paragraph.
export const htmlToText = (html: string) =>
  html
    .replace(/<[^>]+>/g, "")
    .replace(/&lt;/g, "<")
    .replace(/&gt;/g, ">")
    .replace(/&quot;/g, '"')
    .replace(/&#39;/g, "'")
    .replace(/&amp;/g, "&");
