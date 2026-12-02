import { Suspense } from "react";
import Link from "next/link";

import { buttonVariants } from "@/components/ui/button";
import { Skeleton } from "@/components/ui/skeleton";
import { optionalAccount } from "@/lib/auth/session";
import { GALLERY_PATH } from "@/lib/gallery/templates";
import { cn } from "@/lib/utils";

import { AccountMenu } from "./account-menu";
import { Wordmark } from "./wordmark";

/** The link to the public gallery, in every page header. */
export function GalleryLink() {
  return (
    <Link href={GALLERY_PATH} className={buttonVariants({ variant: "ghost" })}>
      Gallery
    </Link>
  );
}

/** The header of pages that visitors and members both see. */
export function SiteHeader() {
  return (
    <header className="mx-auto flex h-16 w-full max-w-5xl items-center justify-between px-6">
      <Wordmark />
      <div className="flex items-center gap-2">
        <GalleryLink />
        <Suspense fallback={<Skeleton className="size-8 rounded-full" />}>
          <Account />
        </Suspense>
      </div>
    </header>
  );
}

async function Account() {
  const session = await optionalAccount();
  if (session) {
    const { account } = session;
    return <AccountMenu id={account.id} name={account.name} email={account.email} role={account.role} />;
  }
  return (
    <nav className="flex items-center gap-2">
      <Link href="/login" className={buttonVariants({ variant: "ghost" })}>
        Sign in
      </Link>
      <Link href="/register" className={cn(buttonVariants(), "hidden sm:inline-flex")}>
        Create account
      </Link>
    </nav>
  );
}
