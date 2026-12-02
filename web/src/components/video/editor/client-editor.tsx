"use client";

import dynamic from "next/dynamic";

// The editor plays media and listens to the keyboard, so it renders in the
// browser only; the server sends the frame around it.
export const ClientVideoEditor = dynamic(() => import("./editor").then((m) => m.VideoEditor), {
  ssr: false,
  loading: () => <EditorPlaceholder />,
});

export function EditorPlaceholder() {
  return (
    <div className="flex h-dvh flex-col" aria-hidden="true">
      <div className="h-12 border-b" />
      <div className="flex flex-1 bg-muted/30" />
      <div className="h-48 border-t" />
    </div>
  );
}
