import Link from "next/link";
import { ChevronRightIcon } from "lucide-react";

import { BrandLogo } from "@/components/brands/brand-logo";
import { cn } from "@/lib/utils";

type Brand = { id: string; name: string; has_logo: boolean; updated_at: string };
const link = "text-muted-foreground transition-colors hover:text-foreground";

/** Where a page of the Loyalty app is: the brands, the brand, its card and the page itself, which may be under another. */
export function Trail({ brand, page }: { brand: Brand; page?: string | { name: string; under: { name: string; href: string } } }) {
  const name = typeof page === "string" ? page : page?.name;
  const under = typeof page === "string" ? undefined : page?.under;
  const separator = <ChevronRightIcon aria-hidden="true" className="size-4 shrink-0 text-muted-foreground" />;
  return (
    <nav aria-label="Breadcrumb" className="flex min-w-0 flex-wrap items-center gap-2 text-sm">
      <Link href="/dashboard" className={link}>
        Brands
      </Link>
      {separator}
      <Link href={`/dashboard/brands/${brand.id}`} className={cn("flex min-w-0 items-center gap-2", link)}>
        <BrandLogo brand={brand} size="xs" />
        <span className="truncate">{brand.name}</span>
      </Link>
      {separator}
      {name ? (
        <>
          <Link href={`/loyalty/${brand.id}`} className={link}>
            Loyalty
          </Link>
          {separator}
          {under && (
            <>
              <Link href={under.href} className={link}>
                {under.name}
              </Link>
              {separator}
            </>
          )}
          <span className="max-w-40 truncate font-medium">{name}</span>
        </>
      ) : (
        <span className="font-medium">Loyalty</span>
      )}
    </nav>
  );
}
