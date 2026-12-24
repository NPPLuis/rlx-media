import Link from "next/link";

import { UserIcon } from "@/components/icons";
import { buttonVariants } from "@/components/ui/button";
import { Empty, EmptyContent, EmptyDescription, EmptyHeader, EmptyMedia, EmptyTitle } from "@/components/ui/empty";

export default function ProfileNotFound() {
  return (
    <Empty className="py-24">
      <EmptyHeader>
        <EmptyMedia><UserIcon /></EmptyMedia>
        <EmptyTitle level={1}>This profile does not exist</EmptyTitle>
        <EmptyDescription>The link is wrong, or the account was deleted</EmptyDescription>
      </EmptyHeader>
      <EmptyContent>
        <Link href="/" className={buttonVariants({ variant: "outline" })}>
          Home
        </Link>
      </EmptyContent>
    </Empty>
  );
}
