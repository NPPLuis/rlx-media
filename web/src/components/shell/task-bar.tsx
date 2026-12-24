import type { ReactNode } from "react";
import Link from "next/link";

import { ChevronLeftIcon } from "@/components/icons";
import { buttonVariants } from "@/components/ui/button";

/** The bar of a page for one task: the way back, what it is, how it stands and what finishes it. */
export function TaskBar({ back, title, status, children }: { back: { href: string; label: string }; title: string; status?: ReactNode; children?: ReactNode }) {
  return (
    <header className="bar sticky top-0 z-30 -mx-5 flex h-16 shrink-0 items-center gap-3 px-3 lg:static lg:mx-0 lg:pr-1">
      <Link href={back.href} className={buttonVariants({ variant: "ghost", size: "icon" })} aria-label={back.label}>
        <ChevronLeftIcon />
      </Link>
      <div className="min-w-0 flex-1">
        <h1 className="truncate text-base font-semibold">{title}</h1>
        {status}
      </div>
      {children}
    </header>
  );
}
