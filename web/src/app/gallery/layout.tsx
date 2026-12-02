import type { ReactNode } from "react";
import type { Metadata } from "next";

import { SiteHeader } from "@/components/site/site-header";

export const metadata: Metadata = { title: "Gallery, rlx media" };

export default function GalleryLayout({ children }: { children: ReactNode }) {
  return (
    <div className="flex flex-1 flex-col">
      <SiteHeader />
      <main className="mx-auto w-full max-w-5xl flex-1 px-6 pt-8 pb-24">{children}</main>
    </div>
  );
}
