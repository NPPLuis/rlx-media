// The video editor's actions as tools for the assistant: their definitions,
// sent to Claude with every message, and the code that runs a call against
// the timeline. Plain data in and out, so the editor applies the result as one
// undoable change and the tests can run it with node.

import type { ToolCall, ToolDefinition } from "../ai/assistant.ts";
import {
  addClip,
  addText,
  addTrack,
  canHide,
  canMute,
  cutItems,
  duration,
  findItem,
  HEX_COLOR,
  joinItems,
  MAX_ITEMS,
  MAX_TEXT,
  MAX_TEXT_SIZE,
  MAX_TIME,
  MAX_TRACK_NAME,
  MAX_TRACKS,
  MAX_TRANSITION,
  MAX_VOLUME,
  MIN_LENGTH,
  MIN_TEXT_SIZE,
  MIN_TRANSITION,
  moveItem,
  needsPrevious,
  removeItems,
  removeTrack,
  renameTrack,
  setTrackFlag,
  TEXT_LENGTH,
  transitionRoom,
  trimItem,
  updateClip,
  updateText,
  type Clip,
  type Item,
  type Source,
  type TextChange,
  type TextItem,
  type Timeline,
  type Track,
  type TrackKind,
  type TransitionKind,
} from "./timeline.ts";

/** A brand file the editor can put on the timeline. */
export type VideoFile = Source;

export type Frame = { width: number; height: number; fps: number };

/** What a tool needs from the editor. */
export type VideoToolEnv = {
  /** The timeline as it is now; read after any wait, since the person may edit meanwhile. */
  timeline: () => Timeline;
  selected: () => string | null;
  /** Where the playhead is, in milliseconds. */
  time: () => number;
  frame: () => Frame;
  /** The brand's files that can go on the timeline; null when they cannot be loaded. */
  files: () => Promise<VideoFile[] | null>;
};

/** What a call did: the text for Claude, and what to apply when it changed something. */
export type VideoToolResult = {
  content: string;
  isError: boolean;
  timeline?: Timeline;
  /** The item to select; null clears the selection. */
  selected?: string | null;
  /** Where to put the playhead. */
  time?: number;
};

const TRANSITIONS: TransitionKind[] = ["fade", "dissolve", "wipe", "slide"];

const ms = (description: string) => ({ type: "integer", minimum: 0, maximum: MAX_TIME, description: `${description} In milliseconds.` });
const ids = { type: "array", items: { type: "string" }, minItems: 1, maxItems: 500 };

const textProperties = {
  text: { type: "string", minLength: 1, maxLength: MAX_TEXT, description: "The words. Use \\n for a line break." },
  x: { type: "number", minimum: 0, maximum: 1, description: "The text's centre across the frame, from 0 (left edge) to 1 (right edge)." },
  y: { type: "number", minimum: 0, maximum: 1, description: "The text's centre down the frame, from 0 (top) to 1 (bottom)." },
  size: { type: "integer", minimum: MIN_TEXT_SIZE, maximum: MAX_TEXT_SIZE, description: "Font size in pixels of the frame." },
  color: { type: "string", pattern: "^#[0-9a-fA-F]{6}$", description: "A hex color like #ffffff." },
  background: {
    type: ["string", "null"],
    pattern: "^#[0-9a-fA-F]{6}$",
    description: "A box behind the text in a hex color, or null for none.",
  },
  weight: { type: "integer", enum: [400, 600], description: "400 is regular, 600 semibold." },
  align: { type: "string", enum: ["left", "center", "right"], description: "How lines line up with each other." },
  fade_in_ms: ms("How long the text fades in."),
  fade_out_ms: ms("How long the text fades out."),
};

