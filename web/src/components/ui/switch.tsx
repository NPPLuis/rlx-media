"use client"

import { Switch as SwitchPrimitive } from "@base-ui/react/switch"
import { cn } from "cn"

function Switch({
  className,
  size = "default",
  ...props
}: SwitchPrimitive.Root.Props & {
  size?: "sm" | "default"
}) {
  return (
    <SwitchPrimitive.Root
      data-slot="switch"
      data-size={size}
      className={cn(
        "peer group/switch relative inline-flex h-[26px] w-11 shrink-0 items-center rounded-full bg-secondary-press p-0.5 transition-colors after:absolute after:-inset-x-2 after:-inset-y-[9px] data-checked:bg-primary data-disabled:cursor-not-allowed data-disabled:opacity-50 data-[size=sm]:h-5 data-[size=sm]:w-[34px]",
        className
      )}
      {...props}
    >
      <SwitchPrimitive.Thumb
        data-slot="switch-thumb"
        className="pointer-events-none block size-[22px] rounded-full bg-white shadow-[0_1px_3px_rgb(0_0_0/0.2)] transition-transform group-data-[size=sm]/switch:size-4 data-checked:translate-x-[18px] group-data-[size=sm]/switch:data-checked:translate-x-3.5"
      />
    </SwitchPrimitive.Root>
  )
}

export { Switch }
