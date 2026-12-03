import Link from "next/link";

import { Wordmark } from "@/components/site/wordmark";
import { buttonVariants } from "@/components/ui/button";
import { Empty, EmptyContent, EmptyDescription, EmptyHeader, EmptyTitle } from "@/components/ui/empty";

/**
 * Shown for addresses that match no page. The proxy does not run for those, so
 * the header does not ask who is signed in; Home leads members to their brands.
 */
export default function NotFound() {
  return (
    <div className="flex flex-1 flex-col">
      <title>Page not found, rlx media</title>
      <header className="mx-auto flex h-16 w-full max-w-5xl items-center px-6">
        <Wordmark />
      </header>
      <main className="mx-auto w-full max-w-5xl flex-1 px-6 pt-8 pb-24">
        <Empty className="py-24">
          <EmptyHeader>
            <EmptyTitle>This page does not exist</EmptyTitle>
            <EmptyDescription>The link is wrong, or the page was moved or deleted</EmptyDescription>
          </EmptyHeader>
          <EmptyContent>
            <Link href="/" className={buttonVariants({ variant: "outline" })}>
              Home
            </Link>
          </EmptyContent>
        </Empty>
      </main>
    </div>
  );
}
