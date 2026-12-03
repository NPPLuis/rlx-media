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

const clamp = (v: number, lo: number, hi: number) => Math.min(hi, Math.max(lo, v));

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

type Placed = { timeline: Timeline; trackId: string; start: number } | { error: string };

/**
 * Where an item of a track kind and length goes when it is added at `at`: on
 * the given track when it fits there, otherwise on the first track of the
 * kind that is free at `at`, on a new track, or in the first room further on.
 */
function place(timeline: Timeline, kind: TrackKind, length: number, at: number, trackId: string | undefined, full: string): Placed {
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
  if (!target || start === null) return { error: full };
  return { timeline: next, trackId: target.id, start };
}

function appendItem(timeline: Timeline, trackId: string, item: Item): Timeline {
  return { tracks: timeline.tracks.map((t) => (t.id === trackId ? { ...t, items: [...t.items, item] } : t)) };
}

export type AddResult = { timeline: Timeline; item: Clip } | { error: string };

/**
 * Adds a file to the timeline at `at`, on the given track when the file fits
 * there (see `place`). Video files go on video tracks with their sound.
 * `part` picks a piece of the file (where in it to start and how long) in
 * place of the whole; the caller keeps it inside the file.
 */
export function addClip(
  timeline: Timeline,
  source: Source,
  at: number,
  trackId?: string,
  part?: { offset: number; length: number },
): AddResult {
  // A video file without a picture is only sound.
  const kind = source.kind === "video" && source.has_video === false ? "audio" : trackKindFor(source.kind);
  const length = part ? Math.max(1, Math.round(part.length)) : clipLength(source);
  const placed = place(timeline, kind, length, at, trackId, "There is no room for this clip. Remove a clip or a track first");
  if ("error" in placed) return placed;
  const item: Clip = defined<Clip>({
    id: newId("c"),
    type: "clip",
    resource_id: source.id,
    media: source.kind,
    start: placed.start,
    end: placed.start + length,
    offset: source.kind === "image" ? undefined : Math.max(0, Math.round(part?.offset ?? 0)),
  });
  return { timeline: appendItem(placed.timeline, placed.trackId, item), item };
}

/** How long a text stays on screen when it is added. */
export const TEXT_LENGTH = 3000;
export const MAX_TEXT = 500;
export const MIN_TEXT_SIZE = 8;
export const MAX_TEXT_SIZE = 1000;
export const HEX_COLOR = /^#[0-9a-fA-F]{6}$/;

export type AddTextResult = { timeline: Timeline; item: TextItem } | { error: string };

/**
 * Adds a text at `at` on a text track, in the middle of the frame, a twelfth
 * of the frame's height tall, on screen for `length` milliseconds.
 */
export function addText(timeline: Timeline, at: number, frameHeight: number, trackId?: string, length = TEXT_LENGTH): AddTextResult {
  const placed = place(timeline, "text", length, at, trackId, "There is no room for a text. Remove a text or a track first");
  if ("error" in placed) return placed;
  const item: TextItem = {
    id: newId("x"),
    type: "text",
    start: placed.start,
    end: placed.start + length,
    text: "Title",
    x: 0.5,
    y: 0.5,
    size: clamp(Math.round(frameHeight / 12), MIN_TEXT_SIZE, MAX_TEXT_SIZE),
    color: "#ffffff",
    weight: 600,
  };
  return { timeline: appendItem(placed.timeline, placed.trackId, item), item };
}

/** What can change on a text; `background: null` takes the box away. */
export type TextChange = Partial<Pick<TextItem, "text" | "x" | "y" | "size" | "color" | "weight" | "align" | "fade_in" | "fade_out">> & {
  background?: string | null;
};

/**
 * Changes a text. Positions are kept inside the frame, the size within its
 * limits and the fades within the text (a longer fade-in shortens the
 * fade-out). A blank or too long text or a color that is not a hex code
 * leaves the timeline as it is.
 */
