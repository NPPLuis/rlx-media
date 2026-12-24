import type { ReactNode } from "react";

import { SiteBar } from "@/components/site/site-header";

export default function AuthLayout({ children }: { children: ReactNode }) {
  return (
    <div className="flex flex-1 flex-col">
      <SiteBar />
      {/* A little above the middle, where the eye takes it for the middle. */}
      <main className="flex flex-1 items-start justify-center px-5 pt-10 pb-24 sm:items-center sm:pt-0 sm:pb-40">
        <div className="w-full max-w-sm">{children}</div>
      </main>
    </div>
  );
}
