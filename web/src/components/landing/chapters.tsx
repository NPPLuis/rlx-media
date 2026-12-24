"use client";

import { useState, type ReactNode } from "react";

import { CircleIcon, ImageIcon, PenToolIcon, PlayIcon, PointerIcon, SlashIcon, SquareIcon, TypeIcon, type Icon } from "@/components/icons";
import { Button } from "@/components/ui/button";
import { cn } from "@/lib/utils";

import { useExample } from "./example";
import { Tracks } from "./lineup";
import { Film, Logo, Stamps, Story } from "./objects";

function Words({ title, children, className }: { title: string; children: ReactNode; className?: string }) {
  return (
    <div className={cn("flex flex-col items-start gap-4", className)}>
      <h2 className="text-3xl font-semibold text-balance sm:text-4xl">{title}</h2>
      <p className="max-w-md text-base text-pretty text-muted-foreground sm:text-lg">{children}</p>
    </div>
  );
}

const chapter = "mx-auto grid w-full max-w-300 items-center gap-x-16 gap-y-10 px-5 py-20 sm:px-8 lg:py-28";

/** What the apps do, shown on the example brand that is chosen above. */
export function Chapters() {
  return (
    <>
      <section className={cn(chapter, "lg:grid-cols-[minmax(0,4fr)_minmax(0,7fr)]")}>
        <Words title="Draw it in the brand's own colors">
          Design is a vector editor with shapes, the pen, text, the brand&apos;s images and layers. It exports PNG and SVG and keeps every
          version
        </Words>
        <Editor />
      </section>
      <section className={cn(chapter, "lg:grid-cols-[minmax(0,7fr)_minmax(0,4fr)]")}>
        <Player />
        <Words title="Cut its videos in the browser" className="max-lg:order-first">
          Video is a timeline with many tracks for the brand&apos;s clips, sound and images, with cuts, texts, transitions and fades. It
          renders an MP4 into the brand&apos;s files
        </Words>
        <Timeline />
      </section>
      <section className={cn(chapter, "lg:grid-cols-[minmax(0,4fr)_minmax(0,7fr)]")}>
        <LoyaltyCard />
      </section>
    </>
  );
}

const tools: Icon[] = [PointerIcon, SquareIcon, CircleIcon, SlashIcon, PenToolIcon, TypeIcon, ImageIcon];

/** The Design app with a story open and its title selected. */
function Editor() {
  const of = useExample();
  return (
    <div role="img" aria-label="The Design app with a story of the brand open" className="surface relative aspect-4/3 overflow-hidden sm:aspect-16/11">
      <div className="absolute inset-y-[7%] left-1/2 aspect-[270/480] -translate-x-1/2 drop-shadow-object sm:left-[46%]">
        <div className="size-full overflow-hidden">
          <Story of={of} />
        </div>
        <span className="absolute top-[62.5%] left-[7%] h-[21%] w-[60%] border-[1.5px] border-primary">
          {["-top-1 -left-1", "-top-1 -right-1", "-bottom-1 -left-1", "-bottom-1 -right-1"].map((corner) => (
            <span key={corner} className={cn("absolute size-2 border-[1.5px] border-primary bg-white", corner)} />
          ))}
        </span>
      </div>
      <div className="absolute top-1/2 left-4 flex -translate-y-1/2 flex-col gap-0.5 rounded-xl bg-popover p-1 shadow-float sm:left-5">
        {tools.map((Tool, i) => (
          <span key={i} className={cn("flex size-8 items-center justify-center rounded-lg", Tool === TypeIcon && "bg-primary text-primary-foreground")}>
            <Tool />
          </span>
        ))}
      </div>
      <div className="absolute top-5 right-5 hidden w-44 flex-col gap-3 rounded-xl bg-popover p-3.5 text-xs shadow-float sm:flex">
        <p className="font-medium">Text</p>
        <p className="flex justify-between">
          <span className="text-muted-foreground">Size</span>
          <span className="tabular-nums">184</span>
        </p>
        <p className="flex items-center justify-between">
          <span className="text-muted-foreground">Color</span>
          <span className="flex gap-1.5">
            {[of.dark, of.light, of.accent, of.extra].map((hex) => (
              <span
                key={hex}
                className={cn(
                  "size-5 rounded-full inset-ring inset-ring-border transition-colors duration-350",
                  hex === (of.id === "northwind" ? of.dark : of.light) && "ring-2 ring-primary ring-offset-1 ring-offset-popover",
                )}
                style={{ backgroundColor: hex }}
              />
            ))}
          </span>
        </p>
      </div>
    </div>
  );
}

function Player() {
  const of = useExample();
  return (
    <div role="img" aria-label={`A video of ${of.name}`} className="relative aspect-video overflow-hidden rounded-2xl">
      <Film of={of} />
      <span className="absolute right-5 bottom-5 flex size-11 items-center justify-center rounded-full bg-popover text-popover-foreground shadow-float">
        <PlayIcon />
      </span>
    </div>
  );
}

function Timeline() {
  const of = useExample();
  return (
    <div role="img" aria-label="Its timeline, with pictures, texts and sound" className="surface overflow-hidden lg:col-span-2">
      <Tracks of={of} className="h-32 sm:h-44" at={38} />
    </div>
  );
}

/** A card that takes stamps, the way the counter gives them. */
function LoyaltyCard() {
  const of = useExample();
  // Of one brand: another one starts with its own.
  const [added, setAdded] = useState<{ brand: string; stamps: number }>({ brand: of.id, stamps: of.card.filled });
  const filled = added.brand === of.id ? added.stamps : of.card.filled;
  const full = filled >= of.card.stamps;
  return (
    <>
      <div className="flex flex-col items-start gap-7">
        <Words title="Give customers a stamp card">
          Loyalty is a stamp card in the brand&apos;s look. Customers take it from a poster, without an app or an account, and it changes on
          their phone when the counter stamps it
        </Words>
        <Button size="lg" onClick={() => setAdded({ brand: of.id, stamps: full ? 0 : filled + 1 })}>
          {full ? "Start again" : "Add a stamp"}
        </Button>
      </div>
      <div
        className="flex aspect-[1.586] w-full flex-col justify-between rounded-3xl p-5 drop-shadow-object transition-colors duration-350 sm:p-9"
        style={{ backgroundColor: of.dark, color: of.light }}
      >
        <div className="flex items-center gap-3 sm:gap-4">
          <span className="block size-10 overflow-hidden rounded-lg sm:size-14 sm:rounded-xl">
            <Logo of={of} />
          </span>
          <div className="min-w-0">
            <p className="truncate text-xs opacity-80 sm:text-sm">{of.name}</p>
            <p className="truncate text-sm font-semibold sm:text-lg">{of.card.name}</p>
          </div>
        </div>
        <svg viewBox="0 0 256 98" aria-hidden="true" className="mx-auto block w-[74%] [&_*]:transition-[fill,stroke] [&_*]:duration-350">
          <Stamps of={of} filled={filled} />
        </svg>
        <div aria-live="polite" className="flex items-end justify-between gap-4">
          <p className="text-base font-semibold tabular-nums sm:text-xl">
            {filled} of {of.card.stamps} stamps
          </p>
          <p className="text-right text-xs sm:text-sm">{full ? `Earned: ${of.card.reward.toLowerCase()}` : of.card.reward}</p>
        </div>
      </div>
    </>
  );
}
