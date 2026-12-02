import { Suspense } from "react";

import { Collaborators } from "@/components/brands/collaborators";
import { PageSection } from "@/components/brands/page-section";
import { Skeleton } from "@/components/ui/skeleton";
import { getBrand } from "@/lib/brands/data";

export default function BrandPeoplePage({ params }: PageProps<"/dashboard/brands/[id]/people">) {
  return (
    <Suspense fallback={<Skeleton className="h-32 w-full" />}>
      <Content params={params} />
    </Suspense>
  );
}

async function Content({ params }: Pick<PageProps<"/dashboard/brands/[id]/people">, "params">) {
  const { id } = await params;
  const { brand, account, token, allowed } = await getBrand(id);
  return (
    <PageSection level={1} title="People" description="Editors can change the brand and its files. Viewers can look and download">
      <Collaborators
        brandId={brand.id}
        brandName={brand.name}
        token={token}
        manage={allowed.manage}
        currentUserId={account.id}
      />
    </PageSection>
  );
}
