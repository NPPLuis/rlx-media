import Link from "next/link";

import { buttonVariants } from "@/components/ui/button";
import { Empty, EmptyContent, EmptyDescription, EmptyHeader, EmptyTitle } from "@/components/ui/empty";
import { GALLERY_PATH } from "@/lib/gallery/templates";

export default function TemplateNotFound() {
  return (
    <Empty className="py-24">
      <EmptyHeader>
        <EmptyTitle>This template is not in the gallery</EmptyTitle>
        <EmptyDescription>The link is wrong, or the template was taken down</EmptyDescription>
      </EmptyHeader>
      <EmptyContent>
        <Link href={GALLERY_PATH} className={buttonVariants({ variant: "outline" })}>
          Back to the gallery
        </Link>
      </EmptyContent>
    </Empty>
  );
}
