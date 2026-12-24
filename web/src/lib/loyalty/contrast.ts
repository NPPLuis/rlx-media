// Whether a loyalty card's colors can be told apart, and the nearest color that
// can when one cannot. It only advises: the choice stays the brand's. No React
// or DOM imports, so `node --test` runs it. Colors are #rrggbb.

/** The least contrast of text on the card's color, from WCAG. */
export const TEXT_CONTRAST = 4.5;
/** The least contrast of stamps on the band, from WCAG's rule for graphics. */
export const STAMP_CONTRAST = 3;

/** The part of a picture that may be too close to a color, so a few bright or dark spots do not fail it. */
const SPOTS = 0.1;

export type ContrastCheck = {
  /** The contrast, as "ratio to 1". Rounded down, so one just short of the minimum does not read as enough. */
  ratio: number;
  enough: boolean;
  /** When it is not enough, the nearest darker or lighter shade that is, or null if there is none. */
  suggestion: string | null;
};

/**
 * Checks a color against what it is drawn on: one color, or the colors of a
 * picture (see `pixelColors`), of which it has to stand out from nine tenths.
 */
export function checkContrast(color: string, on: string | string[], least: number): ContrastCheck {
  const surface = [on].flat().map(luminance);
  const spots = Math.floor(surface.length * SPOTS);
  const own = luminance(color);
  const ratio = surface.map((s) => contrast(own, s)).sort((a, b) => a - b)[spots];
  if (ratio >= least) return { ratio: roundDown(ratio), enough: true, suggestion: null };

  const enough = (shade: string) => {
    const l = luminance(shade);
    return surface.filter((s) => contrast(l, s) < least).length <= spots;
  };
  return { ratio: roundDown(ratio), enough: false, suggestion: nearestShade(color, enough) };
}

/** The colors of an image's pixels, from a canvas's `getImageData`. The image must have no see-through parts. */
export function pixelColors(data: Uint8ClampedArray): string[] {
  const colors: string[] = [];
  for (let i = 0; i < data.length; i += 4) colors.push(toHex([data[i], data[i + 1], data[i + 2]]));
  return colors;
}

/**
 * Mixes the color with black and with white, a little more each time, until it
 * passes, and returns the mix that moved less. Between them the two cover every
 * lightness, so when both fail no color passes.
 */
function nearestShade(color: string, passes: (shade: string) => boolean): string | null {
  const from = channels(color);
  let nearest: { shade: string; moved: number } | null = null;
  for (const end of [0, 255]) {
    for (let step = 1; step <= 255; step++) {
      const mix = from.map((c) => Math.round(c + ((end - c) * step) / 255));
      const shade = toHex(mix);
      if (!passes(shade)) continue;
      const moved = Math.hypot(...mix.map((c, i) => c - from[i]));
      if (!nearest || moved < nearest.moved) nearest = { shade, moved };
      break;
    }
  }
  return nearest?.shade ?? null;
}

const channels = (hex: string) => [1, 3, 5].map((i) => Number.parseInt(hex.slice(i, i + 2), 16));
const toHex = (rgb: number[]) => `#${rgb.map((c) => c.toString(16).padStart(2, "0")).join("")}`;
const roundDown = (ratio: number) => Math.floor(ratio * 10) / 10;

/** The WCAG contrast ratio of two luminances. */
const contrast = (a: number, b: number) => (Math.max(a, b) + 0.05) / (Math.min(a, b) + 0.05);

/** The WCAG relative luminance of a color, 0 to 1. */
function luminance(hex: string) {
  const [r, g, b] = channels(hex).map((c) => {
    const s = c / 255;
    return s <= 0.04045 ? s / 12.92 : ((s + 0.055) / 1.055) ** 2.4;
  });
  return 0.2126 * r + 0.7152 * g + 0.0722 * b;
}
