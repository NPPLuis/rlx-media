import type { Metadata } from "next";
import Link from "next/link";

import { SearchIcon } from "@/components/icons";
import { SiteHeader, siteWidth } from "@/components/site/site-header";
import { buttonVariants } from "@/components/ui/button";
import { Empty, EmptyContent, EmptyDescription, EmptyHeader, EmptyMedia, EmptyTitle } from "@/components/ui/empty";
import { cn } from "@/lib/utils";

export const metadata: Metadata = { title: "Page not found, rlx media" };

export default function NotFound() {
  return (
    <div className="flex flex-1 flex-col">
      <SiteHeader />
      <main className={cn(siteWidth, "flex-1 pt-10 pb-24 sm:pt-14")}>
        <Empty className="py-24">
          <EmptyHeader>
            <EmptyMedia><SearchIcon /></EmptyMedia>
            <EmptyTitle level={1}>There is no page at this address</EmptyTitle>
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
