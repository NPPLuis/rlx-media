import type { ReactNode } from "react";
import Link from "next/link";

import {
  CheckIcon,
  FolderIcon,
  IllustrationIcon,
  PlugIcon,
  SparkIcon,
  SwatchIcon,
  TemplateIcon,
  ToolsIcon,
  VideoIcon,
} from "./icons";

function SectionHeading({ title, children }: { title: string; children?: ReactNode }) {
  return (
    <div className="mx-auto max-w-2xl text-center">
      <h2 className="font-display text-[clamp(2rem,5vw,3.5rem)] leading-[1.08] italic">{title}</h2>
      {children && <p className="mt-5 text-base leading-relaxed text-gray-400">{children}</p>}
    </div>
  );
}

const features = [
  {
    icon: VideoIcon,
    title: "Video editor",
    body: "A multi-track timeline in the browser. Cut and join clips, add text, transitions and audio, then export.",
  },
  {
    icon: IllustrationIcon,
    title: "Illustration editor",
    body: "A canvas with layers, shapes, text and images. Export as PNG or SVG.",
  },
  {
    icon: SparkIcon,
    title: "Generative AI",
    body: "Generate images, clips, voice and subtitles from text. Results land in your project, already in your brand.",
  },
  {
    icon: PlugIcon,
    title: "An assistant with tools",
    body: "Connect MCP servers and the assistant can work in the editor for you, with the outside tools you give it.",
  },
  {
    icon: SwatchIcon,
    title: "Brands",
    body: "Logos, colors, fonts and tone of voice, saved once and reused in every project.",
  },
  {
    icon: FolderIcon,
    title: "Media library",
    body: "Upload your files and keep them in order with folders and tags.",
  },
  {
    icon: TemplateIcon,
    title: "Templates",
    body: "Publish a project as a template. Others can view it, like it and copy it.",
  },
  {
    icon: ToolsIcon,
    title: "Finishing tools",
    body: "Resize for each social network, remove a background, and go back to any earlier version.",
  },
];

export function Features() {
  return (
    <section id="features" className="px-6 py-20 lg:px-12 lg:py-24">
      <SectionHeading title="Everything a brand's content needs">
        The four or five apps you switch between today, in one place.
      </SectionHeading>
      <ul className="mx-auto mt-16 grid max-w-6xl gap-5 sm:grid-cols-2 lg:grid-cols-4">
        {features.map(({ icon: FeatureIcon, title, body }) => (
          <li
            key={title}
            className="glass group rounded-3xl p-7 transition-colors duration-300 ease-smooth hover:border-white/25"
          >
            <span className="flex size-12 items-center justify-center rounded-xl bg-gold/10 text-gold-light transition-transform duration-300 ease-smooth group-hover:scale-110">
              <FeatureIcon />
            </span>
            <h3 className="mt-6 text-xl font-bold">{title}</h3>
            <p className="mt-3 text-sm leading-relaxed text-gray-400">{body}</p>
          </li>
        ))}
      </ul>
    </section>
  );
}

const steps = [
  {
    title: "Save your brand",
    body: "Add your logos, colors, fonts and the way you talk to customers. You do this once.",
  },
  {
    title: "Edit in the browser",
    body: "Open a video or an illustration. Your brand's assets are already in the project, and there is nothing to install.",
  },
  {
    title: "Hand work to the assistant",
    body: "Describe what you want. The AI generates media that follows your brand and can make the edits in the project itself.",
  },
];

export function HowItWorks() {
  return (
    <section id="how-it-works" className="px-6 py-20 lg:px-12 lg:py-24">
      <div className="mx-auto grid max-w-6xl gap-14 lg:grid-cols-[5fr_7fr] lg:gap-20">
        <div>
          <h2 className="font-display text-[clamp(2rem,5vw,3.5rem)] leading-[1.08] italic">
            From brand kit to finished post
          </h2>
          <figure className="glass mt-10 rounded-3xl p-7">
            <figcaption className="text-[10px] font-medium tracking-[0.280em] text-gold uppercase">
              You can ask the assistant
            </figcaption>
            <blockquote className="mt-4 font-display text-2xl leading-snug italic text-gold-pale">
              &ldquo;Cut the pauses and add the logo at the end.&rdquo;
            </blockquote>
          </figure>
        </div>
        <ol>
          {steps.map((step, i) => (
            <li key={step.title} className="flex gap-6 border-t border-white/10 py-9 last:border-b sm:gap-10">
              <span className="w-10 shrink-0 font-display text-5xl leading-none italic text-gold sm:w-14 sm:text-6xl">
                {i + 1}
              </span>
              <div>
                <h3 className="text-xl font-bold">{step.title}</h3>
                <p className="mt-3 max-w-md text-sm leading-relaxed text-gray-400">{step.body}</p>
              </div>
            </li>
          ))}
        </ol>
      </div>
    </section>
  );
}

const formats = [
  { name: "Story", ratio: "9:16", size: "h-80 w-[180px]", stack: true },
  { name: "Portrait post", ratio: "4:5", size: "h-70 w-56", stack: true },
  { name: "Square post", ratio: "1:1", size: "size-60", stack: true },
  { name: "Wide video", ratio: "16:9", size: "h-[180px] w-80", stack: false },
];

