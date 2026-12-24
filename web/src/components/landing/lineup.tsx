"use client";

import type { ReactNode } from "react";

import { cn } from "@/lib/utils";

import { useExample } from "./example";
import type { Example } from "./examples";
import { Film, Logo, Phone, Post, Story } from "./objects";

/**
 * One brand and what is made from it, side by side on a shelf. Sizes are parts
 * of its width, so it keeps its proportions. Above phone width it can be given
 * less height than it asks for, and the shelf gets as wide as that allows.
 */
export function Lineup({ className }: { className?: string }) {
  const of = useExample();
  return (
    <div className={cn("w-full sm:@container-size sm:aspect-[1200/560] sm:min-h-0", className)}>
      <div
        role="img"
        aria-label={`Made from the colors of ${of.name}: its logo, a story, a post, a loyalty card on a phone and a video`}
        className="@container relative left-1/2 aspect-[1200/560] w-[max(100%,52rem)] -translate-x-[51.5%] sm:w-[min(100cqw,100cqh*1200/560)] sm:-translate-x-1/2"
      >
        <Thing left={1} width={19} ratio="1 / 1" className="rounded-[1.4cqw]">
          <Post of={of} />
        </Thing>
        <Thing left={5.5} width={10} bottom={40.7} ratio="1 / 1" className="rounded-[2.2cqw]">
          <Logo of={of} />
        </Thing>
        <Thing left={22.5} width={18} ratio="270 / 480" className="rounded-[1.6cqw]">
          <Story of={of} />
        </Thing>
        <Thing left={43} width={21.8} ratio="300 / 620" className="rounded-[3.95cqw]">
          <Phone of={of} />
        </Thing>
        <Thing left={67.5} width={31.5} className="rounded-[1.6cqw] bg-card">
          <div className="aspect-video">
            <Film of={of} />
          </div>
          <Tracks of={of} className="h-[8.4cqw]" />
        </Thing>
        <Chips of={of} />
      </div>
    </div>
  );
}

function Thing({ left, width, bottom = 0, ratio, className, children }: { left: number; width: number; bottom?: number; ratio?: string; className: string; children: ReactNode }) {
  return (
    <div className="absolute drop-shadow-object" style={{ left: `${left}%`, width: `${width}%`, bottom: `${bottom}%`, aspectRatio: ratio }}>
      <div className={cn("size-full overflow-hidden inset-ring inset-ring-border", className)}>{children}</div>
    </div>
  );
}

/** The brand's colors, standing on the video like tiles. */
function Chips({ of }: { of: Example }) {
  return (
    <div className="absolute flex gap-[0.9cqw] drop-shadow-object" style={{ left: "71%", bottom: "56%" }}>
      {[of.dark, of.light, of.accent, of.extra].map((hex, i) => (
        <span key={i} className="h-[7.4cqw] w-[4.9cqw] rounded-[0.9cqw] inset-ring inset-ring-border transition-colors duration-350" style={{ backgroundColor: hex }} />
      ))}
    </div>
  );
}

type Clip = { from: number; to: number; color: string; label?: string };

/** The tracks of the video editor: pictures, a text and sound, with the playhead over them. */
export function Tracks({ of, className, at = 44 }: { of: Example; className?: string; at?: number }) {
  const pictures: Clip[] = [
    { from: 0, to: 30, color: of.dark },
    { from: 30.8, to: 62, color: of.extra },
    { from: 62.8, to: 100, color: of.accent },
  ];
  return (
    // Its parts are sized by its height, small on the shelf and large further down the page.
    <div className={cn("@container-size", className)}>
      <div className="relative mx-[14cqh] my-[13cqh] grid h-[74cqh] grid-rows-[1.5fr_1fr_1fr] gap-[6cqh]">
        <div className="relative">
          {pictures.map((clip) => (
            <span key={clip.from} className="absolute inset-y-0 rounded-[7cqh] inset-ring inset-ring-border transition-colors duration-350" style={{ left: `${clip.from}%`, right: `${100 - clip.to}%`, backgroundColor: clip.color }} />
          ))}
        </div>
        <div className="relative">
          <span className="absolute inset-y-0 rounded-[6cqh] inset-ring inset-ring-border transition-colors duration-350" style={{ left: "8%", right: "62%", backgroundColor: of.light }} />
          <span className="absolute inset-y-0 rounded-[6cqh] inset-ring inset-ring-border transition-colors duration-350" style={{ left: "52%", right: "20%", backgroundColor: of.light }} />
        </div>
        <div className="relative rounded-[6cqh] bg-muted">
          <Wave />
        </div>
        <span className="absolute -inset-y-[5cqh] w-[max(1.5px,1.2cqh)] -translate-x-1/2 rounded-full bg-primary before:absolute before:top-0 before:left-1/2 before:size-[max(6px,9cqh)] before:-translate-1/2 before:rounded-full before:bg-primary" style={{ left: `${at}%` }} />
      </div>
    </div>
  );
}

// The loudness of a sound, the same on the server and in the browser.
const loudness = Array.from({ length: 90 }, (_, i) => 0.16 + 0.78 * Math.abs(Math.sin(i * 0.41) * Math.cos(i * 0.13 + 0.6)) * (0.6 + 0.4 * Math.abs(Math.sin(i * 1.9))));

function Wave() {
  return (
    <svg viewBox="0 0 900 100" preserveAspectRatio="none" aria-hidden="true" className="absolute inset-x-[1%] inset-y-[14%] h-[72%] w-[98%] fill-muted-foreground">
      {loudness.map((v, i) => (
        <rect key={i} x={i * 10 + 2} y={Number((50 - v * 50).toFixed(2))} width="5" height={Number((v * 100).toFixed(2))} rx="2.5" />
      ))}
    </svg>
  );
}