/** The tools the video editor offers the assistant. */
export const videoTools: ToolDefinition[] = [
  {
    name: "get_timeline",
    description:
      "Read the open video: frame size, frames per second, length, playhead, the selected item, and every track (the first track is drawn on top) with its clips and texts. Times are in milliseconds. Read it before changing the video.",
    input_schema: { type: "object", properties: {} },
  },
  {
    name: "list_brand_files",
    description: "List the brand's video, audio and image files that can be put on the timeline, with their ids, kinds and lengths.",
    input_schema: { type: "object", properties: {} },
  },
  {
    name: "add_clip",
    description:
      "Put one of the brand's files (from list_brand_files) on the timeline and select it. Video goes on a video track with its sound, audio on an audio track, images on a video track for 3 seconds by default. It goes on the given track when it fits there, otherwise on a free track of its kind or a new one.",
    input_schema: {
      type: "object",
      properties: {
        resource_id: { type: "string", description: "The file's id." },
        at_ms: ms("Where on the timeline it starts. Defaults to the playhead."),
        track_id: { type: "string", description: "The track to put it on, when it has room." },
        offset_ms: ms("Video and audio only: where in the file the clip begins. Defaults to 0."),
        length_ms: { ...ms("How long the clip plays. Defaults to the rest of the file, or 3 seconds for an image."), minimum: MIN_LENGTH },
      },
      required: ["resource_id"],
    },
  },
  {
    name: "add_text",
    description:
      "Add a text overlay and select it. Without a position it is centred; without a size it is a twelfth of the frame's height; it is white and semibold unless told otherwise.",
    input_schema: {
      type: "object",
      properties: {
        ...textProperties,
        at_ms: ms("When it appears. Defaults to the playhead."),
        length_ms: { ...ms("How long it stays on screen. Defaults to 3 seconds."), minimum: MIN_LENGTH },
        track_id: { type: "string", description: "The text track to put it on, when it has room." },
      },
      required: ["text"],
    },
  },
  {
    name: "update_text",
    description: "Change a text overlay's words, position, size, colors, weight, alignment or fades. Fades stay within the text's length.",
    input_schema: {
      type: "object",
      properties: {
        id: { type: "string" },
        changes: { type: "object", properties: textProperties, additionalProperties: false },
      },
      required: ["id", "changes"],
    },
  },
  {
    name: "update_clip",
    description:
      "Change a clip's sound or how it comes in. volume is for video and audio clips; fades are for clips on audio tracks; a transition is for clips on video tracks (fade comes from the tracks below, the others from the clip that ends exactly where this one starts) and is shortened to fit.",
    input_schema: {
      type: "object",
      properties: {
        id: { type: "string" },
        changes: {
          type: "object",
          properties: {
            volume: { type: "number", minimum: 0, maximum: MAX_VOLUME, description: "1 is the file's own level, 0 silent, 2 twice as loud." },
            fade_in_ms: ms("How long the sound fades in."),
            fade_out_ms: ms("How long the sound fades out."),
            transition: {
              type: ["object", "null"],
              properties: {
                kind: { type: "string", enum: TRANSITIONS },
                duration_ms: { type: "integer", minimum: MIN_TRANSITION, maximum: MAX_TRANSITION },
              },
              required: ["kind", "duration_ms"],
              description: "How the clip comes in, or null for a hard cut.",
            },
          },
          additionalProperties: false,
        },
      },
      required: ["id", "changes"],
    },
  },
  {
    name: "move_item",
    description:
      "Move a clip or text to another time, and onto another track of the same kind when track_id is given. It keeps its length and lands in the nearest gap that holds it; the result says where.",
    input_schema: {
      type: "object",
      properties: {
        id: { type: "string" },
        start_ms: ms("Where it should start."),
        track_id: { type: "string", description: "Another track of the same kind." },
      },
      required: ["id", "start_ms"],
    },
  },
  {
    name: "trim_item",
    description:
      "Move the start or the end of a clip or text (or both) to a timeline time. A clip shows the same picture at the same moment as before; trimming its start skips into the file. It stays clear of its neighbours, inside its file and at least 100 ms long; the result says where the edges landed.",
    input_schema: {
      type: "object",
      properties: {
        id: { type: "string" },
        start_ms: ms("The new start on the timeline."),
        end_ms: ms("The new end on the timeline."),
      },
      required: ["id"],
    },
  },
  {
    name: "cut_items",
    description:
      "Cut clips or texts in two at a time. Without ids it cuts everything playing at that time. To take a piece out of the middle, cut at both ends of the piece and delete it.",
    input_schema: {
      type: "object",
      properties: { at_ms: ms("Where to cut."), ids },
      required: ["at_ms"],
    },
  },
  {
    name: "join_clips",
    description: "Join a clip with the clip right before or after it, when both play the same file on without a jump (for example two halves of a cut).",
    input_schema: { type: "object", properties: { id: { type: "string" } }, required: ["id"] },
  },
  {
    name: "delete_items",
    description: "Delete clips and texts. The gaps they leave stay.",
    input_schema: { type: "object", properties: { ids }, required: ["ids"] },
  },
  {
    name: "add_track",
    description: "Add an empty track. Text tracks go on top, video above audio. A video has at most 20 tracks.",
    input_schema: {
      type: "object",
      properties: { kind: { type: "string", enum: ["video", "audio", "text"] } },
      required: ["kind"],
    },
  },
  {
    name: "update_track",
    description: "Rename a track, mute it (video and audio tracks) or hide it (video and text tracks).",
    input_schema: {
      type: "object",
      properties: {
        id: { type: "string" },
        name: { type: "string", minLength: 1, maxLength: MAX_TRACK_NAME },
        muted: { type: "boolean" },
        hidden: { type: "boolean" },
      },
      required: ["id"],
    },
  },
  {
    name: "delete_track",
    description: "Delete a track with everything on it.",
    input_schema: { type: "object", properties: { id: { type: "string" } }, required: ["id"] },
  },
  {
    name: "select_item",
    description: "Select a clip or text in the editor so the person sees it and its settings. null clears the selection.",
    input_schema: { type: "object", properties: { id: { type: ["string", "null"] } }, required: ["id"] },
  },
  {
    name: "set_playhead",
    description: "Move the playhead, so the preview shows that moment.",
    input_schema: { type: "object", properties: { at_ms: ms("Where to put it.") }, required: ["at_ms"] },
  },
];

