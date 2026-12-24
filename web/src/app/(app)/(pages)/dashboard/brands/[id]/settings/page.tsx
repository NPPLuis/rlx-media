import { Suspense } from "react";
import { redirect } from "next/navigation";

import { PageSection } from "@/components/brands/page-section";
import { BrandSettings } from "@/components/brands/settings";
import { Skeleton } from "@/components/ui/skeleton";
import { getBrand } from "@/lib/brands/data";

export default function BrandSettingsPage({ params }: PageProps<"/dashboard/brands/[id]/settings">) {
  return (
    <Suspense fallback={<Skeleton className="h-64 w-full" />}>
      <Content params={params} />
    </Suspense>
  );
}

async function Content({ params }: Pick<PageProps<"/dashboard/brands/[id]/settings">, "params">) {
  const { id } = await params;
  const { brand, allowed } = await getBrand(id);
  // Viewers have nothing to change here, and the service would refuse it anyway,
  // so an old link takes them to the brand rather than to "not available".
  if (!allowed.edit) redirect(`/dashboard/brands/${id}`);
  return (
    <PageSection level={1} title="Settings">
      <BrandSettings brand={brand} manage={allowed.manage} />
    </PageSection>
  );
}
