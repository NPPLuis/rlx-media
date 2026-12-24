"use client";

import { useRouter } from "next/navigation";

import { SearchField } from "@/components/forms/search-field";
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from "@/components/ui/select";
import {
  MAX_QUERY_LENGTH,
  filterHref,
  isTemplateSort,
  templateSorts,
  type GalleryQuery,
} from "@/lib/gallery/templates";

const ALL = "all";

type Option = { value: string; label: string };

/** Search, tag and sort of the gallery. Everything lives in the URL. */
export function GalleryFilters({ query, tags }: { query: GalleryQuery; tags: Option[] }) {
  const router = useRouter();
  const go = (change: Partial<GalleryQuery>) => router.push(filterHref(query, change));

  const tagItems = [{ value: ALL, label: "All tags" }, ...tags];
  // A tag in the URL that no template carries any more still shows as chosen.
  if (query.tag && !tags.some((t) => t.value === query.tag)) tagItems.push({ value: query.tag, label: query.tag });

  return (
    <div className="flex flex-col gap-1 sm:flex-row sm:items-center sm:gap-2">
      <SearchField label="Search templates" placeholder="Title, description or tag" value={query.q} maxLength={MAX_QUERY_LENGTH} onSearch={(q) => go({ q })} />
      <div className="-ml-3 flex gap-1 sm:ml-0">
        <Filter label="Tag" items={tagItems} value={query.tag || ALL} onChange={(v) => go({ tag: v === ALL ? "" : v })} />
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
      <SelectTrigger plain aria-label={label} className="max-w-52">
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
