import Link from "next/link"

import { ChevronLeftIcon, ChevronRightIcon } from "@/components/icons"
import { buttonVariants } from "@/components/ui/button"

/** From page to page of a long list. A list with one page shows nothing. */
export function Pagination({ label, page, pages, href }: { label: string; page: number; pages: number; href: (page: number) => string }) {
  if (pages <= 1) return null
  const arrow = buttonVariants({ variant: "outline", size: "icon" })
  // Keeps the words in the middle when one of the arrows is missing.
  const gap = <span className="size-9 pointer-coarse:size-11" />
  return (
    <nav aria-label={label} className="flex items-center justify-center gap-4 text-sm">
      {page > 1 ? (
        <Link href={href(page - 1)} aria-label="Previous page" className={arrow}>
          <ChevronLeftIcon />
        </Link>
      ) : (
        gap
      )}
      <span className="text-muted-foreground tabular-nums">
        Page {page.toLocaleString("en-GB")} of {pages.toLocaleString("en-GB")}
      </span>
      {page < pages ? (
        <Link href={href(page + 1)} aria-label="Next page" className={arrow}>
          <ChevronRightIcon />
        </Link>
      ) : (
        gap
      )}
    </nav>
  )
}
