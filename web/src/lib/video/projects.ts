// Project settings the video app offers and checks before the service does.

export type VideoFormat = { id: string; name: string; width: number; height: number };

export const videoFormats: VideoFormat[] = [
  { id: "vertical", name: "Reel or story", width: 1080, height: 1920 },
  { id: "square", name: "Square post", width: 1080, height: 1080 },
  { id: "portrait", name: "Portrait post", width: 1080, height: 1350 },
  { id: "hd", name: "Full HD", width: 1920, height: 1080 },
  { id: "720p", name: "HD", width: 1280, height: 720 },
];

export const frameRates = [24, 25, 30, 50, 60] as const;
export const MIN_SIDE = 16;
export const MAX_SIDE = 4096;

export type ProjectInput = { name: string; width: string; height: string; fps: string };
export type ProjectValues = { name: string; width: number; height: number; fps: number };

function side(value: string) {
  const n = Number(value.trim());
  return Number.isInteger(n) && n >= MIN_SIDE && n <= MAX_SIDE && n % 2 === 0 ? n : null;
}

export type FrameInput = Omit<ProjectInput, "name">;
export type Frame = Omit<ProjectValues, "name">;

/** The frame size and rate, by the video service's rules: even sides from 16 to 4096, a known frame rate. */
export function checkFrame(input: FrameInput): { values: Frame } | { fields: Record<string, string> } {
  const width = side(input.width);
  const height = side(input.height);
  const fps = Number(input.fps);
  const fields: Record<string, string> = {};
  const sideRule = `an even whole number from ${MIN_SIDE} to ${MAX_SIDE}`;
  if (width === null) fields.width = `Width must be ${sideRule}`;
  if (height === null) fields.height = `Height must be ${sideRule}`;
  if (!(frameRates as readonly number[]).includes(fps)) fields.fps = "Choose a frame rate";
  if (width === null || height === null || Object.keys(fields).length > 0) return { fields };
  return { values: { width, height, fps } };
}

/** The same rules as the video service: a name, and a frame `checkFrame` accepts. */
export function checkProject(input: ProjectInput): { values: ProjectValues } | { fields: Record<string, string> } {
  const name = input.name.trim();
  const fields: Record<string, string> = {};
  if (!name) fields.name = "Enter a name";
  else if (name.length > 100) fields.name = "Name must be at most 100 characters";
  const frame = checkFrame(input);
  if ("fields" in frame) Object.assign(fields, frame.fields);
  if ("fields" in frame || Object.keys(fields).length > 0) return { fields };
  return { values: { name, ...frame.values } };
}

/** The ID of the format with this size, or "custom". */
export function formatFor(width: number, height: number): string {
  return videoFormats.find((f) => f.width === width && f.height === height)?.id ?? "custom";
}
