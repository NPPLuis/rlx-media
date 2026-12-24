"use client";

import Link from "next/link";
import { usePathname, useSelectedLayoutSegment } from "next/navigation";

import { BrandLogo } from "@/components/brands/brand-logo";
import { BrandsIcon, CheckIcon, SelectorIcon } from "@/components/icons";
import { AccountMenu } from "@/components/site/account-menu";
import { Wordmark } from "@/components/site/wordmark";
import {
  DropdownMenu,
  DropdownMenuContent,
  DropdownMenuItem,
  DropdownMenuSeparator,
  DropdownMenuTrigger,
} from "@/components/ui/dropdown-menu";
import { Skeleton } from "@/components/ui/skeleton";
import type { Role } from "@/lib/auth/api";
import { GALLERY_PATH } from "@/lib/gallery/templates";
import { cn } from "@/lib/utils";

import { placeIcons } from "./place-icons";
import { appsOf, brandIn, isAt, sameFor, sectionsOf, type NavBrand, type Place } from "./places";

type NavigationProps = {
  brands: NavBrand[];
  /** Whether there is no brand outside of the list that this account can open. */
  complete: boolean;
  account: { id: string; name: string; email: string; role: Role };
};

const everywhere: Place[] = [
  { id: "brands", href: "/dashboard", label: "Brands" },
  { id: "gallery", href: GALLERY_PATH, label: "Gallery" },
  { id: "account", href: "/dashboard/account", label: "Account" },
];

const row = "flex h-9 w-full min-w-0 items-center gap-2.5 rounded-lg px-2.5 text-left text-sm transition-colors hover:bg-muted pointer-coarse:h-11";

/** Whether the page is for one task, by the route group it is in. It brings its own bar then. */
const useTask = () => useSelectedLayoutSegment() === "(tasks)";

const sidebar = "surface fixed inset-y-3 left-3 z-20 hidden w-62 flex-col gap-1 overflow-y-auto p-2 lg:flex";

/** The sidebar before the account and its brands are known. */
export function SidebarPlaceholder() {
  return (
    <div aria-hidden="true" className={sidebar}>
      <Skeleton className="mx-2.5 mt-3 mb-5 h-4 w-20 rounded-sm" />
      {["w-24", "w-28", "w-14", "w-20", "w-24"].map((width, i) => (
        <span key={i} className="flex h-9 items-center gap-2.5 px-2.5">
          <Skeleton className="size-5 rounded-md" />
          <Skeleton className={cn("h-4 rounded-sm", width)} />
        </span>
      ))}
    </div>
  );
}

/** The navigation of signed-in pages on wide screens. */
export function Sidebar({ brands, complete, account }: NavigationProps) {
  const path = usePathname();
  const inPath = brandIn(path);
  const brand = brands.find((b) => b.id === inPath);
  // A brand that was deleted has no places to go to.
  const brandId = brand || !complete ? inPath : undefined;
  return (
    <aside className={sidebar}>
      <div className="px-2.5 pt-2 pb-3">
        <Wordmark href="/dashboard" />
      </div>
      {brandId ? (
        <>
          <BrandSwitcher brands={brands} brand={brand} path={path} className={cn(row, "h-12 bg-muted font-medium")} />
          <Places label="Brand" places={sectionsOf(brandId, brand?.settings ?? false)} path={path} className="mt-2" />
          <h2 className="mt-4 px-2.5 pb-1 text-xs font-medium text-muted-foreground">Apps</h2>
          <Places label="Apps" places={appsOf(brandId)} path={path} />
        </>
      ) : (
        <>
          <Places label="Main" places={everywhere.slice(0, 1)} path={path} />
          {brands.length > 0 && (
            <nav aria-label="Your brands" className="mt-4">
              <h2 className="px-2.5 pb-1 text-xs font-medium text-muted-foreground">Your brands</h2>
              <ul className="flex flex-col gap-0.5">
                {brands.map((b) => (
                  <li key={b.id}>
                    <Link href={sameFor(path, b)} className={row}>
                      <BrandLogo brand={b} size="xs" />
                      <span className="truncate">{b.name}</span>
                    </Link>
                  </li>
                ))}
              </ul>
            </nav>
          )}
        </>
      )}
      <div className="min-h-4 flex-1" />
      <Places label="Gallery" places={everywhere.slice(1, 2)} path={path} />
      <AccountMenu {...account} side="top" className={cn(row, "h-12 pointer-coarse:h-12", isAt(path, everywhere[2]) && "bg-muted")} />
    </aside>
  );
}

