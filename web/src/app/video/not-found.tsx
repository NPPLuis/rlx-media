import Link from "next/link";

import { FilmIcon } from "@/components/icons";
import { buttonVariants } from "@/components/ui/button";
import { Empty, EmptyContent, EmptyDescription, EmptyHeader, EmptyMedia, EmptyTitle } from "@/components/ui/empty";

export default function VideoNotFound() {
  return (
    <Empty className="py-24">
      <EmptyHeader>
        <EmptyMedia><FilmIcon /></EmptyMedia>
        <EmptyTitle level={1}>This video is not available</EmptyTitle>
        <EmptyDescription>It was deleted, or you are not one of the people who work on its brand</EmptyDescription>
      </EmptyHeader>
      <EmptyContent>
        <Link href="/dashboard" className={buttonVariants({ variant: "outline" })}>
          All brands
        </Link>
      </EmptyContent>
    </Empty>
  );
}
