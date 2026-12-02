// Artboard formats the design app offers, in pixels.

export type Format = { id: string; name: string; width: number; height: number };

export const formats: Format[] = [
  { id: "square", name: "Square post", width: 1080, height: 1080 },
  { id: "portrait", name: "Portrait post", width: 1080, height: 1350 },
  { id: "story", name: "Story", width: 1080, height: 1920 },
  { id: "landscape", name: "Wide video", width: 1920, height: 1080 },
  { id: "presentation", name: "Presentation", width: 1920, height: 1080 },
  { id: "a4", name: "A4 at 300 dpi", width: 2480, height: 3508 },
];

/** Zoom levels the plus and minus controls step through. */
export const zoomSteps = [0.05, 0.1, 0.25, 0.33, 0.5, 0.67, 0.75, 1, 1.5, 2, 3, 4];
