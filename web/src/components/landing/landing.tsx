import Link from "next/link";

import { GalleryLink } from "@/components/site/site-header";
import { Wordmark } from "@/components/site/wordmark";
import { buttonVariants } from "@/components/ui/button";
import { Separator } from "@/components/ui/separator";
import { cn } from "@/lib/utils";

export function Header() {
  return (
    <header className="mx-auto flex h-16 w-full max-w-5xl items-center justify-between px-6">
      <Wordmark />
      <nav className="flex items-center gap-2">
        <GalleryLink />
        <Link href="/login" className={buttonVariants({ variant: "ghost" })}>
          Sign in
        </Link>
        <Link href="/register" className={cn(buttonVariants(), "hidden sm:inline-flex")}>
          Create account
        </Link>
      </nav>
    </header>
  );
}

export function Hero() {
  return (
    <section className="mx-auto flex w-full max-w-3xl flex-col items-center px-6 pt-24 pb-16 text-center sm:pt-32">
      <h1 className="text-4xl font-semibold tracking-tight text-balance sm:text-5xl">A home for every brand you work on</h1>
      <p className="mt-6 max-w-xl text-lg text-pretty text-muted-foreground">
        Keep a brand&apos;s logo, colors and files in one place, make its designs and videos in the browser, and
        invite the people who work on it with you
      </p>
      <div className="mt-8 flex flex-wrap justify-center gap-3">
        <Link href="/register" className={buttonVariants({ size: "lg" })}>
          Create account
        </Link>
        <Link href="/login" className={buttonVariants({ size: "lg", variant: "outline" })}>
          Sign in
        </Link>
      </div>
    </section>
  );
}

/** A sample brand, shown the way the dashboard shows one. */
const sample = {
  name: "Atelier Nord",
  colors: [
    { name: "Bone", hex: "#E8E6E1" },
    { name: "Roast", hex: "#8A5A3C" },
    { name: "Fjord", hex: "#3E5C6B" },
    { name: "Graphite", hex: "#1C1D1F" },
  ],
};

export function SampleBrand() {
  return (
    <section aria-label="An example brand" className="mx-auto w-full max-w-3xl px-6 pb-24">
      <div className="flex flex-col items-center gap-4">
        <div
          aria-hidden="true"
          className="flex size-20 items-center justify-center rounded-2xl bg-[#1C1D1F] text-2xl font-semibold text-[#E8E6E1]"
        >
          AN
        </div>
        <p className="text-lg font-medium">{sample.name}</p>
      </div>
      <ul className="mt-10 grid grid-cols-2 gap-6 sm:grid-cols-4">
        {sample.colors.map((color) => (
          <li key={color.hex} className="flex flex-col items-center gap-3">
            <span aria-hidden="true" className="h-24 w-full rounded-xl" style={{ backgroundColor: color.hex }} />
            <span className="text-sm">{color.name}</span>
            <span className="-mt-2 font-mono text-xs text-muted-foreground">{color.hex}</span>
          </li>
        ))}
      </ul>
    </section>
  );
}

const holds = [
  { title: "Name and logo", body: "The mark people recognize, uploaded as PNG, JPEG, WebP or SVG" },
  { title: "Color scheme", body: "Up to twelve named colors, each with its hex code" },
  {
    title: "Description",
    body: "Written in an editor that works like a document, with headings, lists, quotes and checklists",
  },
  { title: "Files", body: "Fonts, photos, guidelines and anything else the brand needs, up to 100 MB each. Videos and sound show their length" },
  { title: "Collaborators", body: "Invite people by email as editors, who can change things, or viewers, who can look" },
];

export function WhatABrandHolds() {
  return (
    <section className="mx-auto w-full max-w-3xl px-6 pb-24">
      <h2 className="text-center text-2xl font-semibold tracking-tight">What a brand holds</h2>
      <dl className="mt-10">
        {holds.map((item, i) => (
          <div key={item.title}>
            {i > 0 && <Separator />}
            <div className="grid gap-1 py-5 sm:grid-cols-[200px_1fr] sm:gap-6">
              <dt className="font-medium">{item.title}</dt>
              <dd className="text-muted-foreground">{item.body}</dd>
            </div>
          </div>
        ))}
      </dl>
    </section>
  );
}

const tools = [
  {
    title: "Design",
    body: "A vector editor with shapes, the pen, text, the brand's images and layers. Exports PNG and SVG and keeps a version history",
  },
  {
    title: "Video",
    body: "A multi-track timeline for the brand's clips, sound and images, with cuts, texts, transitions and fades. Renders an MP4 into the brand's files",
  },
  {
    title: "Generate",
    body: "Images, video clips, voice, subtitles and cutouts made from a prompt or a brand's file, when the server has a provider set up for them",
  },
  {
    title: "Assistant",
    body: "A chat with Claude in both editors that changes the open design or video through the editor's own actions, each one undoable",
  },
  {
    title: "Gallery",
    body: "Publish a design as a template, and copy other members' templates into your own brands",
  },
];

export function WhatYouMake() {
  return (
    <section className="mx-auto w-full max-w-3xl px-6 pb-24">
      <h2 className="text-center text-2xl font-semibold tracking-tight">What you make with it</h2>
      <dl className="mt-10">
        {tools.map((item, i) => (
          <div key={item.title}>
            {i > 0 && <Separator />}
            <div className="grid gap-1 py-5 sm:grid-cols-[200px_1fr] sm:gap-6">
              <dt className="font-medium">{item.title}</dt>
              <dd className="text-muted-foreground">{item.body}</dd>
            </div>
          </div>
        ))}
      </dl>
    </section>
  );
}

export function Footer() {
  return (
    <footer className="mx-auto w-full max-w-5xl px-6">
      <Separator />
      <div className="flex flex-col items-center justify-between gap-2 py-8 text-sm text-muted-foreground sm:flex-row">
        <span>rlx media</span>
        <span>Brands, their designs, videos and files</span>
      </div>
    </footer>
  );
}
