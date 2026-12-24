"use client";

import dynamic from "next/dynamic";

import { EditorPlaceholder } from "@/components/editor/editor-placeholder";

// The editor plays media and listens to the keyboard, so it renders in the
// browser only; the server sends the frame around it.
export const ClientVideoEditor = dynamic(() => import("./editor").then((m) => m.VideoEditor), {
  ssr: false,
  loading: () => <EditorPlaceholder timeline />,
});
