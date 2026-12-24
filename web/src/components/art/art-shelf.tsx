import type { ReactNode } from "react";
import Link from "next/link";

import { cn } from "@/lib/utils";

/** The columns of a shelf, also for what stands there while it loads. */
export const artColumns = "grid grid-cols-2 gap-x-4 gap-y-8 sm:gap-x-6 sm:gap-y-10 xl:grid-cols-3";

/** Designs, videos or templates, next to each other. */
export function ArtShelf({ label, className, children }: { label: string; className?: string; children: ReactNode }) {
  return (
    <ul aria-label={label} className={cn(artColumns, className)}>
      {children}
    </ul>
  );
}

/** One piece of a shelf: how it looks, its name and, for those who may change it, a menu. */
export function ArtTile({
  href,
  name,
  detail,
  menu,
  children,
}: {
  href: string;
  name: string;
  detail: ReactNode;
  menu?: ReactNode;
  /** The picture, an `ArtFrame`. */
  children: ReactNode;
}) {
  return (
    <li className="relative min-w-0">
      <Link
        href={href}
        className="group flex flex-col gap-3 rounded-2xl"
      >
        <span className="relative block after:absolute after:inset-0 after:rounded-2xl after:transition-colors group-hover:after:bg-foreground/4">{children}</span>
        <span className={cn("flex min-w-0 flex-col px-1", menu ? "pr-11" : undefined)}>
          {/* Two tiles share the width of a phone, so there the words take a second line. */}
          <span className="line-clamp-2 text-sm font-medium wrap-anywhere sm:line-clamp-1">{name}</span>
          <span className="text-xs text-muted-foreground tabular-nums sm:truncate">{detail}</span>
        </span>
      </Link>
      {menu && <div className="absolute right-0 bottom-1">{menu}</div>}
    </li>
  );
}
