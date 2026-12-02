import { Suspense } from "react";
import Link from "next/link";

import { buttonVariants } from "@/components/ui/button";
import { Skeleton } from "@/components/ui/skeleton";
import { optionalAccount } from "@/lib/auth/session";

import { AccountMenu } from "./account-menu";
import { Wordmark } from "./wordmark";

/** The header of pages that visitors and members both see. */
export function SiteHeader() {
  return (
    <header className="mx-auto flex h-16 w-full max-w-5xl items-center justify-between px-6">
      <Wordmark />
      <Suspense fallback={<Skeleton className="size-8 rounded-full" />}>
        <Account />
      </Suspense>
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
      <Link href="/register" className={buttonVariants()}>
        Create account
      </Link>
    </nav>
  );
}
