import * as React from "react"
import { Input as InputPrimitive } from "@base-ui/react/input"
import { cn } from "cn"

/** What every field looks like: text, a choice, several lines. */
const fieldBox =
  "rounded-lg bg-field text-sm inset-ring inset-ring-input transition-[box-shadow] placeholder:text-muted-foreground focus-visible:ring-4 focus-visible:ring-ring/20 focus-visible:outline-none focus-visible:inset-ring-2 focus-visible:inset-ring-ring disabled:cursor-not-allowed disabled:opacity-50 aria-invalid:inset-ring-2 aria-invalid:inset-ring-destructive aria-invalid:focus-visible:ring-destructive/20 pointer-coarse:text-base"

function Input({ className, type, ...props }: React.ComponentProps<"input">) {
  return (
    <InputPrimitive
      type={type}
      data-slot="input"
      className={cn(
        fieldBox,
        "h-9 w-full min-w-0 px-3 file:mr-3 file:h-full file:border-0 file:bg-transparent file:text-sm file:font-medium file:text-link pointer-coarse:h-11",
        className
      )}
      {...props}
    />
  )
}

export { Input, fieldBox }