function Places({ label, places, path, className }: { label: string; places: Place[]; path: string; className?: string }) {
  return (
    <nav aria-label={label} className={className}>
      <ul className="flex flex-col gap-0.5">
        {places.map((place) => {
          const active = isAt(path, place);
          const PlaceIcon = placeIcons[place.id];
          return (
            <li key={place.id}>
              <Link href={place.href} aria-current={active ? "page" : undefined} className={cn(row, active && "bg-muted font-medium")}>
                <PlaceIcon className={active ? "text-link" : "text-muted-foreground"} />
                {place.label}
              </Link>
            </li>
          );
        })}
      </ul>
    </nav>
  );
}

/** Goes to the same place for another brand. */
function BrandSwitcher({ brands, brand, path, className }: { brands: NavBrand[]; brand?: NavBrand; path: string; className?: string }) {
  return (
    <DropdownMenu>
      <DropdownMenuTrigger className={className}>
        {brand && <BrandLogo brand={brand} size="xs" />}
        <span className="truncate">{brand?.name ?? "Brand"}</span>
        <span className="sr-only">, change brand</span>
        <SelectorIcon className="ml-auto text-muted-foreground" />
      </DropdownMenuTrigger>
      <DropdownMenuContent className="max-h-80 min-w-56">
        {brands.map((b) => (
          <DropdownMenuItem key={b.id} render={<Link href={sameFor(path, b)} aria-current={b.id === brand?.id ? "true" : undefined} />}>
            <BrandLogo brand={b} size="xs" />
            <span className="min-w-0 flex-1 truncate">{b.name}</span>
            {b.id === brand?.id && <CheckIcon />}
          </DropdownMenuItem>
        ))}
        {brands.length > 0 && <DropdownMenuSeparator />}
        <DropdownMenuItem render={<Link href="/dashboard" />}>
          <BrandsIcon />
          All brands
        </DropdownMenuItem>
      </DropdownMenuContent>
    </DropdownMenu>
  );
}

/** The top of signed-in pages on phones: the brand, and the account. */
export function TopBar({ brands, account }: NavigationProps) {
  const path = usePathname();
  const task = useTask();
  const brandId = brandIn(path);
  if (task) return null;
  return (
    <div className="flex h-full min-w-0 flex-1 items-center justify-between gap-4">
      {brandId ? (
        <BrandSwitcher
          brands={brands}
          brand={brands.find((b) => b.id === brandId)}
          path={path}
          className="-ml-2 flex h-11 min-w-0 items-center gap-2 rounded-lg px-2 text-base font-semibold"
        />
      ) : (
        <Wordmark href="/dashboard" />
      )}
      <AccountMenu {...account} />
    </div>
  );
}

/** The bottom of signed-in pages on phones: the brand's apps, or the main places outside of one. */
export function TabBar() {
  const path = usePathname();
  const task = useTask();
  const brandId = brandIn(path);
  const places = brandId ? [...sectionsOf(brandId, false).slice(0, 1), ...appsOf(brandId)] : everywhere;
  // The sections of a brand are reached from its overview.
  const inSection = brandId !== undefined && path.startsWith("/dashboard/");
  if (task) return null;
  return (
    <nav
      aria-label="Main"
      className="bar fixed inset-x-3 bottom-[max(0.75rem,env(safe-area-inset-bottom))] z-30 mx-auto max-w-md rounded-3xl p-1 shadow-float lg:hidden"
    >
      <ul className="grid auto-cols-fr grid-flow-col">
        {places.map((place) => {
          const active = isAt(path, place) || (place.id === "overview" && inSection);
          const PlaceIcon = placeIcons[place.id];
          return (
            <li key={place.id}>
              <Link
                href={place.href}
                aria-current={active ? "page" : undefined}
                className={cn(
                  "flex h-14 flex-col items-center justify-center gap-0.5 rounded-3xl text-xs font-medium transition-colors active:bg-muted",
                  active ? "text-link" : "text-muted-foreground",
                )}
              >
                <PlaceIcon />
                {place.label}
              </Link>
            </li>
          );
        })}
      </ul>
    </nav>
  );
}
