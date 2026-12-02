import Link from "next/link";

import { BrandLogo } from "@/components/brands/brand-logo";
import type { BrandSummary } from "@/lib/brands/api";

export function BrandGrid({ brands }: { brands: BrandSummary[] }) {
  return (
    <ul className="grid grid-cols-2 gap-x-6 gap-y-10 sm:grid-cols-3 lg:grid-cols-4">
      {brands.map((brand) => (
        <li key={brand.id}>
          <Link
            href={`/dashboard/brands/${brand.id}`}
            className="group flex flex-col items-center gap-3 rounded-xl text-center outline-none focus-visible:ring-3 focus-visible:ring-ring/50"
          >
            <BrandLogo brand={brand} size="lg" className="transition-opacity group-hover:opacity-80" />
            <span className="max-w-full truncate text-sm font-medium group-hover:underline group-hover:underline-offset-4">
              {brand.name}
            </span>
          </Link>
        </li>
      ))}
    </ul>
  );
}
