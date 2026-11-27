import Link from "next/link";

import { Check, Poster, primaryButton, sectionTitle } from "./ui";

const section = "mx-auto max-w-[1200px] px-6 py-16 lg:px-8 lg:py-24";

const features = [
  {
    title: "Video editor",
    body: "A multi-track timeline in the browser. Cut and join clips, add text, transitions and audio, then export.",
  },
  {
    title: "Illustration editor",
    body: "A canvas with layers, shapes, text and images. Export as PNG or SVG.",
  },
  {
    title: "Generative AI",
    body: "Generate images, clips, voice and subtitles from text. Results land in your project, already in your brand.",
  },
  {
    title: "An assistant that edits",
    body: "Connect MCP servers and the assistant can use outside tools and make changes in the editor for you.",
  },
  {
    title: "Brands",
    body: "Logos, colors, fonts and tone of voice, saved once and reused in every project.",
  },
  {
    title: "Media library",
    body: "Upload your files and keep them in order with folders and tags.",
  },
  {
    title: "Templates",
    body: "Publish a project as a template. Others can view it, like it and copy it.",
  },
  {
    title: "Finishing tools",
    body: "Resize for each social network, remove a background, and go back to any earlier version.",
  },
];

export function Features() {
  return (
    <section id="features" className={`${section} grid gap-10 lg:grid-cols-12 lg:gap-x-8`}>
      <div className="lg:col-span-4">
        <h2 className={sectionTitle}>Everything a brand&apos;s content needs</h2>
        <p className="mt-4 max-w-sm text-base leading-6 text-fg-2">
          The four or five apps you switch between today, in one place
        </p>
      </div>
      <dl className="grid gap-x-8 sm:grid-cols-2 lg:col-span-7 lg:col-start-6">
        {features.map((feature) => (
          <div key={feature.title} className="border-t border-line py-6">
            <dt className="text-base font-medium text-fg">{feature.title}</dt>
            <dd className="mt-2 text-sm leading-6 text-fg-2">{feature.body}</dd>
          </div>
        ))}
      </dl>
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
    example: "Cut the pauses and add the logo at the end",
  },
];

export function HowItWorks() {
  return (
    <section id="how-it-works" className={section}>
      <h2 className={`${sectionTitle} max-w-xl`}>From brand kit to finished post</h2>
      <ol className="mt-12 grid gap-10 lg:grid-cols-3 lg:gap-x-8">
        {steps.map((step, i) => (
          <li key={step.title} className="border-t border-line-strong pt-6">
            <span className="font-display text-[40px] leading-none text-accent tabular-nums">{i + 1}</span>
            <h3 className="mt-6 text-lg font-medium text-fg">{step.title}</h3>
            <p className="mt-2 max-w-sm text-sm leading-6 text-fg-2">{step.body}</p>
            {step.example && (
              <p className="mt-4 max-w-sm border-l border-line-strong pl-4 text-sm leading-6 text-fg">
                &ldquo;{step.example}&rdquo;
              </p>
            )}
          </li>
        ))}
      </ol>
    </section>
  );
}

const formats = [
  { name: "Story", pixels: "1080 × 1920", size: "h-[320px] w-[180px]" },
  { name: "Portrait post", pixels: "1080 × 1350", size: "h-[280px] w-[224px]" },
  { name: "Square post", pixels: "1080 × 1080", size: "size-[240px]" },
  { name: "Wide video", pixels: "1920 × 1080", size: "h-[180px] w-[320px]" },
];

export function Formats() {
  return (
    <section id="formats" className={section}>
      <div className="grid gap-4 lg:grid-cols-12 lg:items-end lg:gap-x-8">
        <h2 className={`${sectionTitle} lg:col-span-6`}>One design, every size</h2>
        <p className="max-w-sm text-base leading-6 text-fg-2 lg:col-span-4 lg:col-start-9 lg:pb-1">
          Resize a project for each social network without building it again
        </p>
      </div>
      <ul className="mt-12 flex flex-wrap items-end gap-x-8 gap-y-10">
        {formats.map((format) => (
          <li key={format.name} className="max-w-full">
            <div aria-hidden="true">
              <Poster className={`max-w-full rounded-lg ${format.size}`} />
            </div>
            <p className="mt-3 text-sm font-medium text-fg">{format.name}</p>
            <p className="text-sm text-fg-3 tabular-nums">{format.pixels}</p>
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
    cta: false,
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
    cta: true,
  },
  {
    name: "Administrator",
    who: "Runs the platform",
    can: ["Full rights over any project, brand or file", "Manage users and their roles"],
    cta: false,
  },
];

export function Access() {
  return (
    <section id="access" className={section}>
      <h2 className={`${sectionTitle} max-w-2xl`}>Look around first, create when you&apos;re ready</h2>
      <ul className="mt-12 grid overflow-hidden rounded-2xl border border-line-strong bg-card lg:grid-cols-[minmax(0,1fr)_minmax(0,1.25fr)_minmax(0,1fr)]">
        {roles.map((role) => (
          <li
            key={role.name}
            className={`flex flex-col border-line p-6 not-first:border-t sm:p-8 lg:not-first:border-t-0 lg:not-first:border-l ${
              role.cta ? "bg-raised" : ""
            }`}
          >
            <h3 className="text-lg font-medium text-fg">{role.name}</h3>
            <p className="mt-1 text-sm text-fg-3">{role.who}</p>
            <ul className="mt-6 space-y-3">
              {role.can.map((item) => (
                <li key={item} className="flex gap-3 text-sm leading-5 text-fg-2">
                  <Check className="mt-0.5 text-fg-3" />
                  {item}
                </li>
              ))}
            </ul>
            {role.cta && (
              <Link href="/register" className={`${primaryButton} mt-8 self-start`}>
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
    <section className="border-t border-line">
      <div className={`${section} grid gap-8 lg:grid-cols-12 lg:items-end lg:gap-x-8`}>
        <h2 className="font-display text-[40px] leading-[1.04] tracking-[-0.03em] sm:text-[56px] lg:col-span-7">
          Your brand is the starting point
        </h2>
        <div className="lg:col-span-4 lg:col-start-9 lg:pb-2">
          <p className="max-w-sm text-base leading-6 text-fg-2">
            Save it once, then make the video, the poster and the story from the same place
          </p>
          <div className="mt-6 flex items-center gap-5">
            <Link href="/register" className={primaryButton}>
              Create account
            </Link>
            <Link href="/login" className="text-sm text-fg-2 transition-colors duration-150 ease-soft hover:text-fg">
              Sign in
            </Link>
          </div>
        </div>
      </div>
    </section>
  );
}
