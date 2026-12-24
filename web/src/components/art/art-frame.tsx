import type { ReactNode } from "react";

import { cn } from "@/lib/utils";

/**
 * A design or a video at its own proportions, as large as the frame around it
 * allows. Without children it is an empty sheet of the right shape.
 */
export function ArtFrame({
  width,
  height,
  className,
  inset = "inset-[9%]",
  children,
}: {
  width: number;
  height: number;
  /** Classes of the frame, for other proportions than 4 by 3. */
  className?: string;
  /** The room between the frame and the piece, as Tailwind `inset-*` classes. */
  inset?: string;
  children?: ReactNode;
}) {
  return (
    <span className={cn("surface relative block aspect-4/3 w-full overflow-hidden", className)}>
      <span className={cn("absolute flex items-center justify-center [container-type:size]", inset)}>
        <span
          className="block overflow-hidden rounded-xs bg-muted shadow-art"
          style={{ aspectRatio: `${width} / ${height}`, width: `min(100cqw, calc(100cqh * ${width / height}))` }}
        >
          {children}
        </span>
      </span>
    </span>
  );
}
