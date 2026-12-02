"use client";

import { useRouter } from "next/navigation";

import { Button } from "@/components/ui/button";
import { Input } from "@/components/ui/input";
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from "@/components/ui/select";
import {
  MAX_QUERY_LENGTH,
  fileSorts,
  filterHref,
  isFileSort,
  isKind,
  kinds,
  type LibraryQuery,
} from "@/lib/brands/library";

const ALL = "all";

type Option = { value: string; label: string };

/**
 * Search, filters and sort of a brand's library. Everything lives in the URL.
 * A search or filter covers the whole library and starts again at page one.
 */
export function LibraryFilters({
  brandId,
  query,
  tags,
  authors,
}: {
  brandId: string;
  query: LibraryQuery;
  tags: Option[];
  authors: Option[];
}) {
  const router = useRouter();
  const go = (change: Partial<LibraryQuery>) => router.replace(filterHref(brandId, query, change));

  const typeItems = [{ value: ALL, label: "All types" }, ...kinds];
  const tagItems = [{ value: ALL, label: "All tags" }, ...tags];
  // A tag in the URL that no file carries any more still shows as chosen.
  if (query.tag && !tags.some((t) => t.value === query.tag)) tagItems.push({ value: query.tag, label: query.tag });
  const authorItems = [{ value: ALL, label: "Anyone" }, ...authors];
  if (query.author && !authors.some((a) => a.value === query.author)) {
    authorItems.push({ value: query.author, label: "Someone no longer on the brand" });
  }

  return (
    <div className="flex flex-col gap-3">
      <form
        role="search"
        className="flex gap-2"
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
          placeholder="File name"
          aria-label="Search the library by file name"
        />
        <Button type="submit" variant="outline">
          Search
        </Button>
      </form>
      <div className="grid grid-cols-2 gap-2 md:grid-cols-4">
        <Filter label="Type" items={typeItems} value={query.type || ALL} onChange={(v) => go({ type: isKind(v) ? v : "" })} />
        <Filter label="Tag" items={tagItems} value={query.tag || ALL} onChange={(v) => go({ tag: v === ALL ? "" : v })} />
        <Filter
          label="Added by"
          items={authorItems}
          value={query.author || ALL}
          onChange={(v) => go({ author: v === ALL ? "" : v })}
        />
        <Filter
          label="Sort"
          items={[...fileSorts]}
          value={query.sort}
          onChange={(v) => {
            if (isFileSort(v)) go({ sort: v });
          }}
        />
      </div>
    </div>
  );
}

function Filter({
  label,
  items,
  value,
  onChange,
}: {
  label: string;
  items: Option[];
  value: string;
  onChange: (value: string) => void;
}) {
  return (
    <Select items={items} value={value} onValueChange={(next) => next && onChange(next)}>
      <SelectTrigger aria-label={label} className="w-full min-w-0">
        <SelectValue />
      </SelectTrigger>
      <SelectContent>
        {items.map((item) => (
          <SelectItem key={item.value} value={item.value}>
            {item.label}
          </SelectItem>
        ))}
      </SelectContent>
    </Select>
  );
}
