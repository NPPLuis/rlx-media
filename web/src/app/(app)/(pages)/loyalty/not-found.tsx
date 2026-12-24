import Link from "next/link";

import { StampIcon } from "@/components/icons";
import { buttonVariants } from "@/components/ui/button";
import { Empty, EmptyContent, EmptyDescription, EmptyHeader, EmptyMedia, EmptyTitle } from "@/components/ui/empty";

export default function LoyaltyNotFound() {
  return (
    <Empty className="py-24">
      <EmptyHeader>
        <EmptyMedia><StampIcon /></EmptyMedia>
        <EmptyTitle level={1}>This loyalty card is not available</EmptyTitle>
        <EmptyDescription>Its brand was deleted, or you are not one of the people who work on it</EmptyDescription>
      </EmptyHeader>
      <EmptyContent>
        <Link href="/dashboard" className={buttonVariants({ variant: "outline" })}>
          All brands
        </Link>
      </EmptyContent>
    </Empty>
  );
}
