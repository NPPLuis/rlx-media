import Link from "next/link";

import { ExampleChooser } from "@/components/landing/example";
import { Lineup } from "@/components/landing/lineup";
import { GalleryLink } from "@/components/site/site-header";
import { Wordmark } from "@/components/site/wordmark";
import { buttonVariants } from "@/components/ui/button";
import { GALLERY_PATH } from "@/lib/gallery/templates";
import { cn } from "@/lib/utils";

export function Header() {
  return (
    <header className="bar sticky top-0 z-30">
      <div className="mx-auto flex h-14 w-full max-w-300 items-center justify-between px-5 sm:px-8">
        <Wordmark />
        <nav aria-label="Main" className="flex items-center gap-1">
          <GalleryLink />
          <Link href="/login" className={buttonVariants({ variant: "ghost" })}>
            Sign in
          </Link>
          <Link href="/register" className={cn(buttonVariants(), "ml-2 hidden sm:inline-flex")}>
            Create account
          </Link>
        </nav>
      </div>
    </header>
  );
}

export function Hero() {
  return (
    <section className="overflow-x-clip">
      <div className="mx-auto flex w-full max-w-5xl flex-col items-center px-5 pt-14 text-center sm:px-8 sm:pt-20">
        <h1 className="text-[2.75rem] leading-[1.06] font-semibold tracking-[-0.026em] text-balance sm:text-5xl lg:text-6xl">
          A home for every brand you work on
        </h1>
        <p className="mt-5 max-w-2xl text-lg text-pretty text-muted-foreground sm:text-xl">
          Keep a brand&apos;s logo, colors and files in one place, make its designs and videos in the browser, and invite the people who work
          on it with you
        </p>
        <div className="mt-8 flex flex-wrap justify-center gap-3">
          <Link href="/register" className={buttonVariants({ size: "lg" })}>
            Create account
          </Link>
          <Link href="/login" className={buttonVariants({ size: "lg", variant: "outline" })}>
            Sign in
          </Link>
        </div>
      </div>
      <div className="mx-auto mt-14 w-full max-w-300 sm:mt-20 sm:px-8">
        <Lineup />
      </div>
      <div className="mx-auto flex max-w-300 flex-col items-center gap-4 px-5 pt-16 text-center sm:pt-20">
        <ExampleChooser />
        <p className="text-sm text-muted-foreground">Pick another brand, and everything made from it changes with it</p>
      </div>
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

/** Facts in two columns: what it is, and what there is to know about it. */
function Facts({ title, facts }: { title: string; facts: { title: string; body: string }[] }) {
  return (
    <section className="mx-auto grid w-full max-w-300 gap-x-16 gap-y-8 px-5 py-16 sm:px-8 lg:grid-cols-[minmax(0,4fr)_minmax(0,7fr)] lg:py-20">
      <h2 className="text-3xl font-semibold text-balance sm:text-4xl lg:sticky lg:top-24 lg:self-start">{title}</h2>
      <dl className="divide-y">
        {facts.map((fact) => (
          <div key={fact.title} className="grid gap-1 py-5 first:pt-0 last:pb-0 sm:grid-cols-[180px_1fr] sm:gap-6 lg:first:pt-2">
            <dt className="font-semibold">{fact.title}</dt>
            <dd className="text-pretty text-muted-foreground">{fact.body}</dd>
          </div>
        ))}
      </dl>
    </section>
  );
}

export function WhatABrandHolds() {
  return <Facts title="What a brand holds" facts={holds} />;
}

const tools = [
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

export function AlsoInside() {
  return <Facts title="Also inside" facts={tools} />;
}

export function Closing() {
  return (
    <section className="mx-auto flex w-full max-w-300 flex-col items-center gap-8 px-5 pt-16 pb-28 text-center sm:px-8 lg:pt-24 lg:pb-36">
      <h2 className="text-4xl font-semibold text-balance sm:text-5xl">Start with one brand</h2>
      <Link href="/register" className={buttonVariants({ size: "lg" })}>
        Create account
      </Link>
    </section>
  );
}

export function Footer() {
  return (
    <footer className="mx-auto w-full max-w-300 px-5 sm:px-8">
      <div className="flex flex-col justify-between gap-4 border-t py-8 text-xs text-muted-foreground sm:flex-row sm:items-center">
        <span>rlx media. Brands, their designs, videos and files</span>
        <nav aria-label="Footer" className="-mx-2 flex gap-1">
          {[
            { href: GALLERY_PATH, label: "Gallery" },
            { href: "/login", label: "Sign in" },
            { href: "/register", label: "Create account" },
          ].map((link) => (
            <Link key={link.href} href={link.href} className="flex h-8 items-center rounded-md px-2 transition-colors hover:text-foreground pointer-coarse:h-11">
              {link.label}
            </Link>
          ))}
        </nav>
      </div>
    </footer>
  );
}
