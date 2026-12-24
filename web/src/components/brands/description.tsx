"use client";

import dynamic from "next/dynamic";

import { TextPlaceholder } from "@/components/shell/placeholders";

// The editor needs the browser, so it is loaded only on the client.
const DescriptionEditor = dynamic(() => import("./description-editor"), { ssr: false, loading: () => <TextPlaceholder /> });

export function Description(props: { brandId: string; initial: unknown[]; editable: boolean }) {
  return <DescriptionEditor {...props} />;
}