// Reading the input -----------------------------------------------------------------

type Input = Record<string, unknown>;

class Problems {
  list: string[] = [];
  add(message: string) {
    this.list.push(message);
  }
  get any() {
    return this.list.length > 0;
  }
  toString() {
    return this.list.join(" ");
  }
}

function asInput(value: unknown): Input | null {
  return value && typeof value === "object" && !Array.isArray(value) ? (value as Input) : null;
}

function number(input: Input, key: string, problems: Problems, min: number, max: number, required = false): number | undefined {
  const value = input[key];
  if (value === undefined) {
    if (required) problems.add(`${key} is required.`);
    return undefined;
  }
  if (typeof value !== "number" || !Number.isFinite(value) || value < min || value > max) {
    problems.add(`${key} must be a number from ${min} to ${max}.`);
    return undefined;
  }
  return value;
}

function time(input: Input, key: string, problems: Problems, required = false, min = 0): number | undefined {
  const value = number(input, key, problems, min, MAX_TIME, required);
  return value === undefined ? undefined : Math.round(value);
}

function text(input: Input, key: string, problems: Problems, max: number, required = false): string | undefined {
  const value = input[key];
  if (value === undefined) {
    if (required) problems.add(`${key} is required.`);
    return undefined;
  }
  if (typeof value !== "string" || !value.trim() || [...value].length > max) {
    problems.add(`${key} must be text of 1 to ${max} characters.`);
    return undefined;
  }
  return value;
}

function oneOf<T extends string | number>(input: Input, key: string, options: readonly T[], problems: Problems, required = false): T | undefined {
  const value = input[key];
  if (value === undefined) {
    if (required) problems.add(`${key} is required.`);
    return undefined;
  }
  if (!options.includes(value as T)) {
    problems.add(`${key} must be one of ${options.join(", ")}.`);
    return undefined;
  }
  return value as T;
}

function boolean(input: Input, key: string, problems: Problems): boolean | undefined {
  const value = input[key];
  if (value === undefined) return undefined;
  if (typeof value !== "boolean") {
    problems.add(`${key} must be true or false.`);
    return undefined;
  }
  return value;
}

function unknownKeys(input: Input, known: string[], problems: Problems) {
  const unknown = Object.keys(input).filter((key) => !known.includes(key));
  if (unknown.length > 0) problems.add(`Unknown properties: ${unknown.join(", ")}.`);
}

/** Reads `id` as an item on the timeline. */
function itemId(input: Input, timeline: Timeline, problems: Problems): { track: Track; item: Item } | null {
  const id = input.id;
  if (typeof id !== "string" || !id) {
    problems.add("id is required.");
    return null;
  }
  const found = findItem(timeline, id);
  if (!found) problems.add(`No clip or text has the id ${id}. Read the timeline for the current ids.`);
  return found;
}

/** Reads `ids`: items on the timeline, each once. */
function itemIds(input: Input, timeline: Timeline, problems: Problems): string[] {
  const value = input.ids;
  if (!Array.isArray(value) || value.length === 0 || value.some((id) => typeof id !== "string")) {
    problems.add("ids must be a list of clip and text ids.");
    return [];
  }
  const unknown = value.filter((id) => !findItem(timeline, id));
  if (unknown.length > 0) problems.add(`No clip or text has the id ${unknown.join(", ")}. Read the timeline for the current ids.`);
  return [...new Set(value as string[])];
}

/** Reads a track id; `kind` limits it to tracks of that kind. */
function trackId(input: Input, key: string, timeline: Timeline, problems: Problems, kind?: TrackKind): Track | undefined {
  const value = input[key];
  if (value === undefined) return undefined;
  const track = typeof value === "string" ? timeline.tracks.find((t) => t.id === value) : undefined;
  if (!track) {
    problems.add(`No track has the id ${String(value)}. Read the timeline for the current ids.`);
    return undefined;
  }
  if (kind && track.kind !== kind) {
    problems.add(`The track "${track.name}" is a ${track.kind} track; this needs a ${kind} track.`);
    return undefined;
  }
  return track;
}

function fail(message: string): VideoToolResult {
  return { content: message, isError: true };
}

// Describing the video ----------------------------------------------------------------

