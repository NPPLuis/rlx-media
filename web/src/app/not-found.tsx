import type { Metadata } from "next";
import Link from "next/link";

import { SiteHeader } from "@/components/site/site-header";
import { buttonVariants } from "@/components/ui/button";
import { Empty, EmptyContent, EmptyDescription, EmptyHeader, EmptyTitle } from "@/components/ui/empty";

export const metadata: Metadata = { title: "Page not found, rlx media" };

export default function NotFound() {
  return (
    <div className="flex flex-1 flex-col">
      <SiteHeader />
      <main className="mx-auto w-full max-w-5xl flex-1 px-6 pt-8 pb-24">
        <Empty className="py-24">
          <EmptyHeader>
            <EmptyTitle>There is no page at this address</EmptyTitle>
            <EmptyDescription>The link is wrong, or the page was moved</EmptyDescription>
          </EmptyHeader>
          <EmptyContent>
            <Link href="/" className={buttonVariants({ variant: "outline" })}>
              Go to the home page
            </Link>
          </EmptyContent>
        </Empty>
      </main>
    </div>
  );
}
