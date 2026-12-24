"use client";

import { useRouter } from "next/navigation";

import { SearchField } from "@/components/forms/search-field";
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from "@/components/ui/select";
import { MAX_QUERY_LENGTH, isRole, isUserSort, roles, userSorts, usersHref, type UserQuery } from "@/lib/auth/admin";

const roleItems = [{ value: "all", label: "All roles" }, ...roles];

/**
 * Search, role filter and sort of the users list. Everything lives in the URL,
 * so a filtered list can be shared and the back button works. Changing a
 * filter starts again at page one.
 */
export function UserFilters({ query }: { query: UserQuery }) {
  const router = useRouter();
  const go = (next: Partial<UserQuery>) => router.replace(usersHref({ ...query, ...next, page: 1 }));

  return (
    <div className="flex flex-col gap-3 sm:flex-row sm:items-center">
      <SearchField label="Search by name or email" placeholder="Name or email" value={query.q} maxLength={MAX_QUERY_LENGTH} onSearch={(q) => go({ q })} />
      <div className="flex gap-1">
        <Select
          items={roleItems}
          value={query.role || "all"}
          onValueChange={(value) => go({ role: isRole(value) ? value : "" })}
        >
          <SelectTrigger plain aria-label="Role">
            <SelectValue />
          </SelectTrigger>
          <SelectContent>
            {roleItems.map((item) => (
              <SelectItem key={item.value} value={item.value}>
                {item.label}
              </SelectItem>
            ))}
          </SelectContent>
        </Select>
        <Select
          items={[...userSorts]}
          value={query.sort}
          onValueChange={(value) => {
            if (isUserSort(value)) go({ sort: value });
          }}
        >
          <SelectTrigger plain aria-label="Sort">
            <SelectValue />
          </SelectTrigger>
          <SelectContent>
            {userSorts.map((item) => (
              <SelectItem key={item.value} value={item.value}>
                {item.label}
              </SelectItem>
            ))}
          </SelectContent>
        </Select>
      </div>
    </div>
  );
}
