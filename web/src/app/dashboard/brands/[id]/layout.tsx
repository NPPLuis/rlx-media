import { Suspense } from "react";
import Link from "next/link";
import { ChevronRightIcon } from "lucide-react";

import { BrandLogo } from "@/components/brands/brand-logo";
import { BrandNav } from "@/components/brands/brand-nav";
import { Skeleton } from "@/components/ui/skeleton";
import { getBrand } from "@/lib/brands/data";

export default function BrandLayout({ children, params }: LayoutProps<"/dashboard/brands/[id]">) {
  return (
    <div className="flex flex-col gap-10">
      <Suspense fallback={<HeaderPlaceholder />}>
        <BrandHeader params={params} />
      </Suspense>
      {children}
    </div>
  );
}

async function BrandHeader({ params }: Pick<LayoutProps<"/dashboard/brands/[id]">, "params">) {
  const { id } = await params;
  const { brand, allowed } = await getBrand(id);
  return (
    <header className="flex flex-col gap-6 border-b">
      <title>{`${brand.name}, rlx media`}</title>
      <nav aria-label="Breadcrumb" className="flex min-w-0 items-center gap-2 text-sm">
        <Link href="/dashboard" className="text-muted-foreground transition-colors hover:text-foreground">
          Brands
        </Link>
        <ChevronRightIcon aria-hidden="true" className="size-4 shrink-0 text-muted-foreground" />
        <span className="flex min-w-0 items-center gap-2">
          <BrandLogo brand={brand} size="xs" />
          <span className="truncate font-medium">{brand.name}</span>
        </span>
      </nav>
      <BrandNav brandId={brand.id} settings={allowed.edit} />
    </header>
  );
}

function HeaderPlaceholder() {
  return (
    <div className="flex flex-col gap-6 border-b pb-3" aria-hidden="true">
      <Skeleton className="h-5 w-48" />
      <Skeleton className="h-5 w-80 max-w-full" />
    </div>
  );
}
