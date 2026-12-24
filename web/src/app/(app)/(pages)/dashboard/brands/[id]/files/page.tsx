import { Suspense } from "react";

import { Library } from "@/components/brands/library";
import { HeaderPlaceholder, ListPlaceholder } from "@/components/shell/placeholders";
import { Skeleton } from "@/components/ui/skeleton";
import { getBrand } from "@/lib/brands/data";
import { parseLibraryQuery } from "@/lib/brands/library";

export default function BrandFilesPage({ params, searchParams }: PageProps<"/dashboard/brands/[id]/files">) {
  return (
    <Suspense
      fallback={
        <div className="flex flex-col gap-8">
          <HeaderPlaceholder action />
          <Skeleton aria-hidden="true" className="h-9 w-full pointer-coarse:h-11" />
          <ListPlaceholder rows={6} />
        </div>
      }
    >
      <Content params={params} searchParams={searchParams} />
    </Suspense>
  );
}

function one(value: string | string[] | undefined) {
  return Array.isArray(value) ? value[0] : value;
}

async function Content({ params, searchParams }: PageProps<"/dashboard/brands/[id]/files">) {
  const [{ id }, raw] = await Promise.all([params, searchParams]);
  const { brand, token, allowed } = await getBrand(id);
  const query = parseLibraryQuery({
    folder: one(raw.folder),
    q: one(raw.q),
    type: one(raw.type),
    tag: one(raw.tag),
    author: one(raw.author),
    sort: one(raw.sort),
    page: one(raw.page),
  });
  return <Library brandId={brand.id} token={token} editable={allowed.edit} query={query} />;
}
