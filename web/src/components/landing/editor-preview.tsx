import { brand, Check, Poster } from "./ui";

// Everything here tells one story: a 26 second clip for the autumn roast,
// where the assistant has just removed the pauses and added the logo.
const DURATION = 26;
const at = (seconds: number) => `${(seconds / DURATION) * 100}%`;

const media = [
  { name: "pour-over.mp4", meta: "0:14", color: "#5d6166" },
  { name: "beans-close.mp4", meta: "0:12", color: "#3f4246" },
  { name: "voiceover.wav", meta: "0:26", color: "#b4b6b9" },
  { name: "logo-light.svg", meta: "SVG", color: "#e8e6e1" },
];

const tracks = [
  {
    label: "Text",
    clips: [
      { name: "Autumn roast", start: 2, end: 10.5, tone: "bg-[#e8e6e1] text-[#1c1d1f]" },
      { name: "Back on 3 October", start: 11.5, end: 20.5, tone: "bg-[#e8e6e1] text-[#1c1d1f]" },
    ],
  },
  {
    label: "Video",
    clips: [
      { name: "pour-over.mp4", start: 0, end: 12.4, tone: "bg-[#5d6166] text-[#f4f4f2]" },
      { name: "beans-close.mp4", start: 12.5, end: 23.9, tone: "bg-[#3f4246] text-[#f4f4f2]" },
      { name: "Logo", start: 24, end: 26, tone: "bg-[#e8e6e1] text-[#1c1d1f] ring-2 ring-accent ring-offset-2 ring-offset-deep" },
    ],
  },
];

const ruler = [0, 5, 10, 15, 20];
const playhead = 11.2;

// A fixed waveform, so the server and the browser draw the same bars.
const waveform = Array.from({ length: 72 }, (_, i) =>
  Math.round(22 + 70 * Math.abs(Math.sin(i * 1.7) * Math.cos(i * 0.43))),
);

export function EditorPreview() {
  return (
    <figure
      aria-label="The rlx media video editor: a brand panel on the left, a preview and a timeline in the middle, and the assistant on the right."
      className="overflow-hidden rounded-2xl border border-line-strong bg-card text-[13px] shadow-[0_32px_80px_rgb(0_0_0/0.45)]"
    >
      <div aria-hidden="true">
        <TitleBar />
        <div className="grid md:grid-cols-[minmax(0,1fr)_264px] lg:grid-cols-[232px_minmax(0,1fr)_288px]">
          <BrandPanel />
          <div className="min-w-0 bg-deep">
            <Stage />
            <Timeline />
          </div>
          <AssistantPanel />
        </div>
      </div>
    </figure>
  );
}

function TitleBar() {
  return (
    <div className="flex h-12 items-center justify-between gap-4 border-b border-line px-4">
      <div className="flex min-w-0 items-center gap-4">
        <span className="truncate font-medium text-fg">Autumn roast launch</span>
        <span className="hidden rounded-lg bg-deep p-1 sm:flex">
          <span className="rounded-[4px] bg-raised px-3 py-1 text-fg">Video</span>
          <span className="px-3 py-1 text-fg-3">Illustration</span>
        </span>
      </div>
      <span className="rounded-lg border border-line-strong bg-raised px-3 py-1.5 font-medium text-fg">Export</span>
    </div>
  );
}

function PanelLabel({ children }: { children: string }) {
  return <p className="mb-2 text-xs text-fg-3">{children}</p>;
}

function BrandPanel() {
  return (
    <div className="hidden border-r border-line p-4 lg:block">
      <PanelLabel>Brand</PanelLabel>
      <p className="font-medium text-fg">{brand.name}</p>

      <div className="mt-5">
        <PanelLabel>Colors</PanelLabel>
        <div className="flex h-8 overflow-hidden rounded-lg ring-1 ring-line-strong">
          {brand.colors.map((color) => (
            <span key={color.hex} className="flex-1" style={{ background: color.hex }} />
          ))}
        </div>
      </div>

      <div className="mt-5">
        <PanelLabel>Fonts</PanelLabel>
        <p className="font-display text-[19px] leading-6 text-fg">Newsreader</p>
        <p className="text-fg-2">Instrument Sans</p>
      </div>

      <div className="mt-5">
        <PanelLabel>Tone</PanelLabel>
        <p className="text-fg-2">Warm, direct, a little dry</p>
      </div>

      <div className="mt-6 border-t border-line pt-4">
        <PanelLabel>Media</PanelLabel>
        <ul className="-mx-2">
          {media.map((file) => (
            <li key={file.name} className="flex h-8 items-center gap-2 rounded-lg px-2">
              <span className="size-4 shrink-0 rounded-[4px]" style={{ background: file.color }} />
              <span className="min-w-0 flex-1 truncate text-fg-2">{file.name}</span>
              <span className="text-xs text-fg-3 tabular-nums">{file.meta}</span>
            </li>
          ))}
        </ul>
      </div>
    </div>
  );
}

