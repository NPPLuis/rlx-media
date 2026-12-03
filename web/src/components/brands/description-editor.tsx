"use client";

import { useEffect, useRef, useState, type CSSProperties } from "react";
import { BlockNoteSchema, defaultBlockSpecs, type PartialBlock } from "@blocknote/core";
import { SideMenuExtension } from "@blocknote/core/extensions";
import { useCreateBlockNote } from "@blocknote/react";
import { BlockNoteView } from "@blocknote/shadcn";
import "@blocknote/shadcn/style.css";

import { saveDescription } from "@/app/dashboard/brands/actions";

// Images, video, audio and file blocks would point at outside URLs. The
// brand's own files live under Files, so the description sticks to text.
const media = new Set(["audio", "video", "image", "file"]);
const textBlocks = Object.fromEntries(
  Object.entries(defaultBlockSpecs).filter(([type]) => !media.has(type)),
) as Omit<typeof defaultBlockSpecs, "audio" | "video" | "image" | "file">;
const schema = BlockNoteSchema.create({ blockSpecs: textBlocks });

type Status = "idle" | "saving" | "saved" | "failed";

const statusText: Record<Status, string> = {
  idle: "",
  saving: "Saving",
  saved: "Saved",
  failed: "Could not save. Your next change will try again",
};

/** A document-style editor for the brand description. Saves a second after the last change. */
export default function DescriptionEditor({
  brandId,
  initial,
  editable,
}: {
  brandId: string;
  initial: unknown[];
  editable: boolean;
}) {
  const editor = useCreateBlockNote({
    schema,
    initialContent: initial.length > 0 ? (initial as PartialBlock<typeof schema.blockSchema>[]) : undefined,
  });
  const [status, setStatus] = useState<Status>("idle");
  const timer = useRef<ReturnType<typeof setTimeout>>(undefined);
  const latest = useRef(0);

  useEffect(() => () => clearTimeout(timer.current), []);

  // BlockNote keeps the block as it was when its menu opened, so the check in
  // the Colors menu would stay on the old color until the menu is reopened.
  function refreshOpenMenu() {
    const menu = editor.getExtension(SideMenuExtension);
    if (!menu?.menuFrozen) return;
    menu.store.setState((state) => {
      const block = state && editor.getBlock(state.block.id);
      return block ? { ...state, block } : state;
    });
  }

  return (
    <div className="flex flex-col gap-2">
      <div className="-mx-6 lg:-mx-[54px]">
        <BlockNoteView
          editor={editor}
          editable={editable}
          theme="dark"
          // Sit on the page like the rest of the app: no panel behind the
          // text, and the app's own font and text color.
          style={
            {
              "--bn-colors-editor-background": "transparent",
              "--bn-colors-editor-text": "var(--foreground)",
              "--bn-font-family": "var(--font-sans)",
            } as CSSProperties
          }
          onChange={() => {
            if (!editable) return;
            refreshOpenMenu();
            clearTimeout(timer.current);
            setStatus("saving");
            timer.current = setTimeout(async () => {
              const run = ++latest.current;
              const { ok } = await saveDescription(brandId, editor.document);
              if (run === latest.current) setStatus(ok ? "saved" : "failed");
            }, 1000);
          }}
        />
      </div>
      {editable && (
        <p aria-live="polite" className="min-h-5 text-xs text-muted-foreground">
          {statusText[status]}
        </p>
      )}
    </div>
  );
}
