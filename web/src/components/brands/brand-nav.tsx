"use client";

import { useEffect, useRef } from "react";
import Link from "next/link";
import { usePathname } from "next/navigation";

import { isAt, sectionsOf } from "@/components/shell/places";
import { cn } from "@/lib/utils";

/** The sections of one brand on a phone. Wide screens have them in the sidebar. */
export function BrandNav({ brandId, settings }: { brandId: string; settings: boolean }) {
  const path = usePathname();
  const bar = useRef<HTMLElement>(null);

  // The bar is wider than a phone, so it moves to the section that is open.
  useEffect(() => {
    const open = bar.current?.querySelector<HTMLElement>("[aria-current]");
    if (open && bar.current) bar.current.scrollLeft = open.offsetLeft - (bar.current.clientWidth - open.offsetWidth) / 2;
  }, [path]);

  return (
    <nav ref={bar} aria-label="Brand sections" className="relative -mx-5 flex gap-1 overflow-x-auto px-5 [scrollbar-width:none]">
      {sectionsOf(brandId, settings).map((section) => {
        const active = isAt(path, section);
        return (
          <Link
            key={section.id}
            href={section.href}
            aria-current={active ? "page" : undefined}
            className={cn(
              "flex h-11 shrink-0 items-center rounded-lg px-3 text-sm font-medium transition-colors",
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