const seconds = (ms: number) => `${Math.round(ms / 100) / 10} s`;

function itemLabel(item: Item, names: Map<string, string>) {
  if (item.type === "text") return `the text "${item.text.length > 40 ? `${item.text.slice(0, 40)}…` : item.text}"`;
  const name = names.get(item.resource_id);
  return name ? `the ${item.media} clip "${name}"` : `the ${item.media} clip`;
}

/** A clip or text as Claude reads it: the tools' own property names, defaults left out. */
export function describeItem(item: Item, files: Map<string, VideoFile> | null): Record<string, unknown> {
  const out: Record<string, unknown> = { id: item.id, type: item.type, start_ms: item.start, end_ms: item.end };
  if (item.type === "clip") {
    const file = files?.get(item.resource_id);
    out.media = item.media;
    out.resource_id = item.resource_id;
    if (file) out.file = file.name;
    else if (files) out.missing = true;
    if (item.offset !== undefined) out.offset_ms = item.offset;
    if (file && item.media !== "image" && file.duration_ms !== null) out.file_length_ms = file.duration_ms;
    if (item.volume !== undefined) out.volume = item.volume;
    if (item.transition) out.transition = { kind: item.transition.kind, duration_ms: item.transition.duration };
  } else {
    out.text = item.text;
    out.x = item.x;
    out.y = item.y;
    out.size = item.size;
    out.color = item.color;
    if (item.background) out.background = item.background;
    out.weight = item.weight ?? 400;
    out.align = item.align ?? "center";
  }
  if (item.fade_in) out.fade_in_ms = item.fade_in;
  if (item.fade_out) out.fade_out_ms = item.fade_out;
  return out;
}

/** What get_timeline returns. */
export function describeTimeline(env: { timeline: Timeline; selected: string | null; time: number; frame: Frame }, files: VideoFile[] | null): string {
  const { timeline, frame } = env;
  const byId = files ? new Map(files.map((f) => [f.id, f])) : null;
  return JSON.stringify({
    width: frame.width,
    height: frame.height,
    fps: frame.fps,
    length_ms: duration(timeline),
    playhead_ms: Math.round(env.time),
    selected: env.selected && findItem(timeline, env.selected) ? env.selected : null,
    ...(files === null && { note: "The brand's files could not be loaded, so file names are left out." }),
    tracks: timeline.tracks.map((track) => ({
      id: track.id,
      kind: track.kind,
      name: track.name,
      ...(track.muted && { muted: true }),
      ...(track.hidden && { hidden: true }),
      items: [...track.items].sort((a, b) => a.start - b.start).map((item) => describeItem(item, byId)),
    })),
  });
}

/** The short note on where the person is, sent with each message. */
export function videoContext(name: string, frame: Frame, timeline: Timeline, time: number, selected: string | null, names: Map<string, string>): string {
  const items = timeline.tracks.reduce((n, t) => n + t.items.length, 0);
  const found = selected ? findItem(timeline, selected) : null;
  return [
    `The video editor is open on the video "${name}": ${frame.width} by ${frame.height} pixels at ${frame.fps} frames per second, ${seconds(duration(timeline))} long, with ${timeline.tracks.length} ${timeline.tracks.length === 1 ? "track" : "tracks"} and ${items} ${items === 1 ? "item" : "items"}.`,
    `The playhead is at ${Math.round(time)} ms.`,
    found
      ? `Selected: ${itemLabel(found.item, names)} (${found.item.id}) on the track "${found.track.name}", from ${found.item.start} to ${found.item.end} ms.`
      : "Nothing is selected.",
  ].join("\n");
}

// Running a call ----------------------------------------------------------------------

/** Runs one tool call. Never throws: a refused call explains itself to Claude. */
export async function runVideoTool(call: Pick<ToolCall, "name" | "input">, env: VideoToolEnv): Promise<VideoToolResult> {
  const input = asInput(call.input ?? {});
  if (!input) return fail("The input must be an object.");
  try {
    switch (call.name) {
      case "get_timeline": {
        const files = await env.files();
        const state = { timeline: env.timeline(), selected: env.selected(), time: env.time(), frame: env.frame() };
        return { content: describeTimeline(state, files), isError: false };
      }
      case "list_brand_files":
        return await listFiles(env);
      case "add_clip":
        return await addClipTool(input, env);
      case "add_text":
        return addTextTool(input, env);
      case "update_text":
        return updateTextTool(input, env);
      case "update_clip":
        return updateClipTool(input, env);
      case "move_item":
        return moveTool(input, env);
      case "trim_item":
        return await trimTool(input, env);
      case "cut_items":
        return cutTool(input, env);
      case "join_clips":
        return joinTool(input, env);
      case "delete_items":
        return deleteTool(input, env);
      case "add_track":
        return addTrackTool(input, env);
      case "update_track":
        return updateTrackTool(input, env);
      case "delete_track":
        return deleteTrackTool(input, env);
      case "select_item":
        return selectTool(input, env);
      case "set_playhead":
        return playheadTool(input);
      default:
        return fail(`The video editor has no tool named ${call.name}.`);
    }
  } catch {
    return fail("The editor could not run this tool.");
  }
}

