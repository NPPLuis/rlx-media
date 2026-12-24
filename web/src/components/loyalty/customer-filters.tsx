"use client";

import { useRouter } from "next/navigation";

import { SearchField } from "@/components/forms/search-field";
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from "@/components/ui/select";
import { MAX_QUERY_LENGTH, cardSorts, cardsHref, isCardSort, type CardQuery } from "@/lib/loyalty/cards";

/** Search and sort of the customers list, kept in the address. A change starts again at page one. */
export function CustomerFilters({ brandId, query }: { brandId: string; query: CardQuery }) {
  const router = useRouter();
  const go = (next: Partial<CardQuery>) => router.replace(cardsHref(brandId, { ...query, ...next, page: 1 }));

  return (
    <div className="flex flex-col gap-1 sm:flex-row sm:items-center sm:gap-2">
      <SearchField label="Search by name or code" placeholder="Name or code" value={query.q} maxLength={MAX_QUERY_LENGTH} onSearch={(q) => go({ q })} />
      <Select items={[...cardSorts]} value={query.sort} onValueChange={(value) => isCardSort(value) && go({ sort: value })}>
        <SelectTrigger plain aria-label="Sort" className="max-sm:-ml-3">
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
