"use client";

import { useRouter } from "next/navigation";

import { Button } from "@/components/ui/button";
import { Input } from "@/components/ui/input";
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from "@/components/ui/select";
import {
  MAX_QUERY_LENGTH,
  categories,
  filterHref,
  isCategory,
  isTemplateSort,
  templateSorts,
  type GalleryQuery,
} from "@/lib/gallery/templates";

const ALL = "all";

type Option = { value: string; label: string };

/** Search, category, tag and sort of the gallery. Everything lives in the URL. */
export function GalleryFilters({ query, tags }: { query: GalleryQuery; tags: Option[] }) {
  const router = useRouter();
  const go = (change: Partial<GalleryQuery>) => router.push(filterHref(query, change));

  const categoryItems = [{ value: ALL, label: "All categories" }, ...categories];
  const tagItems = [{ value: ALL, label: "All tags" }, ...tags];
  // A tag in the URL that no template carries any more still shows as chosen.
  if (query.tag && !tags.some((t) => t.value === query.tag)) tagItems.push({ value: query.tag, label: query.tag });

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
          placeholder="Title, description or tag"
          aria-label="Search templates"
        />
        <Button type="submit" variant="outline">
          Search
        </Button>
      </form>
      <div className="grid grid-cols-2 gap-2 md:grid-cols-3">
        <Filter
          label="Category"
          items={categoryItems}
          value={query.category || ALL}
          onChange={(v) => go({ category: isCategory(v) ? v : "" })}
        />
        <Filter label="Tag" items={tagItems} value={query.tag || ALL} onChange={(v) => go({ tag: v === ALL ? "" : v })} />
        <div className="col-span-2 md:col-span-1">
          <Filter
            label="Sort"
            items={[...templateSorts]}
            value={query.sort}
            onChange={(v) => {
              if (isTemplateSort(v)) go({ sort: v });
            }}
          />
        </div>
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
