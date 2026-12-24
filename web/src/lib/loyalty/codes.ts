// The codes of loyalty cards. No React or DOM imports, so `node --test` runs it.

/** No 0 or O and no 1 or I, so a code is easy to read out and to type. The service makes codes of the same letters. */
const LETTERS = /^[A-HJ-NP-Z2-9]{8}$/;
/** What the QR code of a card starts with, to tell it from any other. */
const PREFIX = "RLX:";

/** The code a person typed, with or without spaces and dashes, or null when it is not one. */
export function typedCode(text: string): string | null {
  const code = text.toUpperCase().replace(/[\s-]/g, "");
  return LETTERS.test(code) ? code : null;
}

/** The code in a scanned QR code, or null when that is not of a loyalty card. */
export function scannedCode(text: string): string | null {
  const scanned = text.trim();
  return scanned.startsWith(PREFIX) && LETTERS.test(scanned.slice(PREFIX.length)) ? scanned.slice(PREFIX.length) : null;
}

/** What the QR code of a card holds. */
export const codeToScan = (code: string) => PREFIX + code;

/** The code as people read it, in two halves. */
export const writtenCode = (code: string) => `${code.slice(0, 4)} ${code.slice(4)}`;