async function listFiles(env: VideoToolEnv): Promise<VideoToolResult> {
  const files = await env.files();
  if (!files) return fail("The brand's files could not be loaded. Try again later.");
  if (files.length === 0) return { content: "The brand has no video, audio or image files yet.", isError: false };
  const shown = files.slice(0, 300).map((f) => ({
    resource_id: f.id,
    name: f.name,
    kind: f.kind,
    ...(f.kind !== "image" && { length_ms: f.duration_ms }),
    ...(f.kind === "video" && f.has_audio === false && { sound: false }),
    ...(f.kind === "video" && f.has_video === false && { picture: false }),
  }));
  const more = files.length > shown.length ? ` ${files.length - shown.length} more are left out.` : "";
  return { content: JSON.stringify(shown) + more, isError: false };
}

const placedOn = (timeline: Timeline, item: Item) => findItem(timeline, item.id)!.track.name;

async function addClipTool(input: Input, env: VideoToolEnv): Promise<VideoToolResult> {
  const problems = new Problems();
  unknownKeys(input, ["resource_id", "at_ms", "track_id", "offset_ms", "length_ms"], problems);
  const resourceId = text(input, "resource_id", problems, 100, true);
  const at = time(input, "at_ms", problems);
  const offset = time(input, "offset_ms", problems);
  const length = time(input, "length_ms", problems, false, MIN_LENGTH);
  if (problems.any) return fail(problems.toString());

  const files = await env.files();
  if (!files) return fail("The brand's files could not be loaded. Try again later.");
  const file = files.find((f) => f.id === resourceId);
  if (!file) return fail(`The brand has no usable file with the id ${resourceId}. List the brand's files for the ids.`);

  const timeline = env.timeline();
  const kind: TrackKind = file.kind === "audio" || (file.kind === "video" && file.has_video === false) ? "audio" : "video";
  const track = trackId(input, "track_id", timeline, problems, kind);
  let part: { offset: number; length: number } | undefined;
  if (file.kind === "image") {
    if (offset !== undefined) problems.add("offset_ms does not apply to an image.");
    if (length !== undefined) part = { offset: 0, length };
  } else if (offset !== undefined || length !== undefined) {
    const from = offset ?? 0;
    const fileLength = file.duration_ms;
    if (fileLength === null) {
      if (from > 0) problems.add("The file's length is not known, so the clip can only start at its beginning.");
      if (length === undefined) problems.add("length_ms is required when the file's length is not known.");
    } else if (from + MIN_LENGTH > fileLength) {
      problems.add(`offset_ms must be at most ${fileLength - MIN_LENGTH}: the file is ${fileLength} ms long.`);
    } else if (length !== undefined && from + length > fileLength) {
      problems.add(`The file is ${fileLength} ms long, so from ${from} ms the clip can be at most ${fileLength - from} ms long.`);
    }
    part = { offset: from, length: length ?? (fileLength ?? 0) - from };
  }
  if (problems.any) return fail(problems.toString());

  const result = addClip(timeline, file, at ?? env.time(), track?.id, part);
  if ("error" in result) return fail(`${result.error}.`);
  const clip = result.item;
  return {
    content: `Added the clip "${file.name}" with the id ${clip.id} on the track "${placedOn(result.timeline, clip)}" from ${clip.start} to ${clip.end} ms and selected it.`,
    isError: false,
    timeline: result.timeline,
    selected: clip.id,
  };
}

/** Reads the text properties of add_text and update_text. */
function readTextChange(input: Input, problems: Problems): TextChange {
  const change: TextChange = {};
  change.text = text(input, "text", problems, MAX_TEXT);
  change.x = number(input, "x", problems, 0, 1);
  change.y = number(input, "y", problems, 0, 1);
  const size = number(input, "size", problems, MIN_TEXT_SIZE, MAX_TEXT_SIZE);
  if (size !== undefined) change.size = Math.round(size);
  for (const key of ["color", "background"] as const) {
    const value = input[key];
    if (value === undefined) continue;
    if (value === null && key === "background") change.background = null;
    else if (typeof value === "string" && HEX_COLOR.test(value)) change[key] = value.toLowerCase();
    else problems.add(`${key} must be a hex color like #ffffff${key === "background" ? ", or null" : ""}.`);
  }
  change.weight = oneOf(input, "weight", [400, 600] as const, problems);
  change.align = oneOf(input, "align", ["left", "center", "right"] as const, problems);
  change.fade_in = time(input, "fade_in_ms", problems);
  change.fade_out = time(input, "fade_out_ms", problems);
  for (const key of Object.keys(change) as (keyof TextChange)[]) if (change[key] === undefined) delete change[key];
  return change;
}