export function updateText(timeline: Timeline, id: string, change: TextChange): Timeline {
  const found = findItem(timeline, id);
  if (!found || found.item.type !== "text") return timeline;
  const item = found.item;
  const next: TextItem = { ...item };
  if (change.text !== undefined) {
    if (!change.text.trim() || [...change.text].length > MAX_TEXT) return timeline;
    next.text = change.text;
  }
  if (change.x !== undefined) next.x = clamp(round3(change.x), 0, 1);
  if (change.y !== undefined) next.y = clamp(round3(change.y), 0, 1);
  if (change.size !== undefined) next.size = clamp(Math.round(change.size), MIN_TEXT_SIZE, MAX_TEXT_SIZE);
  if (change.color !== undefined) {
    if (!HEX_COLOR.test(change.color)) return timeline;
    next.color = change.color.toLowerCase();
  }
  if (change.background !== undefined) {
    if (change.background === null) delete next.background;
    else if (HEX_COLOR.test(change.background)) next.background = change.background.toLowerCase();
    else return timeline;
  }
  if (change.weight !== undefined) {
    if (change.weight === 400) delete next.weight;
    else next.weight = change.weight;
  }
  if (change.align !== undefined) {
    if (change.align === "center") delete next.align;
    else next.align = change.align;
  }
  setFades(next, change);
  return replaceItem(timeline, found.track, item, next);
}

/**
 * Sets the fades of an item from a change, keeping them within the item:
 * the fade-in keeps what was asked and the fade-out gives way.
 */
function setFades(next: Item, change: { fade_in?: number; fade_out?: number }) {
  const length = next.end - next.start;
  if (change.fade_in !== undefined) {
    const fade = clamp(Math.round(change.fade_in), 0, length);
    if (fade) next.fade_in = fade;
    else delete next.fade_in;
    if (next.fade_out !== undefined && fade + next.fade_out > length) next.fade_out = length - fade;
    if (!next.fade_out) delete next.fade_out;
  }
  if (change.fade_out !== undefined) {
    const fade = clamp(Math.round(change.fade_out), 0, length - (next.fade_in ?? 0));
    if (fade) next.fade_out = fade;
    else delete next.fade_out;
  }
}

/** Puts a changed item in place of the old one, or returns the timeline as it is when nothing changed. */
function replaceItem(timeline: Timeline, track: Track, item: Item, next: Item): Timeline {
  if (JSON.stringify(next) === JSON.stringify(item)) return timeline;
  return replaceTrack(timeline, { ...track, items: fixTransitions(track.items.map((i) => (i.id === item.id ? next : i))) });
}

export const MIN_TRANSITION = 100;
export const MAX_TRANSITION = 5000;
export const MAX_VOLUME = 2;
/** How long a transition is when it is picked. */
export const TRANSITION_LENGTH = 500;

/** Transitions that come from the previous clip rather than from the tracks below. */
export const needsPrevious = (kind: TransitionKind) => kind !== "fade";

/** The clip on a track that ends exactly where an item starts. */
function previousClip(items: Item[], item: Item): Clip | null {
  return items.find((i): i is Clip => i.type === "clip" && i !== item && i.id !== item.id && i.end === item.start) ?? null;
}

/**
 * How long a transition into a clip can be: a fade at most as long as the
 * clip, the others also no longer than the clip right before it (0 when there
 * is none). Null when the clip cannot have a transition at all.
 */
export function transitionRoom(timeline: Timeline, id: string): { fade: number; previous: number } | null {
  const found = findItem(timeline, id);
  if (!found || found.item.type !== "clip" || found.track.kind !== "video") return null;
  const fade = Math.min(MAX_TRANSITION, found.item.end - found.item.start);
  if (fade < MIN_TRANSITION) return null;
  const previous = previousClip(found.track.items, found.item);
  const fromPrevious = previous ? Math.min(fade, previous.end - previous.start) : 0;
  return { fade, previous: fromPrevious >= MIN_TRANSITION ? fromPrevious : 0 };
}

/** What can change on a clip; `transition: null` takes it away. */
export type ClipChange = { volume?: number; fade_in?: number; fade_out?: number; transition?: Transition | null };

