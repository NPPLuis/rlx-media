import Link from "next/link";

import { BrandLogo } from "@/components/brands/brand-logo";
import type { BrandSummary } from "@/lib/brands/api";

const count = (n: number, one: string, many: string) => `${n.toLocaleString("en-GB")} ${n === 1 ? one : many}`;

/** The shape of the grid, also for what stands there while it loads. */
export const brandGrid = "grid grid-cols-2 gap-x-4 gap-y-8 sm:gap-x-6 sm:gap-y-10 xl:grid-cols-3";
export const brandTile = "aspect-4/3 sm:aspect-3/2";

/** The brands, each as its own colors with its logo on them. */
export function BrandGrid({ brands }: { brands: BrandSummary[] }) {
  return (
    <ul className={brandGrid}>
      {brands.map((brand) => (
        <li key={brand.id}>
          <Link href={`/dashboard/brands/${brand.id}`} className="group flex flex-col gap-3 rounded-2xl">
            <span
              className={`surface relative flex items-center justify-center overflow-hidden after:absolute after:inset-0 after:rounded-2xl after:inset-ring after:inset-ring-border after:transition-colors group-hover:after:bg-foreground/5 ${brandTile}`}
            >
              <span aria-hidden="true" className="absolute inset-0 flex">
                {brand.colors.map((color, i) => (
                  <span key={i} className="flex-1" style={{ backgroundColor: color.hex }} />
                ))}
              </span>
              <span className="relative rounded-2xl bg-background p-2 shadow-float sm:p-3">
                <BrandLogo brand={brand} size="tile" />
              </span>
            </span>
            <span className="flex min-w-0 flex-col px-1">
              <span className="truncate text-base font-semibold">{brand.name}</span>
              <span className="truncate text-xs text-muted-foreground tabular-nums sm:text-sm">
                {count(brand.resource_count, "file", "files")}, {count(brand.collaborator_count, "person", "people")}
              </span>
            </span>
          </Link>
        </li>
      ))}
    </ul>
  );
}