const TEXT_KEYS = Object.keys(textProperties);

function addTextTool(input: Input, env: VideoToolEnv): VideoToolResult {
  const problems = new Problems();
  unknownKeys(input, [...TEXT_KEYS, "at_ms", "length_ms", "track_id"], problems);
  if (input.text === undefined) problems.add("text is required.");
  const change = readTextChange(input, problems);
  const at = time(input, "at_ms", problems);
  const length = time(input, "length_ms", problems, false, MIN_LENGTH);
  const timeline = env.timeline();
  const track = trackId(input, "track_id", timeline, problems, "text");
  if (problems.any) return fail(problems.toString());

  const added = addText(timeline, at ?? env.time(), env.frame().height, track?.id, length ?? TEXT_LENGTH);
  if ("error" in added) return fail(`${added.error}.`);
  const next = updateText(added.timeline, added.item.id, change);
  const item = findItem(next, added.item.id)!.item as TextItem;
  return {
    content: `Added the text with the id ${item.id} on the track "${placedOn(next, item)}" from ${item.start} to ${item.end} ms and selected it.`,
    isError: false,
    timeline: next,
    selected: item.id,
  };
}

function updateTextTool(input: Input, env: VideoToolEnv): VideoToolResult {
  const timeline = env.timeline();
  const problems = new Problems();
  const found = itemId(input, timeline, problems);
  const changes = asInput(input.changes);
  if (!changes || Object.keys(changes).length === 0) problems.add("changes must name at least one property.");
  if (problems.any || !found || !changes) return fail(problems.toString());
  if (found.item.type !== "text") return fail(`${found.item.id} is a clip; use update_clip for clips.`);
  unknownKeys(changes, TEXT_KEYS, problems);
  const change = readTextChange(changes, problems);
  if (problems.any) return fail(problems.toString());

  const next = updateText(timeline, found.item.id, change);
  if (next === timeline) return { content: "The text already looks like that.", isError: false };
  return { content: `Changed the text ${found.item.id}: ${JSON.stringify(describeItem(findItem(next, found.item.id)!.item, null))}`, isError: false, timeline: next };
}

function updateClipTool(input: Input, env: VideoToolEnv): VideoToolResult {
  const timeline = env.timeline();
  const problems = new Problems();
  const found = itemId(input, timeline, problems);
  const changes = asInput(input.changes);
  if (!changes || Object.keys(changes).length === 0) problems.add("changes must name at least one property.");
  if (problems.any || !found || !changes) return fail(problems.toString());
  const { track, item } = found;
  if (item.type !== "clip") return fail(`${item.id} is a text; use update_text for texts.`);
  unknownKeys(changes, ["volume", "fade_in_ms", "fade_out_ms", "transition"], problems);

  const volume = number(changes, "volume", problems, 0, MAX_VOLUME);
  const fadeIn = time(changes, "fade_in_ms", problems);
  const fadeOut = time(changes, "fade_out_ms", problems);
  if (volume !== undefined && item.media === "image") problems.add("An image has no sound, so volume does not apply.");
  if ((fadeIn !== undefined || fadeOut !== undefined) && track.kind !== "audio") {
    problems.add("Sound fades are for clips on audio tracks; on a video track use a transition.");
  }

  let transition: Clip["transition"] | null | undefined;
  if (changes.transition === null) transition = null;
  else if (changes.transition !== undefined) {
    const raw = asInput(changes.transition);
    if (!raw) problems.add("transition must be an object with kind and duration_ms, or null.");
    else {
      const kind = oneOf(raw, "kind", TRANSITIONS, problems, true);
      const length = time(raw, "duration_ms", problems, true);
      if (track.kind !== "video") problems.add("Transitions are for clips on video tracks.");
      else if (kind && length !== undefined) {
        const room = transitionRoom(timeline, item.id);
        const max = room ? (needsPrevious(kind) ? room.previous : room.fade) : 0;
        if (!room) problems.add(`The clip is shorter than ${MIN_TRANSITION} ms, so it cannot have a transition.`);
        else if (!max) {
          problems.add(`A ${kind} comes from the clip that ends exactly where this one starts, and there is none at least ${MIN_TRANSITION} ms long. Use fade, or move a clip up against it first.`);
        } else transition = { kind, duration: length };
      }
    }
  }
  if (problems.any) return fail(problems.toString());

  const next = updateClip(timeline, item.id, {
    ...(volume !== undefined && { volume }),
    ...(fadeIn !== undefined && { fade_in: fadeIn }),
    ...(fadeOut !== undefined && { fade_out: fadeOut }),
    ...(transition !== undefined && { transition }),
  });
  if (next === timeline) return { content: "The clip already is like that.", isError: false };
  return { content: `Changed the clip ${item.id}: ${JSON.stringify(describeItem(findItem(next, item.id)!.item, null))}`, isError: false, timeline: next };
}

