import { Suspense } from "react";

import { Collaborators } from "@/components/brands/collaborators";
import { PageHeader } from "@/components/shell/page-header";
import { HeaderPlaceholder, ListPlaceholder } from "@/components/shell/placeholders";
import { getBrand } from "@/lib/brands/data";

export default function BrandPeoplePage({ params }: PageProps<"/dashboard/brands/[id]/people">) {
  return (
    <Suspense
      fallback={
        <div className="flex max-w-180 flex-col gap-11">
          <HeaderPlaceholder />
          <ListPlaceholder title rows={1} />
          <ListPlaceholder title picture rows={3} />
        </div>
      }
    >
      <Content params={params} />
    </Suspense>
  );
}

async function Content({ params }: Pick<PageProps<"/dashboard/brands/[id]/people">, "params">) {
  const { id } = await params;
  const { brand, account, token, allowed } = await getBrand(id);
  return (
    <div className="flex flex-col gap-10">
      <PageHeader title="People" description="Editors can change the brand and its files. Viewers can look and download" />
      <Collaborators
        brandId={brand.id}
        brandName={brand.name}
        token={token}
        manage={allowed.manage}
        currentUserId={account.id}
      />
    </div>
  );
}