/**
 * Changes a clip's sound and how it comes in. Volume goes from 0 to 2 (1 is
 * stored as absent) and is not for images; fades are for clips on audio
 * tracks and stay within the clip; transitions are for clips on video tracks
 * and are shortened to fit (see `transitionRoom`). A transition that cannot
 * be had leaves the timeline as it is.
 */
export function updateClip(timeline: Timeline, id: string, change: ClipChange): Timeline {
  const found = findItem(timeline, id);
  if (!found || found.item.type !== "clip") return timeline;
  const { track, item } = found;
  const next: Clip = { ...item };
  if (change.volume !== undefined && item.media !== "image" && Number.isFinite(change.volume)) {
    const volume = clamp(Math.round(change.volume * 100) / 100, 0, MAX_VOLUME);
    if (volume === 1) delete next.volume;
    else next.volume = volume;
  }
  if (track.kind === "audio") setFades(next, change);
  if (change.transition !== undefined && track.kind === "video") {
    if (change.transition === null) delete next.transition;
    else {
      const room = transitionRoom(timeline, id);
      const { kind, duration } = change.transition;
      const max = room ? (needsPrevious(kind) ? room.previous : room.fade) : 0;
      if (!max || !Number.isFinite(duration)) return timeline;
      next.transition = { kind, duration: clamp(Math.round(duration), MIN_TRANSITION, max) };
    }
  }
  return replaceItem(timeline, track, item, next);
}

/** A clip coming in with its transition at a time on a track, and how far along it is (0 to 1). */
export type TransitionState = { clip: Clip; kind: TransitionKind; progress: number; previous: Clip | null };

/**
 * The transition playing on a track at `time`, if any. The previous clip is
 * there for the kinds that come from it.
 */
export function transitionAt(track: Track, time: number): TransitionState | null {
  const item = itemAt(track.items, time);
  if (!item || item.type !== "clip" || !item.transition) return null;
  const { kind, duration } = item.transition;
  if (time >= item.start + duration) return null;
  const previous = needsPrevious(kind) ? previousClip(track.items, item) : null;
  return { clip: item, kind, progress: clamp((time - item.start) / duration, 0, 1), previous };
}

/** How a layer is drawn during a transition, as CSS values. */
export type Look = { opacity?: number; clipPath?: string; transform?: string };

/**
 * How the incoming clip and the previous one look partway through a
 * transition. A fade and a dissolve raise the incoming clip's opacity (a fade
 * over the tracks below, a dissolve over the previous clip's last frame); a
 * wipe uncovers it from left to right; a slide pushes the previous clip out
 * to the left. Null for the previous clip means it is not drawn.
 */
export function transitionLooks(kind: TransitionKind, progress: number): { incoming: Look; outgoing: Look | null } {
  const p = clamp(progress, 0, 1);
  const pct = (v: number) => `${Math.round(v * 10000) / 100}%`;
  switch (kind) {
    case "fade":
      return { incoming: { opacity: p }, outgoing: null };
    case "dissolve":
      return { incoming: { opacity: p }, outgoing: {} };
    case "wipe":
      return { incoming: { clipPath: `inset(0 ${pct(1 - p)} 0 0)` }, outgoing: {} };
    case "slide":
      return { incoming: { transform: `translateX(${pct(1 - p)})` }, outgoing: { transform: `translateX(${pct(-p)})` } };
  }
}

const round3 = (v: number) => Math.round(v * 1000) / 1000;

/** How far an item has faded in or out at `time`, from 0 (gone) to 1. */
export function fadeLevel(item: Item, time: number) {
  let level = 1;
  if (item.fade_in) level = Math.min(level, (time - item.start) / item.fade_in);
  if (item.fade_out) level = Math.min(level, (item.end - time) / item.fade_out);
  return clamp(level, 0, 1);
}

