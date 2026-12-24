import type { CSSProperties, ReactNode } from "react"
import Link from "next/link"
import { cn } from "cn"

import { ArrowUpRightIcon, ChevronRightIcon, type Icon } from "@/components/icons"
import { Label } from "@/components/ui/label"

/** Rows that belong together, on one surface with a hairline between them. */
function List({ className, ...props }: React.ComponentProps<"ul">) {
  return <ul data-slot="list" className={cn("surface overflow-hidden", className)} {...props} />
}

/** Any row, with the hairline that sets it apart from the one before. It starts under the words, at `inset`. */
function ListItem({ className, inset = 16, style, ...props }: React.ComponentProps<"li"> & { inset?: number }) {
  return (
    <li
      data-slot="list-row"
      className={cn(
        "relative not-first:before:absolute not-first:before:top-0 not-first:before:right-0 not-first:before:left-(--inset) not-first:before:h-px not-first:before:bg-border first:rounded-t-2xl last:rounded-b-2xl",
        className
      )}
      style={{ "--inset": `${inset}px`, ...style } as CSSProperties}
      {...props}
    />
  )
}

const row = "flex min-h-13 w-full min-w-0 items-center gap-3.5 px-4 py-2.5 text-left"
const pressed = "transition-colors hover:bg-muted focus-visible:outline-offset-[-2px] active:bg-muted"

/** One row: what it is, what it holds and, when it leads somewhere, where. */
function ListRow({
  icon: RowIcon,
  picture,
  pictureWidth = 32,
  title,
  detail,
  value,
  href,
  outside = false,
  children,
  className,
}: {
  icon?: Icon
  /** In place of an icon: a face, a logo or a small picture, this many pixels wide. */
  picture?: ReactNode
  pictureWidth?: number
  title: ReactNode
  /** A second line under the title. */
  detail?: ReactNode
  /** At the end of the row, quieter than the title. */
  value?: ReactNode
  href?: string
  /** Whether it leads to another site, which opens beside this one. */
  outside?: boolean
  /** Controls at the end of the row. */
  children?: ReactNode
  className?: string
}) {
  const content = (
    <>
      {RowIcon && <RowIcon className="text-muted-foreground" />}
      {picture}
      <span className="flex min-w-0 flex-1 flex-col">
        <span className="truncate text-sm">{title}</span>
        {detail && <span className="text-xs text-pretty text-muted-foreground">{detail}</span>}
      </span>
      {value && <span className="max-w-[50%] shrink-0 truncate text-sm text-muted-foreground tabular-nums">{value}</span>}
      {children}
      {href && (outside ? <ArrowUpRightIcon className="-mr-1 text-muted-foreground" /> : <ChevronRightIcon className="-mr-1 text-muted-foreground" />)}
    </>
  )
  const lead = RowIcon ? 20 : picture ? pictureWidth : 0
  return (
    <ListItem inset={lead ? 16 + lead + 14 : 16} className={className}>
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

/** The focus of a field without a box, shown by its row. */
const rowFocus =
  "-outline-offset-2 outline-ring has-[[data-slot=row-field]:focus-visible]:outline-2 has-[[data-slot=row-field][aria-invalid=true]]:outline-2 has-[[data-slot=row-field][aria-invalid=true]]:outline-destructive"

/**
 * A row that is a field: its name, and what is typed next to it, without a box
 * of its own. The control is a `RowInput` or a `RowTextarea`, and the whole
 * row shows that it has the focus.
 */
function FieldRow({
  label,
  htmlFor,
  error,
  hint,
  children,
  className,
}: {
  label: string
  htmlFor: string
  error?: string
  hint?: ReactNode
  children: ReactNode
  className?: string
}) {
  return (
    <ListItem className={cn(rowFocus, className)}>
      <div className="grid gap-x-4 px-4 py-2 sm:grid-cols-[10rem_minmax(0,1fr)]">
        {/* Reaches over the whole row, so a press anywhere on it goes to the field. */}
        <Label htmlFor={htmlFor} className="h-fit text-xs after:absolute after:inset-0 font-normal text-muted-foreground sm:py-1.5 sm:text-sm sm:leading-[22px] sm:text-foreground">
          {label}
        </Label>
        <div className="relative flex min-w-0 flex-col">
          {children}
          {error ? (
            <p id={`${htmlFor}-error`} role="alert" className="pb-1 text-xs text-destructive">
              {error}
            </p>
          ) : (
            hint && (
              <p id={`${htmlFor}-hint`} className="pb-1 text-xs text-pretty text-muted-foreground">
                {hint}
              </p>
            )
          )}
        </div>
      </div>
    </ListItem>
  )
}

const rowField = "w-full min-w-0 bg-transparent text-sm outline-none placeholder:text-muted-foreground disabled:opacity-50 pointer-coarse:text-base"

function RowInput({ className, ...props }: React.ComponentProps<"input">) {
  return <input data-slot="row-field" className={cn(rowField, "h-[34px]", className)} {...props} />
}

/** Grows with what is typed. */
function RowTextarea({ className, ...props }: React.ComponentProps<"textarea">) {
  return <textarea data-slot="row-field" className={cn(rowField, "field-sizing-content resize-none py-1.5", className)} {...props} />
}

/** The words above a list. */
function ListTitle({ className, ...props }: React.ComponentProps<"h2">) {
  return <h2 data-slot="list-title" className={cn("px-4 pb-2 text-xs text-muted-foreground", className)} {...props} />
}

/** The words under a list, for what its rows leave out. */
function ListNote({ className, ...props }: React.ComponentProps<"p">) {
  return <p data-slot="list-note" className={cn("px-4 pt-2 text-xs text-pretty text-muted-foreground", className)} {...props} />
}

/** Lists of one page that are about different things, each under its name. */
function ListGroup({ title, className, children }: { title?: string; className?: string; children: ReactNode }) {
  return (
    <section data-slot="list-group" className={cn("flex min-w-0 flex-col", className)}>
      {title && <h2 className="px-4 pb-2.5 text-base font-semibold">{title}</h2>}
      {children}
    </section>
  )
}

/** What a row that is pressed looks like, for a button of its own. */
const listButton = cn(row, pressed, "text-sm")

export { FieldRow, List, ListGroup, ListItem, ListNote, ListRow, ListTitle, RowInput, RowTextarea, listButton, rowFocus }
