import { Suspense } from "react";

import { Description } from "@/components/brands/description";
import { PageHeader } from "@/components/shell/page-header";
import { HeaderPlaceholder, TextPlaceholder } from "@/components/shell/placeholders";
import { getBrand } from "@/lib/brands/data";

export default function BrandDescriptionPage({ params }: PageProps<"/dashboard/brands/[id]/description">) {
  return (
    <Suspense
      fallback={
        <div className="flex max-w-180 flex-col gap-10">
          <HeaderPlaceholder />
          <TextPlaceholder />
        </div>
      }
    >
      <Content params={params} />
    </Suspense>
  );
}

async function Content({ params }: Pick<PageProps<"/dashboard/brands/[id]/description">, "params">) {
  const { id } = await params;
  const { brand, allowed } = await getBrand(id);
  return (
    <div className="flex max-w-180 flex-col gap-10">
      <PageHeader
        title="Description"
        description={
          allowed.edit
            ? "Voice, story, rules for using the brand. Type / for headings, lists and more. Changes save as you type"
            : "Voice, story, rules for using the brand"
        }
      />
      <Description brandId={brand.id} initial={brand.description} editable={allowed.edit} />
    </div>
  );
}
