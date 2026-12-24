import type { ReactNode } from "react";
import Link from "next/link";

import { ChevronLeftIcon } from "@/components/icons";
import { cn } from "@/lib/utils";

/**
 * The top of a signed-in page: its name, a line about it and what can be done
 * there. The navigation says which brand it is, so only a page under another
 * page says where it came from.
 */
export function PageHeader({
  title,
  count,
  description,
  back,
  children,
}: {
  title: ReactNode;
  /** How many there are of what the title names. */
  count?: number;
  description?: ReactNode;
  back?: { href: string; label: string };
  /** The buttons. */
  children?: ReactNode;
}) {
  return (
    <header className="flex min-w-0 flex-col gap-2">
      {back && (
        <Link href={back.href} className="-ml-1.5 flex w-fit max-w-full items-center gap-1 text-sm text-link pointer-coarse:min-h-11">
          <ChevronLeftIcon />
          <span className="truncate">{back.label}</span>
        </Link>
      )}
      <div className="flex flex-wrap items-end justify-between gap-x-8 gap-y-5">
        {/* A description makes room for the buttons, down to the width of a phone. */}
        <div className={cn("flex max-w-full min-w-0 flex-col gap-1", description && "flex-1 basis-72")}>
          <h1 className="text-3xl font-semibold text-balance break-words">
            {title}
            {count !== undefined && (
              <span className="ml-3 text-xl font-normal text-muted-foreground tabular-nums">{count.toLocaleString("en-GB")}</span>
            )}
          </h1>
          {description && <p className="max-w-prose text-base text-pretty text-muted-foreground">{description}</p>}
        </div>
        {children && <div className="flex flex-wrap items-center gap-2">{children}</div>}
      </div>
    </header>
  );
}
