import type { ReactNode } from "react";
import Link from "next/link";

import { ChevronLeftIcon } from "@/components/icons";
import { Button, buttonVariants } from "@/components/ui/button";
import { cn } from "@/lib/utils";

/** The bar of an editor that fills the window: the way back, the name of the work, whether it is saved, and the actions. */
export function EditorBar({
  back,
  name,
  status,
  failed,
  reload = false,
  children,
}: {
  back: { href: string; label: string };
  name: string;
  status?: string;
  /** Whether the status says that something went wrong. */
  failed: boolean;
  /** Offers to load the page again, for a change that cannot be saved any more. */
  reload?: boolean;
  children: ReactNode;
}) {
  return (
    <header className="flex h-14 shrink-0 items-center gap-1 px-2 sm:gap-2 sm:px-3">
      <Link href={back.href} aria-label={back.label} title={back.label} className={buttonVariants({ variant: "ghost", size: "icon" })}>
        <ChevronLeftIcon />
      </Link>
      <div className="flex min-w-0 flex-1 flex-col">
        <span className="truncate text-sm leading-5 font-semibold">{name}</span>
        <span aria-live="polite" title={status} className={cn("truncate text-xs leading-4", failed ? "text-destructive" : "text-muted-foreground")}>
          {status}
        </span>
      </div>
      {reload && (
        <Button size="sm" variant="outline" onClick={() => window.location.reload()}>
          Reload
        </Button>
      )}
      <div className="flex shrink-0 items-center sm:gap-1">{children}</div>
    </header>
  );
}
