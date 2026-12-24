"use client";

import { PageError } from "@/components/shell/page-error";

/** For the pages that no layout of their own surrounds. */
export default function RootError(props: { error: unknown; retry: () => void }) {
  return (
    <main className="flex flex-1 flex-col">
      <PageError {...props} />
    </main>
  );
}
