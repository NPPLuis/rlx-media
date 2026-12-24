import type { BrandColor } from "@/lib/brands/api";
import { readableOn } from "@/lib/loyalty/looks";

/** The brand's colors as one object: side by side, or one above the other on a phone. */
export function Palette({ colors }: { colors: BrandColor[] }) {
  return (
    <ul className="relative flex flex-col overflow-hidden rounded-2xl after:pointer-events-none after:absolute after:inset-0 after:rounded-2xl after:inset-ring after:inset-ring-border sm:h-72 sm:flex-row">
      {colors.map((color, i) => (
        <li
          key={`${color.hex}-${i}`}
          className="flex min-w-0 flex-1 items-center justify-between gap-3 px-5 py-6 sm:flex-col sm:items-start sm:justify-end sm:gap-0"
          style={{ backgroundColor: color.hex, color: readableOn(color.hex) }}
        >
          <span className="max-w-full truncate text-sm font-medium">{color.name}</span>
          <span className="text-xs tabular-nums">{color.hex.toUpperCase()}</span>
        </li>
      ))}
    </ul>
  );
}
