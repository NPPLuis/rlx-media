import { Suspense } from "react";

import { Files } from "@/components/brands/files";
import { PageSection } from "@/components/brands/page-section";
import { Skeleton } from "@/components/ui/skeleton";
import { getBrand } from "@/lib/brands/data";

export default function BrandFilesPage({ params, searchParams }: PageProps<"/dashboard/brands/[id]/files">) {
  return (
    <Suspense fallback={<Skeleton className="h-48 w-full" />}>
      <Content params={params} searchParams={searchParams} />
    </Suspense>
  );
}

async function Content({ params, searchParams }: PageProps<"/dashboard/brands/[id]/files">) {
  const [{ id }, query] = await Promise.all([params, searchParams]);
  const { brand, token, allowed } = await getBrand(id);
  const page = Math.max(1, Number.parseInt(String(query.page ?? "1"), 10) || 1);
  return (
    <PageSection level={1} title="Files" description="Logos in other formats, fonts, photos, guidelines and anything else the brand needs">
      <Files brandId={brand.id} token={token} editable={allowed.edit} page={page} />
    </PageSection>
  );
}
