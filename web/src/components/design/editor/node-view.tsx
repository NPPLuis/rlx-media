"use client";

import { memo } from "react";

import { fontStacks, pathData, wrapText, type DesignNode, type Paint, type TextNode } from "@/lib/design/scene";

import { measure } from "./state";

const paint = (p: Paint) => p ?? "none";

/** The URL the editor and the export load a brand file from. */
export const imageUrl = (brandId: string, resourceId: string) => `/dashboard/brands/${brandId}/files/${resourceId}`;

function TextLines({ node }: { node: TextNode }) {
  const lines = wrapText(node, measure);
  const lineBox = node.fontSize * node.lineHeight;
  // Roughly where the baseline of a line sits inside its line box.
  const baseline = (lineBox - node.fontSize) / 2 + node.fontSize * 0.8;
  const anchor = node.align === "center" ? "middle" : node.align === "right" ? "end" : "start";
  const x = node.align === "center" ? node.width / 2 : node.align === "right" ? node.width : 0;
  return (
    <text
      fill={paint(node.fill)}
      fontFamily={fontStacks[node.fontFamily]}
      fontSize={node.fontSize}
      fontWeight={node.fontWeight}
      textAnchor={anchor}
      style={{ whiteSpace: "pre" }}
    >
      {lines.map((line, i) => (
        <tspan key={i} x={x} y={baseline + i * lineBox}>
          {line || " "}
        </tspan>
      ))}
    </text>
  );
}

function Shape({ node }: { node: DesignNode }) {
  switch (node.type) {
    case "rect":
      return (
        <rect
          width={node.width}
          height={node.height}
          rx={Math.min(node.radius, node.width / 2, node.height / 2)}
          fill={paint(node.fill)}
          stroke={paint(node.stroke)}
          strokeWidth={node.stroke ? node.strokeWidth : 0}
        />
      );
    case "ellipse":
      return (
        <ellipse
          cx={node.width / 2}
          cy={node.height / 2}
          rx={node.width / 2}
          ry={node.height / 2}
          fill={paint(node.fill)}
          stroke={paint(node.stroke)}
          strokeWidth={node.stroke ? node.strokeWidth : 0}
        />
      );
    case "path":
      return (
        <path
          d={pathData(node.points, node.closed, node.width, node.height)}
          fill={node.closed ? paint(node.fill) : "none"}
          stroke={paint(node.stroke)}
          strokeWidth={node.stroke ? node.strokeWidth : 0}
          strokeLinecap="round"
          strokeLinejoin="round"
        />
      );
    case "text":
      return <TextLines node={node} />;
    case "image":
      return (
        <image
          href={imageUrl(node.brandId, node.resourceId)}
          width={node.width}
          height={node.height}
          preserveAspectRatio="none"
        />
      );
  }
}

/** One node, placed and rotated. `data-node-id` lets the canvas find what was clicked. */
export const NodeView = memo(function NodeView({ node }: { node: DesignNode }) {
  if (!node.visible) return null;
  return (
    <g
      data-node-id={node.id}
      transform={`translate(${node.x} ${node.y}) rotate(${node.rotation} ${node.width / 2} ${node.height / 2})`}
      opacity={node.opacity}
    >
      {/* An invisible box behind the shape, so thin strokes and empty shapes are still easy to grab. */}
      <rect width={node.width} height={node.height} fill="transparent" data-hit="" />
      <Shape node={node} />
    </g>
  );
});
