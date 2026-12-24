import { Suspense, type ReactNode } from "react";
import Link from "next/link";

import { buttonVariants } from "@/components/ui/button";
import { Skeleton } from "@/components/ui/skeleton";
import { optionalAccount } from "@/lib/auth/session";
import { GALLERY_PATH } from "@/lib/gallery/templates";
import { cn } from "@/lib/utils";

import { AccountMenu } from "./account-menu";
import { Wordmark } from "./wordmark";

/** The width of public pages and the room at their sides. */
export const siteWidth = "mx-auto w-full max-w-300 px-5 sm:px-8";

const link = buttonVariants({ variant: "ghost" });

/** The bar of public pages. What is at its end depends on who looks. */
export function SiteBar({ children }: { children?: ReactNode }) {
  return (
    <header className="bar sticky top-0 z-30">
      <div className={cn(siteWidth, "flex h-14 items-center justify-between")}>
        <Wordmark />
        <div className="flex items-center gap-1">{children}</div>
      </div>
    </header>
  );
}

function GalleryLink() {
  return (
    <Link href={GALLERY_PATH} className={link}>
      Gallery
    </Link>
  );
}

/**
 * What a visitor finds at the end of the bar. The landing page has its own
 * button to create an account, so its bar leaves that one out.
 */
export function VisitorLinks({ createAccount = true }: { createAccount?: boolean }) {
  return (
    // Where "Sign in" is last, the room around the word reaches past the edge, so the word itself lines up with the page.
    <nav aria-label="Main" className={cn("flex items-center gap-1", createAccount ? "max-sm:-mr-4" : "-mr-4")}>
      <GalleryLink />
      <Link href="/login" className={link}>
        Sign in
      </Link>
      {createAccount && (
        <Link href="/register" className={cn(buttonVariants(), "ml-2 hidden sm:inline-flex")}>
          Create account
        </Link>
      )}
    </nav>
  );
}

/** The bar of pages that visitors and members both see. */
export function SiteHeader() {
  return (
    <SiteBar>
      <Suspense fallback={<Skeleton aria-hidden="true" className="h-8 w-40" />}>
        <Links />
      </Suspense>
    </SiteBar>
  );
}

async function Links() {
  const session = await optionalAccount();
  if (!session) return <VisitorLinks />;
  const { account } = session;
  return (
    <>
      <nav aria-label="Main" className="flex items-center gap-1 pr-2">
        <Link href="/dashboard" className={link}>
          Brands
        </Link>
        <GalleryLink />
      </nav>
      <AccountMenu id={account.id} name={account.name} email={account.email} role={account.role} />
    </>
  );
}
