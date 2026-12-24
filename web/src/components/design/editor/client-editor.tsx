"use client";

import dynamic from "next/dynamic";

import { EditorPlaceholder } from "@/components/editor/editor-placeholder";

// The editor measures text and listens to the keyboard, so it renders in the
// browser only; the server sends the frame around it.
export const ClientEditor = dynamic(() => import("./editor").then((m) => m.DesignEditor), {
  ssr: false,
  loading: () => <EditorPlaceholder />,
});
