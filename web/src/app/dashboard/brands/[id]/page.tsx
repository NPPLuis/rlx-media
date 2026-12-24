import { Suspense } from "react";

import { BrandLogo } from "@/components/brands/brand-logo";
import { ColorsEditor } from "@/components/brands/colors-editor";
import { FontsEditor } from "@/components/brands/fonts-editor";
import { AppLinks, SectionLinks } from "@/components/brands/overview-links";
import { PageSection } from "@/components/brands/page-section";
import { StatList } from "@/components/brands/stat-list";
import { Skeleton } from "@/components/ui/skeleton";
import { formatBytes, formatDate, roleNames } from "@/lib/brands/api";
import { getBrand } from "@/lib/brands/data";

export default function BrandOverviewPage({ params }: PageProps<"/dashboard/brands/[id]">) {
  return (
    <Suspense fallback={<Placeholder />}>
      <Overview params={params} />
    </Suspense>
  );
}

async function Overview({ params }: Pick<PageProps<"/dashboard/brands/[id]">, "params">) {
  const { id } = await params;
  const { brand, allowed } = await getBrand(id);
  const owner = brand.owner.name && brand.role !== "owner" ? `, owned by ${brand.owner.name}` : "";

  return (
    <div className="flex flex-col gap-16">
      <div className="flex flex-col items-center gap-6 text-center">
        <BrandLogo brand={brand} size="xl" />
        <div className="flex flex-col items-center gap-3">
          <h1 className="text-3xl font-semibold tracking-tight text-balance">{brand.name}</h1>
          {brand.short_description ? (
            <p className="max-w-xl text-lg text-pretty text-muted-foreground">{brand.short_description}</p>
          ) : (
            allowed.edit && <p className="text-sm text-muted-foreground">No short description yet. Add one in Settings</p>
          )}
          <p className="text-sm text-muted-foreground">
            {roleNames[brand.role]}
            {owner}. Updated {formatDate(brand.updated_at)}
          </p>
        </div>
      </div>

      <StatList
        stats={[
          { label: "Files", value: brand.resource_count.toLocaleString("en-GB") },
          { label: "Storage", value: formatBytes(brand.storage_bytes) },
          { label: "People", value: brand.collaborator_count.toLocaleString("en-GB") },
          { label: "Colors", value: brand.colors.length.toLocaleString("en-GB") },
        ]}
      />

      <PageSection title="Colors">
        <ColorsEditor key={brand.updated_at} brandId={brand.id} colors={brand.colors} editable={allowed.edit} />
      </PageSection>

      <PageSection title="Fonts">
        <FontsEditor key={brand.updated_at} brandId={brand.id} fonts={brand.fonts} editable={allowed.edit} />
      </PageSection>

      <PageSection title="Sections">
        <SectionLinks brand={brand} settings={allowed.edit} />
      </PageSection>

      <PageSection title="Apps" description="Open the brand in an app. Its colors and fonts come with it">
        <AppLinks brandId={brand.id} />
      </PageSection>
    </div>
  );
}

function Placeholder() {
  return (
    <div className="flex flex-col items-center gap-6" aria-hidden="true">
      <Skeleton className="size-28 rounded-2xl" />
      <Skeleton className="h-8 w-48" />
      <Skeleton className="h-5 w-72 max-w-full" />
    </div>
  );
}
