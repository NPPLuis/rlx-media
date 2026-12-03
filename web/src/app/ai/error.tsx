"use client";

import { Button } from "@/components/ui/button";
import { Empty, EmptyContent, EmptyDescription, EmptyHeader, EmptyTitle } from "@/components/ui/empty";

export default function DashboardError({ reset }: { error: Error; reset: () => void }) {
  return (
    <Empty>
      <EmptyHeader>
        <EmptyTitle>This page could not be loaded</EmptyTitle>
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
