// The text of a brand's description, which is stored as BlockNote blocks. No
// React imports, so `node --test` runs it.

type Inline = { type?: string; text?: string; content?: Inline[] };
type Block = { type?: string; content?: Inline[] | string };

const textOf = (content: Block["content"]): string =>
  Array.isArray(content) ? content.map((part) => part.text ?? textOf(part.content)).join("") : (content ?? "");

/** The first paragraph with something in it, or "" when nothing is written yet. */
export function firstParagraph(blocks: unknown[]): string {
  for (const block of blocks as Block[]) {
    const text = block?.type === "paragraph" ? textOf(block.content).trim() : "";
    if (text) return text;
  }
  return "";
}
