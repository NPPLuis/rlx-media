import Link from "next/link";

import { buttonVariants } from "@/components/ui/button";
import { Empty, EmptyContent, EmptyDescription, EmptyHeader, EmptyTitle } from "@/components/ui/empty";

export default function LoyaltyNotFound() {
  return (
    <Empty className="min-h-dvh">
      <EmptyHeader>
        <EmptyTitle>This loyalty card is not available</EmptyTitle>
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
