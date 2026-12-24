"use client";

import { useRouter } from "next/navigation";

import { Button } from "@/components/ui/button";
import { Input } from "@/components/ui/input";
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from "@/components/ui/select";
import { MAX_QUERY_LENGTH, cardSorts, cardsHref, isCardSort, type CardQuery } from "@/lib/loyalty/cards";

/** Search and sort of the customers list, kept in the address. A change starts again at page one. */
export function CustomerFilters({ brandId, query }: { brandId: string; query: CardQuery }) {
  const router = useRouter();
  const go = (next: Partial<CardQuery>) => router.replace(cardsHref(brandId, { ...query, ...next, page: 1 }));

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
        <Input type="search" name="q" defaultValue={query.q} maxLength={MAX_QUERY_LENGTH} placeholder="Name or code" aria-label="Search by name or code" />
        <Button type="submit" variant="outline">
          Search
        </Button>
      </form>
      <Select items={[...cardSorts]} value={query.sort} onValueChange={(value) => isCardSort(value) && go({ sort: value })}>
        <SelectTrigger aria-label="Sort" className="w-full sm:w-44">
          <SelectValue />
        </SelectTrigger>
        <SelectContent>
          {cardSorts.map((item) => (
            <SelectItem key={item.value} value={item.value}>
              {item.label}
            </SelectItem>
          ))}
        </SelectContent>
      </Select>
    </div>
  );
}
