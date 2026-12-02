// The video timeline as the editor holds it, and the pure operations on it.
// The shape and the rules are the video service's (see its README, "The
// timeline"); the service checks every save again. All times are whole
// milliseconds. No imports, so `node --test` runs it as is.

export type TrackKind = "video" | "audio" | "text";
export type MediaKind = "video" | "audio" | "image";
export type TransitionKind = "fade" | "dissolve" | "wipe" | "slide";

export type Transition = { kind: TransitionKind; duration: number };

export type Clip = {
  id: string;
  type: "clip";
  resource_id: string;
  media: MediaKind;
  start: number;
  end: number;
  offset?: number;
  volume?: number;
  transition?: Transition;
  fade_in?: number;
  fade_out?: number;
};

export type TextItem = {
  id: string;
  type: "text";
  start: number;
  end: number;
  text: string;
  x: number;
  y: number;
  size: number;
  color: string;
  background?: string;
  weight?: 400 | 600;
  align?: "left" | "center" | "right";
  fade_in?: number;
  fade_out?: number;
};

export type Item = Clip | TextItem;

export type Track = {
  id: string;
  kind: TrackKind;
  name: string;
  muted?: boolean;
  hidden?: boolean;
  items: Item[];
};

export type Timeline = { tracks: Track[] };

/** What the editor knows about a brand file a clip can use. */
export type Source = {
  id: string;
  name: string;
  kind: MediaKind;
  duration_ms: number | null;
  has_video: boolean | null;
  has_audio: boolean | null;
};

export const MAX_TRACKS = 20;
export const MAX_ITEMS = 500;
export const MAX_TIME = 4 * 60 * 60 * 1000;
/** How long an image stays on screen when it is added. */
export const IMAGE_LENGTH = 3000;

const trackNames: Record<TrackKind, string> = { video: "Video", audio: "Audio", text: "Text" };

export function newId(prefix: string) {
  const random =
    typeof crypto !== "undefined" && "randomUUID" in crypto
      ? crypto.randomUUID().replaceAll("-", "").slice(0, 12)
      : Math.random().toString(36).slice(2, 14);
  return `${prefix}${random}`;
}

// Reading ---------------------------------------------------------------------------

type Raw = Record<string, unknown>;

const isObject = (v: unknown): v is Raw => typeof v === "object" && v !== null && !Array.isArray(v);
const num = (v: unknown): number | undefined => (typeof v === "number" && Number.isFinite(v) ? v : undefined);
const str = (v: unknown): string | undefined => (typeof v === "string" ? v : undefined);
const bool = (v: unknown): boolean | undefined => (typeof v === "boolean" ? v : undefined);

function defined<T extends object>(value: T): T {
  return Object.fromEntries(Object.entries(value).filter(([, v]) => v !== undefined)) as T;
}

function readItem(raw: unknown): Item | null {
  if (!isObject(raw)) return null;
  const id = str(raw.id);
  const start = num(raw.start);
  const end = num(raw.end);
  if (!id || start === undefined || end === undefined) return null;
  const fades = { fade_in: num(raw.fade_in), fade_out: num(raw.fade_out) };
  if (raw.type === "clip") {
    const resource = str(raw.resource_id);
    const media = raw.media;
    if (!resource || (media !== "video" && media !== "audio" && media !== "image")) return null;
    let transition: Transition | undefined;
    if (isObject(raw.transition)) {
      const kind = raw.transition.kind;
      const duration = num(raw.transition.duration);
      if ((kind === "fade" || kind === "dissolve" || kind === "wipe" || kind === "slide") && duration !== undefined) {
        transition = { kind, duration };
      }
    }
    return defined<Clip>({
      id,
      type: "clip",
      resource_id: resource,
      media,
      start,
      end,
      offset: num(raw.offset),
      volume: num(raw.volume),
      transition,
      ...fades,
    });
  }
  if (raw.type === "text") {
    const weight = raw.weight === 400 || raw.weight === 600 ? raw.weight : undefined;
    const align = raw.align === "left" || raw.align === "center" || raw.align === "right" ? raw.align : undefined;
    return defined<TextItem>({
      id,
      type: "text",
      start,
      end,
      text: str(raw.text) ?? "",
      x: num(raw.x) ?? 0.5,
      y: num(raw.y) ?? 0.5,
      size: num(raw.size) ?? 64,
      color: str(raw.color) ?? "#ffffff",
      background: str(raw.background),
      weight,
      align,
      ...fades,
    });
  }
  return null;
}

