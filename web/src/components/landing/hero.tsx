import type { CSSProperties, ReactNode } from "react";
import Link from "next/link";

import { Constellation } from "./constellation";

// The sample brand shown in the hero. The tool previews reuse its colors, so
// the picture says the same thing as the headline.
const brand = {
  cream: "#e8d5b7",
  gold: "#a78b71",
  rust: "#b8552f",
  moss: "#6f7148",
  umber: "#4a3226",
};

const delay = (ms: number) => ({ "--d": `${ms}ms` }) as CSSProperties;

export function Hero() {
  return (
    <section className="relative px-6 pt-32 pb-24 sm:pt-36 lg:px-12 lg:pb-32">
      <div className="mx-auto max-w-5xl text-center">
        <h1 className="font-display text-[clamp(2.5rem,8vw,5.5rem)] leading-[1.02] italic">
          <span className="reveal block">Save your brand once.</span>
          <span className="reveal block text-gold" style={delay(120)}>
            Create everything from it.
          </span>
        </h1>
        <p
          className="reveal mx-auto mt-8 max-w-xl text-base leading-relaxed text-gray-400 sm:text-lg"
          style={delay(240)}
        >
          rlx media is one web app with a video editor, an illustration editor and generative AI.
          All of them already know your logos, colors, fonts and tone.
        </p>
        <div
          className="reveal mt-10 flex flex-col items-center justify-center gap-3 sm:flex-row sm:gap-4"
          style={delay(340)}
        >
          <Link
            href="/register"
            className="w-full rounded-full bg-white px-8 py-3.5 text-sm font-semibold text-black transition-colors duration-300 ease-smooth hover:bg-gold-pale sm:w-auto"
          >
            Create account
          </Link>
          <a
            href="#features"
            className="w-full rounded-full border border-white/20 px-8 py-3.5 text-sm font-semibold text-white transition-colors duration-300 ease-smooth hover:border-gold-pale hover:text-gold-pale sm:w-auto"
          >
            See what&apos;s inside
          </a>
        </div>
      </div>

      <div className="mt-16 lg:mt-20">
        <Constellation
          core={<BrandCard />}
          left={[
            <Satellite key="video" label="Video editor" note="Multi-track timeline" delayMs={700} className="lg:mr-6">
              <VideoPreview />
            </Satellite>,
            <Satellite key="draw" label="Illustration editor" note="Layers, shapes, text" delayMs={900} className="lg:ml-6">
              <IllustrationPreview />
            </Satellite>,
          ]}
          right={[
            <Satellite key="ai" label="Generative AI" note="Images, clips, voice" delayMs={800} className="lg:ml-6">
              <GeneratePreview />
            </Satellite>,
            <Satellite key="library" label="Media library" note="Folders and tags" delayMs={1000} className="lg:mr-6">
              <LibraryPreview />
            </Satellite>,
          ]}
        />
      </div>
    </section>
  );
}

function BrandCard() {
  return (
    <div className="reveal" style={delay(450)}>
      <div className="glass glow-center flex flex-col justify-between gap-8 rounded-[32px] p-6 sm:p-8 lg:aspect-video">
        <div className="flex items-center justify-between gap-4">
          <div className="flex items-center gap-4">
            <span
              className="flex size-12 shrink-0 items-center justify-center rounded-full font-display text-2xl font-bold italic text-ink"
              style={{ background: `linear-gradient(135deg, ${brand.cream}, ${brand.gold})` }}
            >
              N
            </span>
            <div className="text-left">
              <p className="font-display text-2xl leading-tight italic">Atelier Nord</p>
              <p className="mt-1 text-[10px] font-medium tracking-[0.280em] text-gold uppercase">Brand kit</p>
            </div>
          </div>
          <span className="hidden rounded-full border border-white/10 px-3 py-1 text-[10px] tracking-[0.2em] text-gray-400 uppercase sm:block">
            Saved once
          </span>
        </div>

        <dl className="grid grid-cols-2 gap-x-6 gap-y-5 text-left">
          <KitRow term="Colors">
            <span className="flex gap-1.5">
              {Object.values(brand).map((color) => (
                <span key={color} className="size-5 rounded-full border border-white/15" style={{ background: color }} />
              ))}
            </span>
          </KitRow>
          <KitRow term="Fonts">
            <span className="font-display text-base italic">Playfair</span>
            <span className="text-gray-500"> / </span>
            <span className="text-sm">Inter</span>
          </KitRow>
          <KitRow term="Logos">
            <span className="flex gap-1.5">
              {["N", "AN", "Nord"].map((mark) => (
                <span
                  key={mark}
                  className="flex h-6 items-center rounded-md border border-white/15 px-2 font-display text-xs italic text-gold-light"
                >
                  {mark}
                </span>
              ))}
            </span>
          </KitRow>
          <KitRow term="Tone">
            <span className="text-sm text-gray-300">Warm, direct, a little dry</span>
          </KitRow>
        </dl>
      </div>

      <div className="mt-5 flex justify-center lg:absolute lg:inset-x-0 lg:top-full">
        <p className="glass flex max-w-full items-center gap-2.5 rounded-full py-2 pr-5 pl-4">
          <span className="size-2 shrink-0 animate-pulse rounded-full bg-green-400" />
          <span className="text-[8px] font-bold tracking-[0.2em] text-green-400">LIVE</span>
          <span className="truncate text-xs text-white">Assistant is adding your logo to the last clip</span>
        </p>
      </div>
    </div>
  );
}

