"use client";

import dynamic from "next/dynamic";

import { Skeleton } from "@/components/ui/skeleton";

// The editor needs the browser, so it is loaded only on the client.
const DescriptionEditor = dynamic(() => import("./description-editor"), {
  ssr: false,
  loading: () => <Skeleton className="h-32 w-full" />,
});

export function Description(props: { brandId: string; initial: unknown[]; editable: boolean }) {
  return <DescriptionEditor {...props} />;
}