/** Reads a stored timeline, keeping what the editor understands. */
export function readTimeline(raw: unknown): Timeline {
  if (!isObject(raw) || !Array.isArray(raw.tracks)) return { tracks: [] };
  const tracks: Track[] = [];
  for (const t of raw.tracks) {
    if (!isObject(t)) continue;
    const id = str(t.id);
    const kind = t.kind;
    if (!id || (kind !== "video" && kind !== "audio" && kind !== "text")) continue;
    const items = Array.isArray(t.items) ? t.items.map(readItem).filter((i): i is Item => i !== null) : [];
    tracks.push(defined<Track>({ id, kind, name: str(t.name) || trackNames[kind], muted: bool(t.muted), hidden: bool(t.hidden), items }));
  }
  return { tracks };
}

// Measuring -------------------------------------------------------------------------

/** Where the last item ends. */
export function duration(timeline: Timeline) {
  let end = 0;
  for (const track of timeline.tracks) for (const item of track.items) end = Math.max(end, item.end);
  return end;
}

export function findItem(timeline: Timeline, id: string): { track: Track; item: Item } | null {
  for (const track of timeline.tracks) {
    const item = track.items.find((i) => i.id === id);
    if (item) return { track, item };
  }
  return null;
}

/** The item on a track that is playing at `time` (start inclusive, end exclusive). */
export function itemAt<T extends Item>(items: T[], time: number): T | null {
  return items.find((i) => i.start <= time && time < i.end) ?? null;
}

/** Where in its file a clip is at a timeline time, in milliseconds. */
export function sourceTime(clip: Clip, time: number) {
  return (clip.offset ?? 0) + Math.max(0, time - clip.start);
}

/** The track kind a file goes on. */
export function trackKindFor(kind: MediaKind): TrackKind {
  return kind === "audio" ? "audio" : "video";
}

/** How long a clip of a file is when it is added: the whole file, or a few seconds of an image. */
export function clipLength(source: Source) {
  if (source.kind === "image") return IMAGE_LENGTH;
  return Math.max(1, Math.min(source.duration_ms ?? IMAGE_LENGTH, MAX_TIME));
}

/**
 * The earliest start at or after `at` where an item of `length` fits between
 * the other items of a track. Null when it would run past four hours.
 */
export function findSlot(items: Item[], at: number, length: number): number | null {
  const sorted = [...items].sort((a, b) => a.start - b.start);
  let start = Math.max(0, Math.round(at));
  for (const item of sorted) {
    if (item.end <= start) continue;
    if (item.start >= start + length) break;
    start = item.end;
  }
  return start + length <= MAX_TIME ? start : null;
}

// Changing --------------------------------------------------------------------------

function nextTrackName(timeline: Timeline, kind: TrackKind) {
  const base = trackNames[kind];
  const names = new Set(timeline.tracks.map((t) => t.name));
  if (!names.has(base)) return base;
  for (let n = 2; ; n++) if (!names.has(`${base} ${n}`)) return `${base} ${n}`;
}

/**
 * Adds an empty track of a kind. Text goes on top, video above sound, and a
 * new track of a kind goes under the existing ones of that kind.
 */
export function addTrack(timeline: Timeline, kind: TrackKind): { timeline: Timeline; track: Track } | null {
  if (timeline.tracks.length >= MAX_TRACKS) return null;
  const track: Track = { id: newId("t"), kind, name: nextTrackName(timeline, kind), items: [] };
  const order: Record<TrackKind, number> = { text: 0, video: 1, audio: 2 };
  let index = timeline.tracks.findIndex((t) => order[t.kind] > order[kind]);
  if (index < 0) index = timeline.tracks.length;
  const tracks = [...timeline.tracks.slice(0, index), track, ...timeline.tracks.slice(index)];
  return { timeline: { tracks }, track };
}

export type AddResult = { timeline: Timeline; item: Clip } | { error: string };

