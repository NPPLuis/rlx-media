import { Suspense } from "react";
import type { Metadata } from "next";
import Link from "next/link";
import { notFound } from "next/navigation";
import { SearchIcon, TrashIcon } from "@/components/icons";

import { deleteUser } from "@/app/dashboard/admin/actions";
import { UserFilters } from "@/components/admin/user-filters";
import { UserRole } from "@/components/admin/user-role";
import { ConfirmButton } from "@/components/brands/confirm-button";
import { PersonAvatar } from "@/components/profiles/person-avatar";
import { PageHeader } from "@/components/shell/page-header";
import { HeaderPlaceholder, ListPlaceholder } from "@/components/shell/placeholders";
import { Empty, EmptyDescription, EmptyHeader, EmptyMedia, EmptyTitle } from "@/components/ui/empty";
import { List, ListRow } from "@/components/ui/list";
import { Pagination } from "@/components/ui/pagination";
import { Skeleton } from "@/components/ui/skeleton";
import { authRequest, type Account } from "@/lib/auth/api";
import { parseUserQuery, roleLabel, usersHref, usersPath } from "@/lib/auth/admin";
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
  const filtered = query.q !== "" || query.role !== "";

  return (
    <div className="flex flex-col gap-8">
      <PageHeader title="Users" count={meta.total} />
      {/* The key resets the search box when the URL changes, for example on back. */}
      <UserFilters key={`${query.q}|${query.role}|${query.sort}`} query={query} />

      {users.length === 0 ? (
        <Empty className="py-16">
          <EmptyHeader>
            <EmptyMedia><SearchIcon /></EmptyMedia>
            <EmptyTitle>{filtered ? "No accounts match" : "No accounts on this page"}</EmptyTitle>
            <EmptyDescription>{filtered ? "Try another name, email or role" : "Go back to the first page"}</EmptyDescription>
          </EmptyHeader>
        </Empty>
      ) : (
        <List aria-label="Accounts">
          {users.map((user) => {
            const self = user.id === account.id;
            return (
              <ListRow
                key={user.id}
                picture={<PersonAvatar name={user.name} url={user.avatar_url} />}
                title={
                  <>
                    <Link href={profilePath(user.id)} className="hover:underline">
                      {user.name}
                    </Link>
                    {self && <span className="text-muted-foreground"> (you)</span>}
                  </>
                }
                detail={
                  <>
                    <span className="block truncate">{user.email}</span>
                    <span className="block truncate">
                      <span className="max-sm:sr-only">Joined </span>
                      {formatDate(user.created_at)}
                      {user.is_private && ", private"}
                    </span>
                  </>
                }
              >
                {self ? (
                  <span className="text-sm text-muted-foreground">{roleLabel(user.role)}</span>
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
              </ListRow>
            );
          })}
        </List>
      )}

      <Pagination label="Account pages" page={query.page} pages={Math.ceil(meta.total / meta.per_page)} href={(page) => usersHref({ ...query, page })} />
    </div>
  );
}

function Placeholder() {
  return (
    <div className="flex flex-col gap-8">
      <HeaderPlaceholder />
      <Skeleton className="h-9 w-full pointer-coarse:h-11" />
      <ListPlaceholder picture rows={6} />
    </div>
  );
}
