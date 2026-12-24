import type { ReactNode } from "react";
import type { Metadata } from "next";

import { SiteHeader, siteWidth } from "@/components/site/site-header";
import { cn } from "@/lib/utils";

export const metadata: Metadata = { title: "Profile, rlx media" };

export default function ProfileLayout({ children }: { children: ReactNode }) {
  return (
    <div className="flex flex-1 flex-col">
      <SiteHeader />
      <main className={cn(siteWidth, "flex-1 pt-10 pb-24 sm:pt-14")}>{children}</main>
    </div>
  );
}
