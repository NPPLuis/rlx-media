"use client";

import dynamic from "next/dynamic";

import { Skeleton } from "@/components/ui/skeleton";

// The editor needs the browser, so it is loaded only on the client.
const DescriptionEditor = dynamic(() => import("./description-editor"), {
  ssr: false,
  loading: () => (
    <div aria-hidden="true" className="flex flex-col gap-3">
      <Skeleton className="mb-1 h-6 w-48 rounded-sm" />
      <Skeleton className="h-4 w-full rounded-sm" />
      <Skeleton className="h-4 w-11/12 rounded-sm" />
      <Skeleton className="h-4 w-2/3 rounded-sm" />
    </div>
  ),
});

export function Description(props: { brandId: string; initial: unknown[]; editable: boolean }) {
  return <DescriptionEditor {...props} />;
}
