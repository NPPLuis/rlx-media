"use client";

import { useCallback, useEffect, useRef, useState, type CSSProperties } from "react";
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

/** A document-style editor for the brand description. Saves a second after the last change, or when the member leaves. */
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
    domAttributes: { editor: { "aria-label": "Description" } },
    initialContent: initial.length > 0 ? (initial as PartialBlock<typeof schema.blockSchema>[]) : undefined,
  });
  const [status, setStatus] = useState<Status>("idle");
  const timer = useRef<ReturnType<typeof setTimeout>>(undefined);
  const latest = useRef(0);
  // The newest document that is not on its way to the server yet.
  const unsaved = useRef<unknown[]>(undefined);

  const save = useCallback(async () => {
    clearTimeout(timer.current);
    const blocks = unsaved.current;
    if (!blocks) return;
    unsaved.current = undefined;
    const run = ++latest.current;
    const ok = await saveDescription(brandId, blocks).then(
      (result) => result.ok,
      () => false,
    );
    // A newer change or save decides what happens next.
    if (run !== latest.current || unsaved.current) return;
    if (!ok) unsaved.current = blocks;
    setStatus(ok ? "saved" : "failed");
  }, [brandId]);

  // Going to another page must not drop what was typed in the last second.
  useEffect(() => () => void save(), [save]);

  // Closing or reloading the tab would cut the save off, so ask first.
  useEffect(() => {
    if (status !== "saving" && status !== "failed") return;
    const onBeforeUnload = (event: BeforeUnloadEvent) => event.preventDefault();
    window.addEventListener("beforeunload", onBeforeUnload);
    return () => window.removeEventListener("beforeunload", onBeforeUnload);
  }, [status]);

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
    <div>
      {editable && (
        // Stays in sight at the edge of a long text.
        <p aria-live="polite" className="pointer-events-none sticky top-16 z-10 -mb-5 h-5 text-right text-xs text-muted-foreground lg:top-5">
          <span className="bg-background empty:hidden">{statusText[status]}</span>
        </p>
      )}
      {/* The editor keeps room at its sides for the handles that follow a mouse. The text itself starts under the title. */}
      <div className="pointer-fine:max-lg:-mx-5 pointer-fine:lg:-mx-[54px] pointer-coarse:[&_.bn-editor]:px-0!">
        <BlockNoteView
          editor={editor}
          editable={editable}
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
            unsaved.current = editor.document;
            setStatus("saving");
            clearTimeout(timer.current);
            timer.current = setTimeout(() => void save(), 1000);
          }}
        />
      </div>
    </div>
  );
}