function KitRow({ term, children }: { term: string; children: ReactNode }) {
  return (
    <div>
      <dt className="mb-2 text-[10px] font-medium tracking-[0.250em] text-gray-500 uppercase">{term}</dt>
      <dd className="flex min-h-6 items-center">{children}</dd>
    </div>
  );
}

function Satellite({
  label,
  note,
  delayMs,
  className = "",
  children,
}: {
  label: string;
  note: string;
  delayMs: number;
  className?: string;
  children: ReactNode;
}) {
  return (
    <article
      className={`glass group reveal rounded-3xl p-3 transition-[transform,box-shadow,border-color] duration-700 ease-smooth hover:scale-105 hover:border-gold/40 hover:glow-hover ${className}`}
      style={delay(delayMs)}
    >
      <div
        aria-hidden="true"
        className="aspect-[16/10] overflow-hidden rounded-[20px] bg-black/40 grayscale transition-[filter] duration-700 ease-smooth group-hover:grayscale-0"
      >
        {children}
      </div>
      <div className="px-2 pt-3 pb-1 text-left">
        <h3 className="text-sm font-semibold">{label}</h3>
        <p className="mt-0.5 text-xs text-gray-400">{note}</p>
      </div>
    </article>
  );
}

function VideoPreview() {
  const tracks = [
    [
      { w: 34, c: brand.rust },
      { w: 22, c: brand.gold },
      { w: 30, c: brand.rust },
    ],
    [
      { w: 12, c: "transparent" },
      { w: 40, c: brand.cream },
      { w: 20, c: brand.moss },
    ],
    [{ w: 86, c: brand.umber }],
  ];
  return (
    <div className="flex h-full flex-col">
      <div
        className="relative flex-1"
        style={{ background: `linear-gradient(120deg, ${brand.umber}, ${brand.rust} 55%, ${brand.gold})` }}
      >
        <span className="absolute bottom-2 left-2 rounded-sm px-1.5 font-display text-[10px] italic text-ink" style={{ background: brand.cream }}>
          Autumn roast
        </span>
      </div>
      <div className="relative space-y-1 bg-black/50 p-2">
        {tracks.map((clips, i) => (
          <div key={i} className="flex h-2 gap-1">
            {clips.map((clip, j) => (
              <span key={j} className="rounded-xs" style={{ width: `${clip.w}%`, background: clip.c }} />
            ))}
          </div>
        ))}
        <span className="absolute inset-y-1 left-[46%] w-px bg-white" />
      </div>
    </div>
  );
}

function IllustrationPreview() {
  return (
    <div className="flex h-full">
      <div className="relative flex-1" style={{ background: brand.cream }}>
        <span className="absolute top-[18%] left-[14%] size-[42%] rounded-full" style={{ background: brand.rust }} />
        <span className="absolute right-[14%] bottom-[16%] h-[46%] w-[38%] rounded-md" style={{ background: brand.moss }} />
        <span className="absolute bottom-[14%] left-[12%] font-display text-xl italic" style={{ color: brand.umber }}>
          Nord
        </span>
      </div>
      <div className="w-[30%] space-y-1.5 bg-black/50 p-2">
        {[brand.rust, brand.moss, brand.umber, brand.cream].map((color, i) => (
          <div key={color} className={`flex items-center gap-1.5 rounded-sm p-1 ${i === 0 ? "bg-white/10" : ""}`}>
            <span className="size-2 shrink-0 rounded-xs" style={{ background: color }} />
            <span className="h-1 flex-1 rounded-full bg-white/25" />
          </div>
        ))}
      </div>
    </div>
  );
}

function GeneratePreview() {
  const results = [
    `radial-gradient(circle at 30% 30%, ${brand.cream}, ${brand.rust} 70%)`,
    `linear-gradient(160deg, ${brand.moss}, ${brand.umber})`,
    `conic-gradient(from 200deg at 60% 60%, ${brand.gold}, ${brand.rust}, ${brand.cream}, ${brand.gold})`,
  ];
  return (
    <div className="flex h-full flex-col gap-2 p-2.5">
      <p className="truncate rounded-full border border-white/15 px-3 py-1.5 text-[10px] text-gray-300">
        Poster for the autumn roast, in brand colors
      </p>
      <div className="grid flex-1 grid-cols-3 gap-1.5">
        {results.map((background) => (
          <span key={background} className="rounded-lg" style={{ background }} />
        ))}
      </div>
    </div>
  );
}

function LibraryPreview() {
  const files = [brand.rust, brand.cream, brand.moss, brand.gold, brand.umber, brand.rust, brand.cream, brand.moss];
  return (
    <div className="flex h-full flex-col gap-2 p-2.5">
      <div className="flex gap-1.5 text-[9px]">
        {["logos", "autumn", "product"].map((tag, i) => (
          <span
            key={tag}
            className={`rounded-full px-2 py-0.5 ${i === 1 ? "text-ink" : "border border-white/15 text-gray-400"}`}
            style={i === 1 ? { background: brand.cream } : undefined}
          >
            {tag}
          </span>
        ))}
      </div>
      <div className="grid flex-1 grid-cols-4 gap-1.5">
        {files.map((color, i) => (
          <span key={i} className="rounded-md" style={{ background: color, opacity: 0.55 + (i % 3) * 0.2 }} />
        ))}
      </div>
    </div>
  );
}
