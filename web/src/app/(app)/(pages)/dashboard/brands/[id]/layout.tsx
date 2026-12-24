import { Suspense } from "react";

import { BrandNav } from "@/components/brands/brand-nav";
import { getBrand } from "@/lib/brands/data";

export default function BrandLayout({ children, params }: LayoutProps<"/dashboard/brands/[id]">) {
  return (
    <div className="flex flex-col gap-8 lg:gap-0">
      <Suspense fallback={<div className="h-11 lg:hidden" />}>
        <Sections params={params} />
      </Suspense>
      {children}
    </div>
  );
}

async function Sections({ params }: Pick<LayoutProps<"/dashboard/brands/[id]">, "params">) {
  const { id } = await params;
  const { brand, allowed } = await getBrand(id);
  return (
    <div className="lg:hidden">
      <title>{`${brand.name}, rlx media`}</title>
      <BrandNav brandId={brand.id} settings={allowed.edit} />
    </div>
  );
}
