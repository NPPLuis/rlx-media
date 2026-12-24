"use client";

import Link from "next/link";
import { usePathname } from "next/navigation";

import { cn } from "@/lib/utils";

/** The sections of one brand on a phone. Wide screens have them in the sidebar. */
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
    <nav aria-label="Brand sections" className="-mx-5 flex gap-1 overflow-x-auto px-5 [scrollbar-width:none]">
      {sections.map((section) => {
        const active = pathname === section.href;
        return (
          <Link
            key={section.href}
            href={section.href}
            aria-current={active ? "page" : undefined}
            className={cn(
              "flex h-11 shrink-0 items-center rounded-lg px-3.5 text-sm font-medium transition-colors",
              active ? "bg-muted" : "text-muted-foreground",
            )}
          >
            {section.label}
          </Link>
        );
      })}
    </nav>
  );
}
