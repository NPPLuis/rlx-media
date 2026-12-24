import * as React from "react"
import { cn } from "cn"

import { fieldBox } from "@/components/ui/input"

function Textarea({ className, ...props }: React.ComponentProps<"textarea">) {
  return (
    <textarea
      data-slot="textarea"
      className={cn(fieldBox, "flex field-sizing-content min-h-20 w-full px-3 py-2", className)}
      {...props}
    />
  )
}

export { Textarea }
