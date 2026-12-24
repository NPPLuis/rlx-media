"use client";

import { usePathname } from "next/navigation";

import { isAt, sectionsOf } from "@/components/shell/places";
import { LinkTabs } from "@/components/ui/link-tabs";

/** The sections of one brand on a phone. Wide screens have them in the sidebar. */
export function BrandNav({ brandId, settings }: { brandId: string; settings: boolean }) {
  const path = usePathname();
  return (
    <LinkTabs
      label="Brand sections"
      links={sectionsOf(brandId, settings).map((section) => ({ href: section.href, label: section.label, current: isAt(path, section) }))}
    />
  );
}