function moveTool(input: Input, env: VideoToolEnv): VideoToolResult {
  const timeline = env.timeline();
  const problems = new Problems();
  unknownKeys(input, ["id", "start_ms", "track_id"], problems);
  const found = itemId(input, timeline, problems);
  const start = time(input, "start_ms", problems, true);
  const to = found ? trackId(input, "track_id", timeline, problems, found.track.kind) : undefined;
  if (problems.any || !found || start === undefined) return fail(problems.toString());
  const target = to ?? found.track;
  if (target !== found.track && target.items.length >= MAX_ITEMS) return fail(`The track "${target.name}" is full.`);

  const next = moveItem(timeline, found.item.id, target.id, start - found.item.start);
  if (next === timeline) {
    if (target === found.track && start === found.item.start) return { content: "It already starts there.", isError: false };
    return fail(`There is no gap on the track "${target.name}" long enough for it.`);
  }
  const moved = findItem(next, found.item.id)!;
  const note = moved.item.start === start ? "" : ` That is the nearest place it fits; ${start} ms was taken.`;
  return {
    content: `Moved it to the track "${moved.track.name}", from ${moved.item.start} to ${moved.item.end} ms.${note}`,
    isError: false,
    timeline: next,
  };
}

async function trimTool(input: Input, env: VideoToolEnv): Promise<VideoToolResult> {
  const timeline = env.timeline();
  const problems = new Problems();
  unknownKeys(input, ["id", "start_ms", "end_ms"], problems);
  const found = itemId(input, timeline, problems);
  const start = time(input, "start_ms", problems);
  const end = time(input, "end_ms", problems);
  if (start === undefined && end === undefined) problems.add("Give start_ms, end_ms or both.");
  if (start !== undefined && end !== undefined && end - start < MIN_LENGTH) problems.add(`end_ms must be at least ${MIN_LENGTH} ms after start_ms.`);
  if (problems.any || !found) return fail(problems.toString());

  let length: number | null = null;
  if (found.item.type === "clip" && found.item.media !== "image") {
    const resourceId = found.item.resource_id;
    const files = await env.files();
    length = files?.find((f) => f.id === resourceId)?.duration_ms ?? null;
  }
  // The person may have edited while the files loaded.
  const base = env.timeline();
  const now = findItem(base, found.item.id);
  if (!now) return fail("The item was deleted meanwhile.");
  const id = now.item.id;
  // When the item grows to the right the end moves first, so the new start never meets the old end.
  let next = base;
  if (end !== undefined && end > now.item.end) next = trimItem(next, id, "end", end, length);
  if (start !== undefined) next = trimItem(next, id, "start", start, length);
  if (end !== undefined && end <= now.item.end) next = trimItem(next, id, "end", end, length);
  const item = findItem(next, id)!.item;
  const asked = (start === undefined || item.start === start) && (end === undefined || item.end === end);
  const where = `It now runs from ${item.start} to ${item.end} ms${item.type === "clip" && item.offset !== undefined ? `, from ${item.offset} ms into its file` : ""}.`;
  if (next === base) {
    return asked
      ? { content: "It already runs there.", isError: false }
      : fail(`It could not be trimmed there: a neighbour, its file or the minimum length is in the way. ${where}`);
  }
  return {
    content: asked ? `Trimmed. ${where}` : `Trimmed as far as it goes: a neighbour, its file or the minimum length is in the way. ${where}`,
    isError: false,
    timeline: next,
  };
}

function cutTool(input: Input, env: VideoToolEnv): VideoToolResult {
  const timeline = env.timeline();
  const problems = new Problems();
  unknownKeys(input, ["at_ms", "ids"], problems);
  const at = time(input, "at_ms", problems, true);
  const chosen = input.ids === undefined ? null : itemIds(input, timeline, problems);
  if (problems.any || at === undefined) return fail(problems.toString());
  const targets = chosen ?? timeline.tracks.flatMap((t) => t.items.filter((i) => i.start < at && at < i.end).map((i) => i.id));
  if (targets.length === 0) return fail(`Nothing is playing at ${at} ms.`);
  const result = cutItems(timeline, targets, at);
  if ("error" in result) {
    return fail(result.error.startsWith("Move the playhead") ? `${at} ms is not at least ${MIN_LENGTH} ms inside any of those items.` : `${result.error}.`);
  }
  // The first part of each cut keeps its id.
  const firsts = targets.filter((id) => findItem(timeline, id)!.item.end > at && findItem(result.timeline, id)!.item.end === at);
  return {
    content: `Cut at ${at} ms. The parts before it keep their ids (${firsts.join(", ")}); the parts after it are ${result.ids.join(", ")}.`,
    isError: false,
    timeline: result.timeline,
  };
}