/** Clips whose file is not among `available`, in timeline order (by start, then track). */
export function missingClips(timeline: Timeline, available: Set<string>): { track: Track; item: Clip }[] {
  const found: { track: Track; item: Clip }[] = [];
  for (const track of timeline.tracks) {
    for (const item of track.items) if (item.type === "clip" && !available.has(item.resource_id)) found.push({ track, item });
  }
  // Stable sort keeps the track order for clips that start together.
  return found.sort((a, b) => a.item.start - b.item.start);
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

/** The shortest item a trim or a cut leaves, in milliseconds. */
export const MIN_LENGTH = 100;

/** Whether an item has a place in its file that moves with its start. */
const hasOffset = (item: Item): item is Clip => item.type === "clip" && item.media !== "image";

/** Keeps fades inside the item: together they are never longer than it. */
function fitFades<T extends Item>(item: T): T {
  const length = item.end - item.start;
  let fadeIn = item.fade_in;
  let fadeOut = item.fade_out;
  if (fadeIn !== undefined) fadeIn = Math.min(fadeIn, length);
  if (fadeOut !== undefined) fadeOut = Math.min(fadeOut, length - (fadeIn ?? 0));
  if (fadeIn === item.fade_in && fadeOut === item.fade_out) return item;
  const next = { ...item, fade_in: fadeIn, fade_out: fadeOut };
  if (!fadeIn) delete next.fade_in;
  if (!fadeOut) delete next.fade_out;
  return next;
}

function replaceTrack(timeline: Timeline, track: Track): Timeline {
  return { tracks: timeline.tracks.map((t) => (t.id === track.id ? track : t)) };
}

/**
 * The start nearest to `at` where an item of `length` fits between the other
 * items, from 0 to four hours. Null when no gap is long enough.
 */
export function nearestSlot(items: Item[], at: number, length: number): number | null {
  const sorted = [...items].sort((a, b) => a.start - b.start);
  const want = Math.round(at);
  let best: number | null = null;
  let gapStart = 0;
  for (let i = 0; i <= sorted.length; i++) {
    const gapEnd = i < sorted.length ? sorted[i].start : MAX_TIME;
    if (gapEnd - gapStart >= length) {
      const start = clamp(want, gapStart, gapEnd - length);
      if (best === null || Math.abs(start - want) < Math.abs(best - want)) best = start;
    }
    if (i < sorted.length) gapStart = Math.max(gapStart, sorted[i].end);
  }
  return best;
}

/**
 * Moves a start so that the item's start or end lands on the nearest point
 * within `distance`, when one is that close.
 */
export function snapStart(start: number, length: number, points: number[], distance: number): number {
  let best = start;
  let bestGap = distance;
  for (const p of points) {
    for (const candidate of [p, p - length]) {
      const gap = Math.abs(candidate - start);
      if (gap <= bestGap) {
        bestGap = gap;
        best = candidate;
      }
    }
  }
  return best;
}

/** Snaps one time to the nearest point within `distance`. */
export function snapTime(time: number, points: number[], distance: number): number {
  let best = time;
  let bestGap = distance;
  for (const p of points) {
    const gap = Math.abs(p - time);
    if (gap <= bestGap) {
      bestGap = gap;
      best = p;
    }
  }
  return best;
}

/** The starts and ends of every item except some, and the start of the timeline. */
export function edges(timeline: Timeline, except: string): number[] {
  const points = [0];
  for (const track of timeline.tracks) {
    for (const item of track.items) if (item.id !== except) points.push(item.start, item.end);
  }
  return points;
}

/**
 * Drags an item by `delta` milliseconds, onto another track of its kind when
 * `trackId` names one. It snaps to `points` within `distance` and lands in the
 * nearest gap that holds it. Returns the timeline unchanged when it cannot go.
 */
export function moveItem(
  timeline: Timeline,
  id: string,
  trackId: string,
  delta: number,
  points: number[] = [],
  distance = 0,
): Timeline {
  const found = findItem(timeline, id);
  if (!found) return timeline;
  const { track: from, item } = found;
  let to = timeline.tracks.find((t) => t.id === trackId);
  if (!to || to.kind !== from.kind || (to !== from && to.items.length >= MAX_ITEMS)) to = from;
  const length = item.end - item.start;
  const wanted = snapStart(Math.round(item.start + delta), length, points, distance);
  const others = to.items.filter((i) => i.id !== id);
  const start = nearestSlot(others, wanted, length);
  if (start === null || (start === item.start && to === from)) return timeline;
  const moved = { ...item, start, end: start + length };
  if (to === from) {
    return replaceTrack(timeline, { ...from, items: fixTransitions(from.items.map((i) => (i.id === id ? moved : i))) });
  }
  const left = replaceTrack(timeline, { ...from, items: fixTransitions(from.items.filter((i) => i.id !== id)) });
  return replaceTrack(left, { ...to, items: fixTransitions([...others, moved]) });
}

/**
 * Moves one edge of an item to `time`. The item stays at least MIN_LENGTH
 * long, clear of its neighbours, and inside its file: a clip's start cannot go
 * before the file begins and its end not past where the file ends (`source`
 * is that file's length; unknown means the clip can only get shorter).
 */
export function trimItem(
  timeline: Timeline,
  id: string,
  edge: "start" | "end",
  time: number,
  source: number | null,
  points: number[] = [],
  distance = 0,
): Timeline {
  const found = findItem(timeline, id);
  if (!found) return timeline;
  const { track, item } = found;
  const others = track.items.filter((i) => i.id !== id);
  const wanted = snapTime(Math.round(time), points, distance);
  let next: Item;
  if (edge === "start") {
    let lo = Math.max(0, ...others.filter((i) => i.end <= item.start).map((i) => i.end));
    if (hasOffset(item)) lo = Math.max(lo, item.start - (item.offset ?? 0));
    const hi = item.end - MIN_LENGTH;
    if (lo > hi) return timeline;
    const start = clamp(wanted, lo, hi);
    if (start === item.start) return timeline;
    next = { ...item, start };
    if (hasOffset(item)) (next as Clip).offset = (item.offset ?? 0) + (start - item.start);
  } else {
    let hi = Math.min(MAX_TIME, ...others.filter((i) => i.start >= item.end).map((i) => i.start));
    if (hasOffset(item)) hi = Math.min(hi, source === null ? item.end : item.start + source - (item.offset ?? 0));
    const lo = item.start + MIN_LENGTH;
    if (lo > hi) return timeline;
    const end = clamp(wanted, lo, hi);
    if (end === item.end) return timeline;
    next = { ...item, end };
  }
  next = fitFades(next);
  return replaceTrack(timeline, { ...track, items: fixTransitions(track.items.map((i) => (i.id === id ? next : i))) });
}

export type CutResult = { timeline: Timeline; ids: string[] } | { error: string };

/**
 * Cuts items in two at `time`. The second part goes on where the first stops
 * in the file; the first keeps the transition and the fade-in, the second the
 * fade-out. Items the time does not cut at least MIN_LENGTH from an edge are
 * left alone; when none is cut, the result says why.
 */
export function cutItems(timeline: Timeline, ids: Iterable<string>, time: number): CutResult {
  const t = Math.round(time);
  const wanted = new Set(ids);
  const made: string[] = [];
  let full = false;
  const tracks = timeline.tracks.map((track) => {
    const cut = track.items.filter((i) => wanted.has(i.id) && i.start + MIN_LENGTH <= t && t <= i.end - MIN_LENGTH);
    if (cut.length === 0) return track;
    if (track.items.length + cut.length > MAX_ITEMS) {
      full = true;
      return track;
    }
    const items: Item[] = [];
    for (const item of track.items) {
      if (!cut.includes(item)) {
        items.push(item);
        continue;
      }
      const first = { ...item, end: t };
      delete first.fade_out;
      const second = { ...item, id: newId(item.type === "clip" ? "c" : "x"), start: t };
      delete second.fade_in;
      if (second.type === "clip") delete second.transition;
      if (hasOffset(second)) second.offset = (second.offset ?? 0) + (t - item.start);
      items.push(fitFades(first), fitFades(second));
      made.push(second.id);
    }
    return { ...track, items: fixTransitions(items) };
  });
  if (made.length === 0) {
    if (full) return { error: "The track is full. Remove a clip first" };
    return { error: "Move the playhead inside a clip to cut it" };
  }
  return { timeline: { tracks }, ids: made };
}

/**
 * The pair of clips an item joins with: it and the clip right after it, or
 * the one right before it, when both play the same file without a jump.
 */
export function joinPair(timeline: Timeline, id: string): [Clip, Clip] | null {
  const found = findItem(timeline, id);
  if (!found || found.item.type !== "clip") return null;
  const item = found.item;
  const fits = (a: Clip, b: Item): b is Clip =>
    b.type === "clip" &&
    b.id !== a.id &&
    b.start === a.end &&
    b.resource_id === a.resource_id &&
    b.media === a.media &&
    (a.media === "image" || (b.offset ?? 0) === (a.offset ?? 0) + (a.end - a.start));
  const after = found.track.items.find((i) => fits(item, i));
  if (after && after.type === "clip") return [item, after];
  const before = found.track.items.find((i): i is Clip => i.type === "clip" && fits(i, item));
  return before ? [before, item] : null;
}

export type JoinResult = { timeline: Timeline; id: string } | { error: string };

/** Joins an item with the clip it continues into one (see `joinPair`). */
export function joinItems(timeline: Timeline, id: string): JoinResult {
  const pair = joinPair(timeline, id);
  if (!pair) return { error: "Only touching clips of the same file that play on without a jump can be joined" };
  const [first, second] = pair;
  const joined: Clip = { ...first, end: second.end };
  if (second.fade_out !== undefined) joined.fade_out = second.fade_out;
  else delete joined.fade_out;
  const found = findItem(timeline, first.id)!;
  const items = found.track.items.filter((i) => i.id !== second.id).map((i) => (i.id === first.id ? fitFades(joined) : i));
  return { timeline: replaceTrack(timeline, { ...found.track, items: fixTransitions(items) }), id: first.id };
}

// Tracks ----------------------------------------------------------------------------

export const MAX_TRACK_NAME = 50;

/** Renames a track; a blank or too long name is refused with null. */
export function renameTrack(timeline: Timeline, id: string, name: string): Timeline | null {
  const trimmed = name.trim();
  if (!trimmed || [...trimmed].length > MAX_TRACK_NAME) return null;
  const track = timeline.tracks.find((t) => t.id === id);
  if (!track) return null;
  if (track.name === trimmed) return timeline;
  return replaceTrack(timeline, { ...track, name: trimmed });
}

/** Removes a track with everything on it. */
export function removeTrack(timeline: Timeline, id: string): Timeline {
  if (!timeline.tracks.some((t) => t.id === id)) return timeline;
  return { tracks: timeline.tracks.filter((t) => t.id !== id) };
}

/** Whether a track of a kind can be muted (it has sound) or hidden (it has a picture). */
export const canMute = (kind: TrackKind) => kind !== "text";
export const canHide = (kind: TrackKind) => kind !== "audio";

/** Turns a track's sound or picture on or off. Off is stored, on is the default. */
export function setTrackFlag(timeline: Timeline, id: string, flag: "muted" | "hidden", on: boolean): Timeline {
  const track = timeline.tracks.find((t) => t.id === id);
  if (!track || (flag === "muted" ? !canMute(track.kind) : !canHide(track.kind))) return timeline;
  if (!!track[flag] === on) return timeline;
  const next = { ...track };
  if (on) next[flag] = true;
  else delete next[flag];
  return replaceTrack(timeline, next);
}

// Zoom ------------------------------------------------------------------------------

/** Timeline zoom levels in pixels per second. */
export const ZOOM_LEVELS = [5, 10, 20, 40, 80, 160, 320];
export const DEFAULT_ZOOM = 80;

export function zoomStep(scale: number, direction: 1 | -1) {
  const index = ZOOM_LEVELS.indexOf(scale);
  const at = index < 0 ? ZOOM_LEVELS.indexOf(DEFAULT_ZOOM) : index;
  return ZOOM_LEVELS[clamp(at + direction, 0, ZOOM_LEVELS.length - 1)];
}

/** Seconds between ruler labels at a scale, so labels stay at least 56 px apart. */
export function rulerStep(scale: number) {
  const steps = [1, 2, 5, 10, 15, 30, 60, 120, 300, 600, 900, 1800];
  return steps.find((s) => s * scale >= 56) ?? 3600;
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
