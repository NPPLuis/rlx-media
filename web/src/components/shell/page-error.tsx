"use client";

import Link from "next/link";

import { TriangleAlertIcon } from "@/components/icons";
import { Button, buttonVariants } from "@/components/ui/button";
import { Empty, EmptyContent, EmptyDescription, EmptyHeader, EmptyMedia, EmptyTitle } from "@/components/ui/empty";

type PageErrorProps = { error: unknown; retry: () => void };

/** What a page shows when its data could not be read. */
export function PageError({ retry, leave = false }: PageErrorProps & { leave?: boolean }) {
  return (
    <Empty className="py-24">
      <EmptyHeader>
        <EmptyMedia>
          <TriangleAlertIcon />
        </EmptyMedia>
        <EmptyTitle level={1}>This page could not be loaded</EmptyTitle>
        <EmptyDescription>We could not reach the server. Check your connection, then try again</EmptyDescription>
      </EmptyHeader>
      <EmptyContent className="flex-row justify-center">
        <Button variant="outline" onClick={retry}>
          Try again
        </Button>
        {leave && (
          <Link href="/dashboard" className={buttonVariants({ variant: "ghost" })}>
            All brands
          </Link>
        )}
      </EmptyContent>
    </Empty>
  );
}

/** The same for an editor, which fills the window: there is no navigation around it to leave by. */
export function EditorError(props: PageErrorProps) {
  return (
    <main className="flex flex-1 flex-col">
      <PageError {...props} leave />
    </main>
  );
}
