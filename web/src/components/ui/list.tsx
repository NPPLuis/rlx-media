import type { ReactNode } from "react"
import Link from "next/link"
import { cn } from "cn"

import { ChevronRightIcon, type Icon } from "@/components/icons"

/** Rows that belong together, on one surface with a hairline between them. */
function List({ className, ...props }: React.ComponentProps<"ul">) {
  return <ul data-slot="list" className={cn("surface overflow-hidden", className)} {...props} />
}

const row = "flex min-h-13 w-full min-w-0 items-center gap-3.5 px-4 py-2.5 text-left"

/** One row: what it is, what it holds and, when it leads somewhere, where. */
function ListRow({
  icon: RowIcon,
  title,
  detail,
  value,
  href,
  children,
  className,
}: {
  icon?: Icon
  title: ReactNode
  /** A second line under the title. */
  detail?: ReactNode
  /** At the end of the row, quieter than the title. */
  value?: ReactNode
  href?: string
  /** A control at the end of the row. */
  children?: ReactNode
  className?: string
}) {
  const content = (
    <>
      {RowIcon && <RowIcon className="text-muted-foreground" />}
      <span className="flex min-w-0 flex-1 flex-col">
        <span className="truncate text-sm">{title}</span>
        {detail && <span className="text-xs text-pretty text-muted-foreground">{detail}</span>}
      </span>
      {value && <span className="max-w-[50%] shrink-0 truncate text-sm text-muted-foreground tabular-nums">{value}</span>}
      {children}
      {href && <ChevronRightIcon className="-mr-1 text-muted-foreground" />}
    </>
  )
  return (
    <li
      data-slot="list-row"
      className={cn(
        "relative not-first:before:absolute not-first:before:top-0 not-first:before:right-0 not-first:before:h-px not-first:before:bg-border",
        RowIcon ? "before:left-[50px]" : "before:left-4",
        className
      )}
    >
      {href ? (
        <Link href={href} className={cn(row, "transition-colors hover:bg-muted focus-visible:outline-offset-[-2px] active:bg-muted")}>
          {content}
        </Link>
      ) : (
        <div className={row}>{content}</div>
      )}
    </li>
  )
}

export { List, ListRow }
