import { Suspense, cache, type ReactNode } from "react";

import { Skeleton } from "@/components/ui/skeleton";
import { requireAccount } from "@/lib/auth/session";
import { brandsRequest, can, type BrandSummary } from "@/lib/brands/api";
import type { Page } from "@/lib/http";
import { cn } from "@/lib/utils";

import { Sidebar, TabBar, TopBar } from "./navigation";

/**
 * Every signed-in page: a sidebar on wide screens, a top bar and a tab bar on
 * narrow ones. A page for one `task`, such as an editor, arranges all of its
 * room itself. It brings its own bar, and a phone then shows only that one.
 */
export function Shell({ children, task = false }: { children: ReactNode; task?: boolean }) {
  return (
    <div className="flex flex-1 flex-col lg:pl-65">
      {!task && (
        <header className="bar sticky top-0 z-30 flex h-13 items-center px-5 lg:hidden">
          <Suspense fallback={<Skeleton className="h-6 w-32" />}>
            <Top />
          </Suspense>
        </header>
      )}
      <Suspense fallback={<div aria-hidden="true" className="surface fixed inset-y-3 left-3 hidden w-62 lg:block" />}>
        <Side />
      </Suspense>
      <main className={cn("w-full flex-1 px-5", task ? "pb-5 lg:p-3" : "mx-auto max-w-280 pt-4 pb-32 lg:px-12 lg:pt-14 lg:pb-20")}>{children}</main>
      {!task && (
        <Suspense>
          <TabBar />
        </Suspense>
      )}
    </div>
  );
}

/** What the navigation shows of the account and its brands, read once for all its parts. */
const getPlaces = cache(async () => {
  const { account, token } = await requireAccount();
  // Without the brands the rest of the navigation still works.
  const result = await brandsRequest<Page<BrandSummary>>("/brands?sort=name&per_page=100", { token });
  return {
    account: { id: account.id, name: account.name, email: account.email, role: account.role },
    brands: (result.ok ? result.data.data : []).map(({ id, name, has_logo, updated_at, role }) => ({
      id,
      name,
      has_logo,
      updated_at,
      settings: can(role, account.role === "admin").edit,
    })),
  };
});

async function Side() {
  return <Sidebar {...await getPlaces()} />;
}

async function Top() {
  return <TopBar {...await getPlaces()} />;
}
