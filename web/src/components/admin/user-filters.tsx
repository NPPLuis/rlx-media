"use client";

import { useRouter } from "next/navigation";

import { Button } from "@/components/ui/button";
import { Input } from "@/components/ui/input";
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
      <form
        role="search"
        className="flex flex-1 gap-2"
        onSubmit={(event) => {
          event.preventDefault();
          const value = new FormData(event.currentTarget).get("q");
          go({ q: typeof value === "string" ? value.trim().slice(0, MAX_QUERY_LENGTH) : "" });
        }}
      >
        <Input
          type="search"
          name="q"
          defaultValue={query.q}
          maxLength={MAX_QUERY_LENGTH}
          placeholder="Name or email"
          aria-label="Search by name or email"
        />
        <Button type="submit" variant="outline">
          Search
        </Button>
      </form>
      <div className="grid grid-cols-2 gap-2 sm:flex">
        <Select
          items={roleItems}
          value={query.role || "all"}
          onValueChange={(value) => go({ role: isRole(value) ? value : "" })}
        >
          <SelectTrigger aria-label="Role" className="w-full sm:w-40">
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
          <SelectTrigger aria-label="Sort" className="w-full sm:w-40">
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
