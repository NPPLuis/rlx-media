// QR codes as SVG paths. No React or DOM imports, so `node --test` runs it.

import qrcode from "qrcode-generator";

/** The empty border a QR code needs around it, in squares. */
const BORDER = 4;

/**
 * A QR code of a text: the side of its square in units, the empty border
 * included, and the path of its dark parts. It can still be read with a sixth
 * of it dirty or covered.
 */
export function qrPath(text: string): { side: number; path: string } {
  // Type 0 picks the smallest code that holds the text.
  const code = qrcode(0, "M");
  code.addData(text);
  code.make();
  const count = code.getModuleCount();
  let path = "";
  for (let row = 0; row < count; row++) {
    for (let column = 0; column < count; column++) {
      if (!code.isDark(row, column)) continue;
      // Dark squares next to each other are one shape, so no seams show between them.
      let end = column;
      while (end < count && code.isDark(row, end)) end++;
      path += `M${column + BORDER} ${row + BORDER}h${end - column}v1h${column - end}z`;
      column = end;
    }
  }
  return { side: count + 2 * BORDER, path };
}
