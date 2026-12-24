"use client";

import { TriangleAlertIcon } from "@/components/icons";
import { Button } from "@/components/ui/button";
import { Empty, EmptyContent, EmptyDescription, EmptyHeader, EmptyMedia, EmptyTitle } from "@/components/ui/empty";

/** What a page shows when its data could not be read. */
export function PageError({ reset }: { error: Error; reset: () => void }) {
  return (
    <Empty className="py-24">
      <EmptyHeader>
        <EmptyMedia><TriangleAlertIcon /></EmptyMedia>
        <EmptyTitle level={1}>This page could not be loaded</EmptyTitle>
        <EmptyDescription>We could not reach the server. Check your connection, then try again</EmptyDescription>
      </EmptyHeader>
      <EmptyContent>
        <Button variant="outline" onClick={reset}>
          Try again
        </Button>
      </EmptyContent>
    </Empty>
  );
}
