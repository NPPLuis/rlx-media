import { cn } from "cn"

/** Holds the place of what is loading. It stands still: nothing in the app loops. */
function Skeleton({ className, ...props }: React.ComponentProps<"div">) {
  return (
    <div
      data-slot="skeleton"
      className={cn("rounded-lg bg-muted", className)}
      {...props}
    />
  )
}

export { Skeleton }