/**
 * Adds a file to the timeline at `at`: on the given track when the file fits
 * there, otherwise on the first track of its kind with room, or on a new one.
 * Video files go on video tracks with their sound.
 */
export function addClip(timeline: Timeline, source: Source, at: number, trackId?: string): AddResult {
  // A video file without a picture is only sound.
  const kind = source.kind === "video" && source.has_video === false ? "audio" : trackKindFor(source.kind);
  const length = clipLength(source);
  const time = Math.max(0, Math.round(at));
  const tracks = timeline.tracks.filter((t) => t.kind === kind && t.items.length < MAX_ITEMS);

  let target: Track | undefined;
  let start: number | null = null;
  const preferred = tracks.find((t) => t.id === trackId);
  if (preferred) {
    start = findSlot(preferred.items, time, length);
    if (start !== null) target = preferred;
  }
  if (!target) {
    target = tracks.find((t) => findSlot(t.items, time, length) === time);
    if (target) start = time;
  }
  let next = timeline;
  if (!target) {
    const added = addTrack(timeline, kind);
    if (added && time + length <= MAX_TIME) {
      next = added.timeline;
      target = added.track;
      start = time;
    } else {
      for (const track of tracks) {
        start = findSlot(track.items, time, length);
        if (start !== null) {
          target = track;
          break;
        }
      }
    }
  }
  if (!target || start === null) return { error: "There is no room for this clip. Remove a clip or a track first" };

  const item: Clip = defined<Clip>({
    id: newId("c"),
    type: "clip",
    resource_id: source.id,
    media: source.kind,
    start,
    end: start + length,
    offset: source.kind === "image" ? undefined : 0,
  });
  const targetId = target.id;
  return {
    timeline: { tracks: next.tracks.map((t) => (t.id === targetId ? { ...t, items: [...t.items, item] } : t)) },
    item,
  };
}

/** Removes items. A transition that leaned on a removed clip is dropped. */
export function removeItems(timeline: Timeline, ids: Iterable<string>): Timeline {
  const gone = new Set(ids);
  let changed = false;
  const tracks = timeline.tracks.map((track) => {
    if (!track.items.some((i) => gone.has(i.id))) return track;
    changed = true;
    return { ...track, items: fixTransitions(track.items.filter((i) => !gone.has(i.id))) };
  });
  return changed ? { tracks } : timeline;
}

/**
 * Keeps transitions valid after a change: one that needs the previous clip
 * (all but fade) is dropped when no clip ends exactly where it starts or that
 * clip is shorter than the transition, and every transition fits its clip.
 */
export function fixTransitions(items: Item[]): Item[] {
  return items.map((item) => {
    if (item.type !== "clip" || !item.transition) return item;
    const length = item.end - item.start;
    const { kind, duration } = item.transition;
    let keep = duration >= 100 && duration <= length;
    if (keep && kind !== "fade") {
      const previous = items.find((i) => i !== item && i.type === "clip" && i.end === item.start);
      keep = !!previous && previous.end - previous.start >= duration;
    }
    if (keep) return item;
    const rest = { ...item };
    delete rest.transition;
    return rest;
  });
}

/** Visual items playing at `time`, top track first, skipping hidden tracks. */
export function visibleAt(timeline: Timeline, time: number): { track: Track; item: Item }[] {
  const out: { track: Track; item: Item }[] = [];
  for (const track of timeline.tracks) {
    if (track.kind === "audio" || track.hidden) continue;
    const item = itemAt(track.items, time);
    if (item) out.push({ track, item });
  }
  return out;
}

// Formatting ------------------------------------------------------------------------

/** 0:07, 1:05:09; with tenths when `precise`. */
export function formatTime(ms: number, precise = false) {
  const total = Math.max(0, ms);
  const seconds = Math.floor(total / 1000);
  const h = Math.floor(seconds / 3600);
  const m = Math.floor((seconds % 3600) / 60);
  const s = seconds % 60;
  const ss = String(s).padStart(2, "0");
  const base = h > 0 ? `${h}:${String(m).padStart(2, "0")}:${ss}` : `${m}:${ss}`;
  return precise ? `${base}.${Math.floor((total % 1000) / 100)}` : base;
}
