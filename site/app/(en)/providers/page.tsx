import { ProvidersPage } from "@/components/site/providers-page";
import { langs } from "@/lib/i18n";
import { pageMetadata } from "@/lib/seo";

const c = langs.en.providersPage;
export const metadata = pageMetadata("en", "/providers/", c.metaTitle, c.description);

export default function Page() {
  return <ProvidersPage lang="en" />;
}
