import Link from "next/link";
import { ChevronRightIcon } from "lucide-react";

import { BrandLogo } from "@/components/brands/brand-logo";

/** Where a page of the Loyalty app is: the brands, the brand, its card and the page itself. */
export function Trail({ brand, page }: { brand: { id: string; name: string; has_logo: boolean; updated_at: string }; page?: string }) {
  const separator = <ChevronRightIcon aria-hidden="true" className="size-4 shrink-0 text-muted-foreground" />;
  return (
    <nav aria-label="Breadcrumb" className="flex min-w-0 items-center gap-2 text-sm">
      <Link href="/dashboard" className="text-muted-foreground transition-colors hover:text-foreground">
        Brands
      </Link>
      {separator}
      <Link href={`/dashboard/brands/${brand.id}`} className="flex min-w-0 items-center gap-2 text-muted-foreground transition-colors hover:text-foreground">
        <BrandLogo brand={brand} size="xs" />
        <span className="truncate">{brand.name}</span>
      </Link>
      {separator}
      {page ? (
        <>
          <Link href={`/loyalty/${brand.id}`} className="text-muted-foreground transition-colors hover:text-foreground">
            Loyalty
          </Link>
          {separator}
          <span className="font-medium">{page}</span>
        </>
      ) : (
        <span className="font-medium">Loyalty</span>
      )}
    </nav>
  );
}
