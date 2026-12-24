import Link from "next/link";

import { BrandsIcon } from "@/components/icons";
import { buttonVariants } from "@/components/ui/button";
import { Empty, EmptyContent, EmptyDescription, EmptyHeader, EmptyMedia, EmptyTitle } from "@/components/ui/empty";

export default function GenerateNotFound() {
  return (
    <Empty className="py-24">
      <EmptyHeader>
        <EmptyMedia><BrandsIcon /></EmptyMedia>
        <EmptyTitle level={1}>This brand is not available</EmptyTitle>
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
