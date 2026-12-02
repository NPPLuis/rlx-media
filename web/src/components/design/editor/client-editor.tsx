"use client";

import dynamic from "next/dynamic";

// The editor measures text and listens to the keyboard, so it renders in the
// browser only; the server sends the frame around it.
export const ClientEditor = dynamic(() => import("./editor").then((m) => m.DesignEditor), {
  ssr: false,
  loading: () => (
    <div className="flex h-dvh flex-col" aria-hidden="true">
      <div className="h-12 border-b" />
      <div className="flex flex-1 bg-muted/30" />
    </div>
  ),
});
