import { Suspense } from "react";
import type { Metadata } from "next";
import Link from "next/link";
import { notFound } from "next/navigation";
import { TrashIcon } from "@/components/icons";

import { deleteUser } from "@/app/dashboard/admin/actions";
import { UserFilters } from "@/components/admin/user-filters";
import { UserRole } from "@/components/admin/user-role";
import { ConfirmButton } from "@/components/brands/confirm-button";
import { PersonAvatar } from "@/components/profiles/person-avatar";
import { buttonVariants } from "@/components/ui/button";
import { Separator } from "@/components/ui/separator";
import { Skeleton } from "@/components/ui/skeleton";
import { authRequest, type Account } from "@/lib/auth/api";
import { parseUserQuery, roleLabel, usersHref, usersPath, type UserQuery } from "@/lib/auth/admin";
import { profilePath } from "@/lib/auth/profiles";
import { requireAccount } from "@/lib/auth/session";
import { formatDate } from "@/lib/brands/api";
import type { Page } from "@/lib/http";

export const metadata: Metadata = { title: "Users" };

export default function AdminPage({ searchParams }: PageProps<"/dashboard/admin">) {
  return (
    <Suspense fallback={<Placeholder />}>
      <Users searchParams={searchParams} />
    </Suspense>
  );
}

function one(value: string | string[] | undefined) {
  return Array.isArray(value) ? value[0] : value;
}

async function Users({ searchParams }: Pick<PageProps<"/dashboard/admin">, "searchParams">) {
  const params = await searchParams;
  const { account, token } = await requireAccount();
  // Members never learn that the page exists. The service checks the role again.
  if (account.role !== "admin") notFound();

  const query = parseUserQuery({
    q: one(params.q),
    role: one(params.role),
    sort: one(params.sort),
    page: one(params.page),
  });
  const result = await authRequest<Page<Account>>(usersPath(query), { token });
  if (!result.ok) {
    if (result.status === 403) notFound();
    throw new Error("The accounts could not be loaded");
  }
  const { data: users, meta } = result.data;
  const pages = Math.max(1, Math.ceil(meta.total / meta.per_page));
  const filtered = query.q !== "" || query.role !== "";

  return (
    <div className="flex flex-col gap-8">
      <h1 className="text-2xl font-semibold tracking-tight">
        Users
        <span className="ml-2 text-base font-normal text-muted-foreground tabular-nums">
          {meta.total.toLocaleString("en-GB")}
        </span>
      </h1>
      {/* The key resets the search box when the URL changes, for example on back. */}
      <UserFilters key={`${query.q}|${query.role}|${query.sort}`} query={query} />

      {users.length === 0 ? (
        <p className="py-3 text-sm text-muted-foreground">
          {filtered ? "No accounts match this search" : "No accounts on this page"}
        </p>
      ) : (
        <ul aria-label="Accounts">
          {users.map((user, i) => {
            const self = user.id === account.id;
            return (
              <li key={user.id}>
                {i > 0 && <Separator />}
                <div className="flex items-center gap-3 py-3">
                  <PersonAvatar name={user.name} url={user.avatar_url} className="hidden sm:flex" />
                  <div className="min-w-0 flex-1">
                    <p className="truncate text-sm font-medium">
                      <Link href={profilePath(user.id)} className="hover:underline">
                        {user.name}
                      </Link>
                      {self && <span className="font-normal text-muted-foreground"> (you)</span>}
                    </p>
                    <p className="truncate text-xs text-muted-foreground">{user.email}</p>
                    <p className="truncate text-xs text-muted-foreground">
                      Joined {formatDate(user.created_at)}
                      {user.is_private && ", private"}
                    </p>
                  </div>
                  {self ? (
                    <>
                      <span className="text-sm text-muted-foreground">{roleLabel(user.role)}</span>
                      <span className="size-7 shrink-0" aria-hidden="true" />
                    </>
                  ) : (
                    <>
                      <UserRole userId={user.id} name={user.name} role={user.role} />
                      <ConfirmButton
                        variant="ghost"
                        size="icon-sm"
                        label={`Delete ${user.name}`}
                        title={`Delete ${user.name}`}
                        description={`${user.email} is deleted with their profile and follows, and removed from every brand they work on. Brands they own are deleted with their files and designs. This cannot be undone`}
                        confirm="Delete account"
                        action={deleteUser.bind(null, user.id)}
                      >
                        <TrashIcon />
                      </ConfirmButton>
                    </>
                  )}
                </div>
              </li>
            );
          })}
        </ul>
      )}

      {pages > 1 && <Pagination query={query} pages={pages} />}
    </div>
  );
}

function Pagination({ query, pages }: { query: UserQuery; pages: number }) {
  return (
    <nav aria-label="Account pages" className="flex items-center justify-center gap-4 text-sm">
      {query.page > 1 && (
        <Link href={usersHref({ ...query, page: query.page - 1 })} className={buttonVariants({ variant: "outline" })}>
          Previous
        </Link>
      )}
      <span className="text-muted-foreground tabular-nums">
        Page {query.page} of {pages}
      </span>
      {query.page < pages && (
        <Link href={usersHref({ ...query, page: query.page + 1 })} className={buttonVariants({ variant: "outline" })}>
          Next
        </Link>
      )}
    </nav>
  );
}

function Placeholder() {
  return (
    <div className="flex flex-col gap-8" aria-hidden="true">
      <Skeleton className="h-8 w-32" />
      <Skeleton className="h-8 w-full" />
      <div className="flex flex-col gap-4">
        {[0, 1, 2, 3, 4].map((i) => (
          <Skeleton key={i} className="h-12 w-full" />
        ))}
      </div>
    </div>
  );
}
