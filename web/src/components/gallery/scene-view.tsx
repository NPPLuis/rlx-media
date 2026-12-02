"use client";

import { useId } from "react";

import { NodeView } from "@/components/design/editor/node-view";
import type { Scene } from "@/lib/design/scene";
import "@/components/design/editor/design.css";

/** A design drawn as one SVG that fills its box. Text is measured, so it renders in the browser only. */
export function SceneView({ scene }: { scene: Scene }) {
  const clip = useId();
  return (
    <svg viewBox={`0 0 ${scene.width} ${scene.height}`} className="block size-full" aria-hidden="true">
      <defs>
        <clipPath id={clip}>
          <rect width={scene.width} height={scene.height} />
        </clipPath>
      </defs>
      <rect width={scene.width} height={scene.height} fill={scene.background} />
      <g clipPath={`url(#${clip})`}>
        {scene.nodes.map((node) => (
          <NodeView key={node.id} node={node} />
        ))}
      </g>
    </svg>
  );
}
