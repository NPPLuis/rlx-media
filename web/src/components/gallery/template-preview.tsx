"use client";

import dynamic from "next/dynamic";

import { withoutBrandFonts, type Scene } from "@/lib/design/scene";
import { cn } from "@/lib/utils";

const SceneView = dynamic(() => import("./scene-view").then((m) => m.SceneView), { ssr: false });

/**
 * A template's artboard at its own proportions, centered in a square frame.
 * Without a scene (a document too large to send for a thumbnail) it shows an
 * empty artboard of the right shape.
 */
export function TemplatePreview({
  scene,
  width,
  height,
  className,
  inset = "inset-6",
  brandFonts = false,
}: {
  scene: Scene | null;
  width: number;
  height: number;
  /** Classes of the square frame. */
  className?: string;
  /** The space between the frame and the artboard, as Tailwind `inset-*` classes. */
  inset?: string;
  /** Draws texts in the brand's fonts, for pages only the brand's people see. The gallery shows the fallback to everyone. */
  brandFonts?: boolean;
}) {
  const wide = width >= height;
  return (
    <span className={cn("relative block aspect-square w-full rounded-xl bg-muted/50", className)}>
      <span className={cn("absolute flex items-center justify-center", inset)}>
        <span
          className="block overflow-hidden rounded-sm bg-foreground/10 ring-1 ring-foreground/15"
          style={{
            width: wide ? "100%" : `${(width / height) * 100}%`,
            height: wide ? `${(height / width) * 100}%` : "100%",
          }}
        >
          {scene && <SceneView scene={brandFonts ? scene : withoutBrandFonts(scene)} />}
        </span>
      </span>
    </span>
  );
}
