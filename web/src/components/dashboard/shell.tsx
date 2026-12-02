import { Suspense, type ReactNode } from "react";

import { AccountMenu } from "@/components/site/account-menu";
import { GalleryLink } from "@/components/site/site-header";
import { Wordmark } from "@/components/site/wordmark";
import { Skeleton } from "@/components/ui/skeleton";
import { requireAccount } from "@/lib/auth/session";

export function Shell({ children }: { children: ReactNode }) {
  return (
    <div className="flex flex-1 flex-col">
      <header className="mx-auto flex h-16 w-full max-w-5xl items-center justify-between px-6">
        <Wordmark href="/dashboard" />
        <div className="flex items-center gap-2">
          <GalleryLink />
          <Suspense fallback={<Skeleton className="size-8 rounded-full" />}>
            <Account />
          </Suspense>
        </div>
      </header>
      <main className="mx-auto w-full max-w-5xl flex-1 px-6 pt-8 pb-24">{children}</main>
    </div>
  );
}

async function Account() {
  const { account } = await requireAccount();
  return <AccountMenu id={account.id} name={account.name} email={account.email} role={account.role} />;
}
