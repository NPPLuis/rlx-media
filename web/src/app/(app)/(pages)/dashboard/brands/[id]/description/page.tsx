import { Suspense } from "react";

import { Description } from "@/components/brands/description";
import { PageSection } from "@/components/brands/page-section";
import { Skeleton } from "@/components/ui/skeleton";
import { getBrand } from "@/lib/brands/data";

export default function BrandDescriptionPage({ params }: PageProps<"/dashboard/brands/[id]/description">) {
  return (
    <Suspense fallback={<Skeleton className="h-64 w-full" />}>
      <Content params={params} />
    </Suspense>
  );
}

async function Content({ params }: Pick<PageProps<"/dashboard/brands/[id]/description">, "params">) {
  const { id } = await params;
  const { brand, allowed } = await getBrand(id);
  return (
    <PageSection
      level={1}
      title="Description"
      description={
        allowed.edit
          ? "The long description: voice, story, rules for using the brand. Type / for headings, lists and more. Changes save as you type"
          : "The long description: voice, story, rules for using the brand"
      }
    >
      <Description brandId={brand.id} initial={brand.description} editable={allowed.edit} />
    </PageSection>
  );
}
