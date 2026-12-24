"use client";

import { useEffect, useRef, useState } from "react";

/**
 * How much something has to be scaled to fill the room it is given, at most
 * `most` times its own size. Null until both are measured.
 */
export function useFit(most: number) {
  const room = useRef<HTMLDivElement>(null);
  const object = useRef<HTMLDivElement>(null);
  const [scale, setScale] = useState<number | null>(null);
  useEffect(() => {
    if (!room.current || !object.current) return;
    const around = room.current;
    const inside = object.current;
    // Both callbacks run once on observe, so this is also the first measure.
    const observer = new ResizeObserver(() =>
      setScale(Math.min(most, around.clientWidth / inside.offsetWidth, around.clientHeight / inside.offsetHeight)),
    );
    observer.observe(around);
    observer.observe(inside);
    return () => observer.disconnect();
  }, [most]);
  return { room, object, scale };
}
