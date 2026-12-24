import { Button as ButtonPrimitive } from "@base-ui/react/button"
import { cva, type VariantProps } from "class-variance-authority"
import { cn } from "cn"

// The small sizes are for editors. On a phone their touch area reaches 44px.
const buttonVariants = cva(
  "group/button relative inline-flex shrink-0 items-center justify-center gap-1.5 rounded-lg font-medium whitespace-nowrap transition-[background-color,color,opacity,scale] select-none active:not-aria-[haspopup]:scale-[0.97] disabled:pointer-events-none disabled:opacity-40 [&_svg]:pointer-events-none",
  {
    variants: {
      variant: {
        default: "bg-primary text-primary-foreground hover:bg-primary-press",
        outline: "bg-secondary text-secondary-foreground hover:bg-secondary-press aria-expanded:bg-secondary-press",
        secondary: "bg-secondary text-secondary-foreground hover:bg-secondary-press aria-expanded:bg-secondary-press",
        ghost: "hover:bg-muted aria-expanded:bg-muted",
        destructive: "bg-destructive/10 text-destructive hover:bg-destructive/20 dark:bg-destructive/16 dark:hover:bg-destructive/26",
        link: "text-link underline-offset-4 hover:underline",
      },
      size: {
        default:
          "h-9 px-4 text-sm has-data-[icon=inline-end]:pr-3 has-data-[icon=inline-start]:pl-3 pointer-coarse:h-11",
        xs: "h-7 rounded-md px-2.5 text-xs has-data-[icon=inline-start]:pl-1.5 pointer-coarse:after:absolute pointer-coarse:after:-inset-2",
        sm: "h-8 px-3 text-xs has-data-[icon=inline-end]:pr-2 has-data-[icon=inline-start]:pl-2 pointer-coarse:after:absolute pointer-coarse:after:-inset-1.5",
        lg: "h-11 px-5 text-base has-data-[icon=inline-end]:pr-4 has-data-[icon=inline-start]:pl-4",
        icon: "size-9 pointer-coarse:size-11",
        "icon-xs": "size-7 rounded-md pointer-coarse:after:absolute pointer-coarse:after:-inset-2",
        "icon-sm": "size-8 pointer-coarse:after:absolute pointer-coarse:after:-inset-1.5",
        "icon-lg": "size-11",
      },
    },
    defaultVariants: {
      variant: "default",
      size: "default",
    },
  }
)

function Button({
  className,
  variant = "default",
  size = "default",
  ...props
}: ButtonPrimitive.Props & VariantProps<typeof buttonVariants>) {
  return (
    <ButtonPrimitive
      data-slot="button"
      className={cn(buttonVariants({ variant, size, className }))}
      {...props}
    />
  )
}

export { Button, buttonVariants }