function joinTool(input: Input, env: VideoToolEnv): VideoToolResult {
  const timeline = env.timeline();
  const problems = new Problems();
  const found = itemId(input, timeline, problems);
  if (problems.any || !found) return fail(problems.toString());
  const result = joinItems(timeline, found.item.id);
  if ("error" in result) return fail(`${result.error}.`);
  const item = findItem(result.timeline, result.id)!.item;
  return { content: `Joined into ${result.id}, from ${item.start} to ${item.end} ms.`, isError: false, timeline: result.timeline, selected: result.id };
}

function deleteTool(input: Input, env: VideoToolEnv): VideoToolResult {
  const timeline = env.timeline();
  const problems = new Problems();
  const chosen = itemIds(input, timeline, problems);
  if (problems.any) return fail(problems.toString());
  const selected = env.selected();
  return {
    content: `Deleted ${chosen.length} ${chosen.length === 1 ? "item" : "items"}.`,
    isError: false,
    timeline: removeItems(timeline, chosen),
    ...(selected && chosen.includes(selected) && { selected: null }),
  };
}

function addTrackTool(input: Input, env: VideoToolEnv): VideoToolResult {
  const problems = new Problems();
  const kind = oneOf(input, "kind", ["video", "audio", "text"] as const, problems, true);
  if (problems.any || !kind) return fail(problems.toString());
  const added = addTrack(env.timeline(), kind);
  if (!added) return fail(`A video has at most ${MAX_TRACKS} tracks. Delete one first.`);
  return { content: `Added the ${kind} track "${added.track.name}" with the id ${added.track.id}.`, isError: false, timeline: added.timeline };
}

function updateTrackTool(input: Input, env: VideoToolEnv): VideoToolResult {
  const timeline = env.timeline();
  const problems = new Problems();
  unknownKeys(input, ["id", "name", "muted", "hidden"], problems);
  const track = trackId(input, "id", timeline, problems);
  if (input.id === undefined) problems.add("id is required.");
  const name = text(input, "name", problems, MAX_TRACK_NAME);
  const muted = boolean(input, "muted", problems);
  const hidden = boolean(input, "hidden", problems);
  if (name === undefined && muted === undefined && hidden === undefined) problems.add("Give name, muted or hidden.");
  if (track && muted !== undefined && !canMute(track.kind)) problems.add("A text track has no sound to mute.");
  if (track && hidden !== undefined && !canHide(track.kind)) problems.add("An audio track has no picture to hide.");
  if (problems.any || !track) return fail(problems.toString());

  let next = timeline;
  if (name !== undefined) next = renameTrack(next, track.id, name) ?? next;
  if (muted !== undefined) next = setTrackFlag(next, track.id, "muted", muted);
  if (hidden !== undefined) next = setTrackFlag(next, track.id, "hidden", hidden);
  if (next === timeline) return { content: "The track already is like that.", isError: false };
  return { content: `Changed the track ${track.id}.`, isError: false, timeline: next };
}

function deleteTrackTool(input: Input, env: VideoToolEnv): VideoToolResult {
  const timeline = env.timeline();
  const problems = new Problems();
  if (input.id === undefined) problems.add("id is required.");
  const track = trackId(input, "id", timeline, problems);
  if (problems.any || !track) return fail(problems.toString());
  const selected = env.selected();
  const losesSelection = selected !== null && track.items.some((i) => i.id === selected);
  return {
    content: `Deleted the track "${track.name}" and the ${track.items.length} ${track.items.length === 1 ? "item" : "items"} on it.`,
    isError: false,
    timeline: removeTrack(timeline, track.id),
    ...(losesSelection && { selected: null }),
  };
}

function selectTool(input: Input, env: VideoToolEnv): VideoToolResult {
  if (input.id === null) return { content: "Cleared the selection.", isError: false, selected: null };
  const problems = new Problems();
  const found = itemId(input, env.timeline(), problems);
  if (problems.any || !found) return fail(problems.toString());
  return { content: `Selected ${found.item.id}.`, isError: false, selected: found.item.id };
}

function playheadTool(input: Input): VideoToolResult {
  const problems = new Problems();
  const at = time(input, "at_ms", problems, true);
  if (problems.any || at === undefined) return fail(problems.toString());
  return { content: `The playhead is at ${at} ms.`, isError: false, time: at };
}
