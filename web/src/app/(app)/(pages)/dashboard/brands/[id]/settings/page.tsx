import { Suspense } from "react";
import { redirect } from "next/navigation";

import { BrandSettings } from "@/components/brands/settings";
import { PageHeader } from "@/components/shell/page-header";
import { HeaderPlaceholder, ListPlaceholder } from "@/components/shell/placeholders";
import { getBrand } from "@/lib/brands/data";

export default function BrandSettingsPage({ params }: PageProps<"/dashboard/brands/[id]/settings">) {
  return (
    <Suspense
      fallback={
        <div className="flex max-w-180 flex-col gap-11">
          <HeaderPlaceholder />
          <ListPlaceholder title rows={2} />
          <ListPlaceholder title rows={3} />
        </div>
      }
    >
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
    <div className="flex flex-col gap-10">
      <PageHeader title="Settings" />
      <BrandSettings brand={brand} manage={allowed.manage} />
    </div>
  );
}
