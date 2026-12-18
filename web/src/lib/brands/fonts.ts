// Brand fonts: files from the brand's library, grouped into families by name.
// Shared by the brand pages and the editors, and free of framework imports so
// the unit tests run under node.

/** One file of a brand font, as the brands service returns it. */
export type BrandFont = {
  name: string;
  /** 100 to 900, or 0 for a variable font that covers every weight. */
  weight: number;
  resource_id: string;
  file_name: string;
  content_type: string;
};

/** What a brand font is saved as. */
export type FontEntry = Pick<BrandFont, "name" | "weight" | "resource_id">;

export const MAX_FONTS = 24;
export const MAX_FONT_NAME = 60;
export const FONT_TYPES = ["font/ttf", "font/otf", "font/woff", "font/woff2"];
export const FONT_EXTENSIONS = [".ttf", ".otf", ".woff", ".woff2"];

export const fontWeights: { value: number; label: string }[] = [
  { value: 0, label: "Variable, every weight" },
  { value: 100, label: "Thin, 100" },
  { value: 200, label: "Extra light, 200" },
  { value: 300, label: "Light, 300" },
  { value: 400, label: "Regular, 400" },
  { value: 500, label: "Medium, 500" },
  { value: 600, label: "Semibold, 600" },
  { value: 700, label: "Bold, 700" },
  { value: 800, label: "Extra bold, 800" },
  { value: 900, label: "Black, 900" },
];

const WEIGHT_VALUES = new Set(fontWeights.map((w) => w.value));

// Longest first, so "semibold" is not read as "bold".
const weightWords: [string, number][] = [
  ["variablefont", 0],
  ["variable", 0],
  ["extralight", 200],
  ["ultralight", 200],
  ["extrabold", 800],
  ["ultrabold", 800],
  ["semibold", 600],
  ["demibold", 600],
  ["hairline", 100],
  ["regular", 400],
  ["medium", 500],
  ["normal", 400],
  ["black", 900],
  ["heavy", 900],
  ["light", 300],
  ["thin", 100],
  ["book", 400],
  ["bold", 700],
  ["vf", 0],
];

/** The family name and weight a font file's name suggests, such as "PlayfairDisplay-SemiBold.ttf". */
export function guessFont(fileName: string): { name: string; weight: number } {
  const base = fileName.replace(/\.[^.]+$/, "");
  // Words split at separators and at lowercase-to-uppercase steps.
  const words = base
    .replace(/([a-z0-9])([A-Z])/g, "$1 $2")
    .split(/[\s_\-.]+/)
    .filter(Boolean);
  let weight: number | null = null;
  const nameWords: string[] = [];
  let i = 0;
  while (i < words.length) {
    // Two words may make one weight, as in "Semi Bold" or "Variable Font".
    const two = (words[i] + (words[i + 1] ?? "")).toLowerCase();
    const one = words[i].toLowerCase();
    const pair = weightWords.find(([w]) => w === two && words[i + 1] !== undefined);
    const single = weightWords.find(([w]) => w === one);
    if (pair && nameWords.length > 0) {
      weight ??= pair[1];
      i += 2;
    } else if (single && nameWords.length > 0) {
      weight ??= single[1];
      i += 1;
    } else if (weight === null && !/^(wght|ital|opsz|wdth|italic|\d+)$/i.test(one)) {
      nameWords.push(words[i]);
      i += 1;
    } else {
      i += 1;
    }
  }
  const name = (nameWords.join(" ") || base).slice(0, MAX_FONT_NAME).trim();
  return { name: name || "Font", weight: weight ?? 400 };
}

/** The key a family is known by: its name, trimmed and in lowercase. */
export const familyKey = (name: string) => name.trim().toLowerCase();

/** The fonts grouped by family, in the order the families first appear. */
export function fontFamilies<T extends Pick<BrandFont, "name" | "weight">>(fonts: T[]): { name: string; faces: T[] }[] {
  const families = new Map<string, { name: string; faces: T[] }>();
  for (const font of fonts) {
    const key = familyKey(font.name);
    const family = families.get(key) ?? { name: font.name.trim(), faces: [] };
    family.faces.push(font);
    families.set(key, family);
  }
  for (const family of families.values()) family.faces.sort((a, b) => a.weight - b.weight);
  return [...families.values()];
}

/**
 * The CSS family name a brand family is registered under. It is made from the
 * name's code points, so any name is safe inside a CSS string.
 */
export function fontKey(name: string) {
  return "rlxf-" + [...familyKey(name)].map((c) => c.codePointAt(0)!.toString(16)).join("-");
}

/** The CSS font-weight descriptor of a font file. */
export const weightDescriptor = (weight: number) => (weight === 0 ? "1 1000" : String(weight));

/** The CSS format() name of a font file. */
export function fontFormat(contentType: string) {
  switch (contentType) {
    case "font/woff2":
      return "woff2";
    case "font/woff":
      return "woff";
    case "font/otf":
      return "opentype";
    default:
      return "truetype";
  }
}

/** Whether a picked file looks like a font, by its type or extension. */
export function isFontFile(file: { name: string; type: string }) {
  if (FONT_TYPES.includes(file.type)) return true;
  const name = file.name.toLowerCase();
  return FONT_EXTENSIONS.some((ext) => name.endsWith(ext));
}

/**
 * The problems of a list of fonts, by row, under the service's rules: a name,
 * a known weight, each file once, each weight once per family, and a variable
 * font alone in its family.
 */
export function checkFonts(fonts: FontEntry[]): Record<number, string> {
  const problems: Record<number, string> = {};
  const families = new Map<string, { weights: Set<number>; variable: boolean }>();
  const files = new Set<string>();
  fonts.forEach((font, i) => {
    const name = font.name.trim();
    const key = familyKey(name);
    const family = families.get(key) ?? { weights: new Set<number>(), variable: false };
    if (!name) problems[i] = "Give the font a name";
    else if ([...name].length > MAX_FONT_NAME) problems[i] = `Names are at most ${MAX_FONT_NAME} characters`;
    else if (!WEIGHT_VALUES.has(font.weight)) problems[i] = "Choose a weight";
    else if (files.has(font.resource_id)) problems[i] = "This file is already in the list";
    else if (family.variable || (font.weight === 0 && family.weights.size > 0)) {
      problems[i] = "A variable font is the only file of its family";
    } else if (family.weights.has(font.weight)) problems[i] = "Another file of this font has this weight";
    files.add(font.resource_id);
    family.weights.add(font.weight);
    if (font.weight === 0) family.variable = true;
    families.set(key, family);
  });
  return problems;
}
