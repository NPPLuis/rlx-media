"use client";

import Link from "next/link";
import { usePathname } from "next/navigation";

import { cn } from "@/lib/utils";

/** The sections of one brand. Shared by every page under the brand. */
export function BrandNav({ brandId, settings }: { brandId: string; settings: boolean }) {
  const pathname = usePathname();
  const base = `/dashboard/brands/${brandId}`;
  const sections = [
    { href: base, label: "Overview" },
    { href: `${base}/description`, label: "Description" },
    { href: `${base}/files`, label: "Files" },
    { href: `${base}/people`, label: "People" },
    ...(settings ? [{ href: `${base}/settings`, label: "Settings" }] : []),
  ];
  return (
    <nav aria-label="Brand" className="-mb-px flex gap-6 overflow-x-auto">
      {sections.map((section) => {
        const active = pathname === section.href;
        return (
          <Link
            key={section.href}
            href={section.href}
            aria-current={active ? "page" : undefined}
            className={cn(
              "shrink-0 border-b-2 pb-3 text-sm font-medium transition-colors",
              active
                ? "border-foreground text-foreground"
                : "border-transparent text-muted-foreground hover:text-foreground",
            )}
          >
            {section.label}
          </Link>
        );
      })}
    </nav>
  );
}
