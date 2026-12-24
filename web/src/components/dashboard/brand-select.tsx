"use client";

import { useRouter } from "next/navigation";

import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from "@/components/ui/select";

/** Chooses which brand the overview figures describe. */
export function BrandSelect({ brands, selected }: { brands: { id: string; name: string }[]; selected: string }) {
  const router = useRouter();
  const items = [{ value: "all", label: "All brands" }, ...brands.map((b) => ({ value: b.id, label: b.name }))];
  return (
    <Select
      items={items}
      value={selected}
      onValueChange={(value) => router.replace(value === "all" ? "/dashboard" : `/dashboard?brand=${value}`)}
    >
      <SelectTrigger plain aria-label="Brand shown in the figures" className="-mr-2 max-w-56">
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