function Stage() {
  return (
    <div className="px-4 pt-6 pb-4 sm:px-8">
      <Poster className="mx-auto aspect-video w-full max-w-[520px] rounded-lg" />
      <div className="mx-auto mt-4 flex max-w-[520px] items-center justify-between text-xs text-fg-3 tabular-nums">
        <span>
          <span className="text-fg">0:11.2</span> / 0:26.0
        </span>
        <span>16:9, 1920 × 1080</span>
      </div>
    </div>
  );
}

function Timeline() {
  return (
    <div className="border-t border-line px-4 pt-3 pb-5">
      <div className="relative grid grid-cols-[44px_minmax(0,1fr)] gap-x-3">
        <span />
        <div className="relative h-5 text-xs text-fg-3 tabular-nums">
          {ruler.map((second) => (
            <span key={second} className="absolute top-0" style={{ left: at(second) }}>
              0:{String(second).padStart(2, "0")}
            </span>
          ))}
        </div>

        <div className="col-span-2 grid grid-cols-subgrid gap-y-1.5">
          {tracks.map((track) => (
            <div key={track.label} className="col-span-2 grid grid-cols-subgrid items-center">
              <span className="text-xs text-fg-3">{track.label}</span>
              <div className="relative h-7 rounded-md bg-card">
                {track.clips.map((clip) => (
                  <span
                    key={clip.name}
                    className={`absolute inset-y-0 flex items-center overflow-hidden rounded-md px-2 text-[11px] font-medium whitespace-nowrap ${clip.tone}`}
                    style={{ left: at(clip.start), width: at(clip.end - clip.start) }}
                  >
                    {clip.name}
                  </span>
                ))}
              </div>
            </div>
          ))}

          <div className="col-span-2 grid grid-cols-subgrid items-center">
            <span className="text-xs text-fg-3">Audio</span>
            <div className="flex h-7 items-center gap-px overflow-hidden rounded-md bg-card px-1">
              {waveform.map((height, i) => (
                <span key={i} className="flex-1 rounded-full bg-[#8d9095]" style={{ height: `${height}%` }} />
              ))}
            </div>
          </div>

        </div>

        {/* Playhead, drawn over the track column only (label column 44 + gap 12). */}
        <div className="pointer-events-none absolute top-4 -bottom-1 right-0 left-14">
          <span className="absolute inset-y-0 w-px bg-accent" style={{ left: at(playhead) }}>
            <span className="absolute top-0 left-1/2 size-2 -translate-x-1/2 rounded-[2px] bg-accent" />
          </span>
        </div>
      </div>
    </div>
  );
}

function AssistantPanel() {
  return (
    <div className="hidden flex-col border-l border-line p-4 md:flex">
      <PanelLabel>Assistant</PanelLabel>

      <p className="mt-1 ml-6 rounded-xl rounded-br-[4px] bg-raised px-3 py-2 text-fg">
        Cut the pauses and add the logo at the end
      </p>

      <div className="mt-4 text-fg-2">
        <p>Done, two changes to the timeline</p>
        <ul className="mt-3 space-y-2">
          <li className="flex gap-2">
            <Check className="mt-0.5 text-accent" />
            <span>
              Removed 4 pauses, <span className="tabular-nums">6.2 s</span> shorter
            </span>
          </li>
          <li className="flex gap-2">
            <Check className="mt-0.5 text-accent" />
            <span>
              Added logo-light.svg for <span className="tabular-nums">2 s</span> at{" "}
              <span className="tabular-nums">0:24</span>
            </span>
          </li>
        </ul>
      </div>

      <div className="mt-auto flex h-10 items-center justify-between rounded-[10px] border border-line-strong bg-deep pr-1.5 pl-3 text-fg-3">
        <span>Ask for an edit</span>
        <span className="flex size-7 items-center justify-center rounded-md bg-raised text-fg-2">
          <svg viewBox="0 0 16 16" className="size-4" fill="none" stroke="currentColor" strokeWidth="1.5" strokeLinecap="round" strokeLinejoin="round">
            <path d="M8 12.5v-9M4 7l4-4 4 4" />
          </svg>
        </span>
      </div>
    </div>
  );
}