export function Formats() {
  return (
    <section id="formats" className="px-6 py-20 lg:px-12 lg:py-24">
      <SectionHeading title="One design, every size">
        Resize a project for each social network without building it again.
      </SectionHeading>
      <ul className="mx-auto mt-16 flex max-w-6xl flex-wrap items-end justify-center gap-6">
        {formats.map((format) => (
          <li key={format.ratio} className="max-w-full">
            <div
              aria-hidden="true"
              className={`glass flex max-w-full gap-4 rounded-3xl bg-gradient-to-br from-gold/15 via-transparent to-transparent p-6 ${format.size} ${
                format.stack ? "flex-col justify-between" : "items-center"
              }`}
            >
              <span className="flex size-12 shrink-0 items-center justify-center rounded-full bg-gradient-to-br from-gold-pale to-gold font-display text-2xl font-bold italic text-ink">
                N
              </span>
              <span className="block min-w-0 flex-1 space-y-2.5">
                <span className="block font-display text-2xl leading-tight italic text-gold-pale">Autumn roast</span>
                <span className="block h-1.5 w-4/5 rounded-full bg-white/20" />
                <span className="block h-1.5 w-1/2 rounded-full bg-white/10" />
              </span>
            </div>
            <p className="mt-4 flex items-baseline justify-between gap-4 px-1">
              <span className="text-sm font-semibold">{format.name}</span>
              <span className="text-xs tracking-[0.2em] text-gold">{format.ratio}</span>
            </p>
          </li>
        ))}
      </ul>
    </section>
  );
}

const roles = [
  {
    name: "Visitor",
    who: "No account needed",
    can: ["See the public gallery of templates", "Open public profiles"],
    featured: false,
  },
  {
    name: "Member",
    who: "With an account",
    can: [
      "Create, edit and delete your own projects",
      "Save brands and upload files",
      "Publish templates, and like or copy others'",
      "Follow other members",
      "Keep your profile public or private",
    ],
    featured: true,
  },
  {
    name: "Administrator",
    who: "Runs the platform",
    can: ["Full rights over any project, brand or file", "Manage users and their roles"],
    featured: false,
  },
];

export function Access() {
  return (
    <section id="access" className="px-6 py-20 lg:px-12 lg:py-24">
      <SectionHeading title="Look around first. Create when you're ready.">
        What you can do depends on your role.
      </SectionHeading>
      <ul className="mx-auto mt-16 grid max-w-5xl gap-5 lg:grid-cols-3 lg:items-center">
        {roles.map((role) => (
          <li
            key={role.name}
            className={`glass relative rounded-[32px] p-8 ${role.featured ? "border-gold/40 lg:py-12" : ""}`}
          >
            {role.featured && (
              <span className="absolute top-0 left-1/2 -translate-x-1/2 -translate-y-1/2 rounded-full bg-gold px-4 py-1 text-[10px] font-bold tracking-[0.2em] whitespace-nowrap text-ink uppercase">
                Where you create
              </span>
            )}
            <h3 className="font-display text-4xl italic">{role.name}</h3>
            <p className="mt-2 text-[10px] font-medium tracking-[0.280em] text-gold uppercase">{role.who}</p>
            <ul className="mt-8 space-y-3.5">
              {role.can.map((item) => (
                <li key={item} className="flex gap-3 text-sm leading-relaxed text-gray-300">
                  <CheckIcon className="mt-0.5 size-4 shrink-0 text-gold" />
                  {item}
                </li>
              ))}
            </ul>
            {role.featured && (
              <Link
                href="/register"
                className="mt-9 block rounded-full bg-white px-6 py-3 text-center text-sm font-semibold text-black transition-colors duration-300 ease-smooth hover:bg-gold-pale"
              >
                Create account
              </Link>
            )}
          </li>
        ))}
      </ul>
    </section>
  );
}

export function ClosingCall() {
  return (
    <section className="px-6 pt-8 pb-28 lg:px-12 lg:pb-36">
      <div className="glass glow-center mx-auto max-w-5xl rounded-[48px] px-6 py-20 text-center sm:px-12">
        <h2 className="font-display text-[clamp(2rem,6vw,4rem)] leading-[1.05] italic">
          Your brand is the <span className="text-gold">starting point</span>.
        </h2>
        <p className="mx-auto mt-6 max-w-md text-base leading-relaxed text-gray-400">
          Save it once, then make the video, the poster and the story from the same place.
        </p>
        <div className="mt-10 flex flex-col items-center justify-center gap-3 sm:flex-row sm:gap-4">
          <Link
            href="/register"
            className="w-full rounded-full bg-white px-8 py-3.5 text-sm font-semibold text-black transition-colors duration-300 ease-smooth hover:bg-gold-pale sm:w-auto"
          >
            Create account
          </Link>
          <Link
            href="/login"
            className="w-full rounded-full border border-white/20 px-8 py-3.5 text-sm font-semibold text-white transition-colors duration-300 ease-smooth hover:border-gold-pale hover:text-gold-pale sm:w-auto"
          >
            Sign in
          </Link>
        </div>
      </div>
    </section>
  );
}
