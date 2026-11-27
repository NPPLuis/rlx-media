"use client";

import { useEffect, useId, useRef, useState, type ReactNode } from "react";

type Line = {
  d: string;
  from: [number, number];
  to: [number, number];
};

type Props = {
  core: ReactNode;
  left: ReactNode[];
  right: ReactNode[];
};

/**
 * Lays out the brand card with the tool cards on either side and, on wide
 * screens, draws a curve from the brand to each tool. The curves are measured
 * from the real card positions, so they stay attached at any width.
 */
export function Constellation({ core, left, right }: Props) {
  const id = useId();
  const stage = useRef<HTMLDivElement>(null);
  const coreEl = useRef<HTMLDivElement>(null);
  const satellites = useRef<(HTMLDivElement | null)[]>([]);
  const [lines, setLines] = useState<Line[]>([]);

  useEffect(() => {
    const stageNode = stage.current;
    const coreNode = coreEl.current;
    if (!stageNode || !coreNode) return;

    const measure = () => {
      const s = stageNode.getBoundingClientRect();
      const c = coreNode.getBoundingClientRect();
      const coreX = c.left + c.width / 2;
      const coreY = c.top + c.height / 2;

      const next: Line[] = [];
      for (const el of satellites.current) {
        if (!el) continue;
        const r = el.getBoundingClientRect();
        const isLeft = r.left + r.width / 2 < coreX;

        const endX = (isLeft ? r.right : r.left) - s.left;
        const endY = r.top + r.height / 2 - s.top;
        const startX = (isLeft ? c.left : c.right) - s.left;
        // Leave the brand card a little above or below its middle, towards
        // the tool, so the two curves on one side do not start on one point.
        const lean = Math.max(-0.3, Math.min(0.3, ((r.top + r.height / 2 - coreY) / c.height) * 0.4));
        const startY = coreY - s.top + lean * c.height;

        const pull = (endX - startX) * 0.55;
        next.push({
          d: `M ${startX} ${startY} C ${startX + pull} ${startY}, ${endX - pull} ${endY}, ${endX} ${endY}`,
          from: [startX, startY],
          to: [endX, endY],
        });
      }
      setLines(next);
    };

    const observer = new ResizeObserver(measure);
    observer.observe(stageNode);
    observer.observe(coreNode);
    for (const el of satellites.current) {
      if (el) observer.observe(el);
    }
    document.fonts?.ready.then(measure);
    return () => observer.disconnect();
  }, []);

  const column = (cards: ReactNode[], offset: number) =>
    cards.map((card, i) => (
      <div
        key={i}
        ref={(el) => {
          satellites.current[offset + i] = el;
        }}
      >
        {card}
      </div>
    ));

  return (
    <div
      ref={stage}
      className="relative mx-auto grid max-w-6xl gap-4 lg:grid-cols-[minmax(0,17rem)_minmax(0,1fr)_minmax(0,17rem)] lg:items-center lg:gap-x-20"
    >
      <svg
        aria-hidden="true"
        className="pointer-events-none absolute inset-0 hidden h-full w-full overflow-visible lg:block"
      >
        <defs>
          {lines.map((line, i) => (
            <linearGradient
              key={i}
              id={`${id}-${i}`}
              gradientUnits="userSpaceOnUse"
              x1={line.from[0]}
              y1={line.from[1]}
              x2={line.to[0]}
              y2={line.to[1]}
            >
              <stop offset="0" stopColor="#c9b8a0" stopOpacity="0.9" />
              <stop offset="1" stopColor="#a78b71" stopOpacity="0.35" />
            </linearGradient>
          ))}
        </defs>
        {lines.map((line, i) => (
          <g key={i}>
            <path
              className="node-line"
              d={line.d}
              pathLength={1}
              stroke={`url(#${id}-${i})`}
              style={{ "--d": `${i * 0.9}s` } as React.CSSProperties}
            />
            <path className="node-flow" d={line.d} />
            <circle className="node-dot" cx={line.from[0]} cy={line.from[1]} r="3.5" />
            <circle className="node-dot" cx={line.to[0]} cy={line.to[1]} r="3" opacity="0.6" />
          </g>
        ))}
      </svg>

      <div className="order-2 grid grid-cols-1 gap-4 sm:grid-cols-2 lg:order-1 lg:grid-cols-1 lg:gap-14">
        {column(left, 0)}
      </div>
      <div ref={coreEl} className="relative order-1 lg:order-2">
        {core}
      </div>
      <div className="order-3 grid grid-cols-1 gap-4 sm:grid-cols-2 lg:grid-cols-1 lg:gap-14">
        {column(right, left.length)}
      </div>
    </div>
  );
}
