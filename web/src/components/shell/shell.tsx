import { Suspense, cache, type ReactNode } from "react";

import { Skeleton } from "@/components/ui/skeleton";
import { requireAccount } from "@/lib/auth/session";
import { brandsRequest, can, type BrandSummary } from "@/lib/brands/api";
import type { Page } from "@/lib/http";

import { Sidebar, SidebarPlaceholder, TabBar, TopBar } from "./navigation";

/**
 * Around the signed-in pages: a sidebar on wide screens, a top bar and a tab
 * bar on narrow ones. A page for one task has no bars but its own, so the top
 * bar is then empty.
 */
export function Shell({ children }: { children: ReactNode }) {
  return (
    <div className="flex flex-1 flex-col lg:pl-65">
      <header className="bar sticky top-0 z-30 flex h-13 items-center px-5 empty:hidden lg:hidden">
        <Suspense fallback={<Skeleton className="h-6 w-32" />}>
          <Top />
        </Suspense>
      </header>
      <Suspense fallback={<SidebarPlaceholder />}>
        <Side />
      </Suspense>
      {children}
      <Suspense>
        <TabBar />
      </Suspense>
    </div>
  );
}

/** What the navigation shows of the account and its brands, read once for all its parts. */
const getPlaces = cache(async () => {
  const { account, token } = await requireAccount();
  // Without the brands the rest of the navigation still works.
  const result = await brandsRequest<Page<BrandSummary>>("/brands?sort=name&per_page=100", { token });
  // Administrators open every brand, and see only their own in this list.
  const complete = result.ok && account.role !== "admin" && result.data.meta.total <= result.data.data.length;
  return {
    complete,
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
