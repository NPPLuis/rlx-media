"use client";

import { useEffect, useRef, useState } from "react";
import dynamic from "next/dynamic";

import { ArtFrame } from "@/components/art/art-frame";
import { withoutBrandFonts, type Scene } from "@/lib/design/scene";

const SceneView = dynamic(() => import("./scene-view").then((m) => m.SceneView), { ssr: false });

/**
 * A design or a template, drawn at its own proportions once it comes near the
 * screen. Without a scene (a document too large to send for a thumbnail) it is
 * an empty sheet of the right shape.
 */
export function TemplatePreview({
  scene,
  width,
  height,
  className,
  inset,
  brandFonts = false,
}: {
  scene: Scene | null;
  width: number;
  height: number;
  /** Classes of the frame, for other proportions than 4 by 3. */
  className?: string;
  /** The space between the frame and the sheet, as Tailwind `inset-*` classes. */
  inset?: string;
  /** Draws texts in the brand's fonts, for pages only the brand's people see. The gallery shows the fallback to everyone. */
  brandFonts?: boolean;
}) {
  return (
    <ArtFrame width={width} height={height} className={className} inset={inset}>
      {scene && <Near scene={brandFonts ? scene : withoutBrandFonts(scene)} />}
    </ArtFrame>
  );
}

function Near({ scene }: { scene: Scene }) {
  const place = useRef<HTMLSpanElement>(null);
  const [near, setNear] = useState(false);
  useEffect(() => {
    if (!place.current) return;
    const observer = new IntersectionObserver(([entry]) => entry.isIntersecting && setNear(true), { rootMargin: "300px" });
    observer.observe(place.current);
    return () => observer.disconnect();
  }, []);
  return (
    <span ref={place} className="block size-full">
      {near && <SceneView scene={scene} />}
    </span>
  );
}
