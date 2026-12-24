"use client";

import { useState } from "react";

/**
 * A picture that changes while someone looks at it, such as a card that gets a
 * stamp. The old one stays until the new one is here, and then gives way to it.
 */
export function FollowingPicture({ src, alt, className, ratio }: { src: string; alt: string; className?: string; ratio: string }) {
  const [shown, setShown] = useState(src);
  const [ready, setReady] = useState<string>();
  const changing = src !== shown;
  return (
    <span className="relative block" style={{ aspectRatio: ratio }}>
      {/* eslint-disable @next/next/no-img-element -- the service draws these at the size they are shown */}
      <img src={shown} alt={changing ? "" : alt} className={className} />
      {changing && (
        <img
          key={src}
          src={src}
          alt={alt}
          onLoad={() => setReady(src)}
          onTransitionEnd={() => setShown(src)}
          className={className}
          style={{ position: "absolute", inset: 0, opacity: ready === src ? 1 : 0, transition: "opacity 350ms var(--ease-smooth)" }}
        />
      )}
      {/* eslint-enable @next/next/no-img-element */}
    </span>
  );
}
