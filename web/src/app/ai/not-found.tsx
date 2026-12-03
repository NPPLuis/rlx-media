import Link from "next/link";

import { buttonVariants } from "@/components/ui/button";
import { Empty, EmptyContent, EmptyDescription, EmptyHeader, EmptyTitle } from "@/components/ui/empty";

export default function GenerateNotFound() {
  return (
    <Empty className="min-h-dvh">
      <EmptyHeader>
        <EmptyTitle>This brand is not available</EmptyTitle>
        <EmptyDescription>It was deleted, or you are not one of the people who work on it</EmptyDescription>
      </EmptyHeader>
      <EmptyContent>
        <Link href="/dashboard" className={buttonVariants({ variant: "outline" })}>
          All brands
        </Link>
      </EmptyContent>
    </Empty>
  );
}
