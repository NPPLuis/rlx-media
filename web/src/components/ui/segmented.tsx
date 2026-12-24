import type { ReactNode } from "react"
import { cn } from "cn"

/** A choice between a few things that are all in sight. The knob slides to the one that is pressed. */
function Segmented<T extends string>({
  id,
  value,
  options,
  onChange,
  className,
  ...name
}: {
  /** Of the first segment, for a form that sends the focus there. */
  id?: string
  value: T
  /** `shown` takes the place of the label, such as an icon. */
  options: { value: T; label: string; shown?: ReactNode }[]
  onChange: (value: T) => void
  className?: string
} & ({ "aria-label": string } | { "aria-labelledby": string })) {
  const chosen = options.findIndex((option) => option.value === value)
  return (
    <div
      role="group"
      data-slot="segmented"
      className={cn("relative isolate grid h-9 auto-cols-fr grid-flow-col rounded-lg bg-muted p-1 pointer-coarse:h-11", className)}
      {...name}
    >
      {chosen >= 0 && (
        <span
          aria-hidden="true"
          className="absolute inset-y-1 left-1 -z-10 rounded-md bg-thumb shadow-[0_1px_3px_rgb(0_0_0/0.12)] transition-transform duration-280"
          style={{ width: `calc((100% - 8px) / ${options.length})`, transform: `translateX(${chosen * 100}%)` }}
        />
      )}
      {options.map((option, i) => (
        <button
          key={option.value}
          id={i === 0 ? id : undefined}
          type="button"
          aria-pressed={option.value === value}
          aria-label={option.shown ? option.label : undefined}
          title={option.shown ? option.label : undefined}
          onClick={() => onChange(option.value)}
          className="flex min-w-0 items-center justify-center rounded-md px-1.5 text-xs font-medium whitespace-nowrap"
        >
          {option.shown ?? <span className="truncate">{option.label}</span>}
        </button>
      ))}
    </div>
  )
}

export { Segmented }
