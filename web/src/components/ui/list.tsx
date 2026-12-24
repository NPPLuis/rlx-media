import type { ReactNode } from "react"
import Link from "next/link"
import { cn } from "cn"

import { ArrowUpRightIcon, ChevronRightIcon, type Icon } from "@/components/icons"

/** Rows that belong together, on one surface with a hairline between them. */
function List({ className, ...props }: React.ComponentProps<"ul">) {
  return <ul data-slot="list" className={cn("surface overflow-hidden", className)} {...props} />
}

/** Any row, with the hairline that sets it apart from the one before. */
function ListItem({ className, ...props }: React.ComponentProps<"li">) {
  return (
    <li
      data-slot="list-row"
      className={cn(
        "relative not-first:before:absolute not-first:before:top-0 not-first:before:right-0 not-first:before:left-4 not-first:before:h-px not-first:before:bg-border",
        className
      )}
      {...props}
    />
  )
}

const row = "flex min-h-13 w-full min-w-0 items-center gap-3.5 px-4 py-2.5 text-left"
const pressed = "transition-colors hover:bg-muted focus-visible:outline-offset-[-2px] active:bg-muted"

/** One row: what it is, what it holds and, when it leads somewhere, where. */
function ListRow({
  icon: RowIcon,
  title,
  detail,
  value,
  href,
  outside = false,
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
  /** Whether it leads to another site, which opens beside this one. */
  outside?: boolean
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
      {href && (outside ? <ArrowUpRightIcon className="-mr-1 text-muted-foreground" /> : <ChevronRightIcon className="-mr-1 text-muted-foreground" />)}
    </>
  )
  return (
    // Under the words of the row before, not under its icon.
    <ListItem className={cn(RowIcon && "not-first:before:left-[50px]", className)}>
      {href ? (
        <Link href={href} className={cn(row, pressed)} {...(outside && { target: "_blank", rel: "noopener noreferrer" })}>
          {content}
        </Link>
      ) : (
        <div className={row}>{content}</div>
      )}
    </ListItem>
  )
}

/** The words above a list. */
function ListTitle({ className, ...props }: React.ComponentProps<"h2">) {
  return <h2 data-slot="list-title" className={cn("px-4 pb-2 text-xs text-muted-foreground", className)} {...props} />
}

/** What a row that is pressed looks like, for a button of its own. */
const listButton = cn(row, pressed, "text-sm")

export { List, ListItem, ListRow, ListTitle, listButton }
