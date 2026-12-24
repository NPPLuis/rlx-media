"use client";

import { SearchIcon } from "@/components/icons";
import { Input } from "@/components/ui/input";

/** Searches a list when Enter or the magnifier is pressed. Emptying the field shows the whole list again. */
export function SearchField({
  label,
  placeholder,
  value,
  maxLength,
  onSearch,
}: {
  /** For screen readers: what is searched, and by what. */
  label: string;
  placeholder: string;
  /** What the list is searched for now. */
  value: string;
  maxLength: number;
  onSearch: (value: string) => void;
}) {
  return (
    <form
      role="search"
      className="relative min-w-0 flex-1"
      onSubmit={(event) => {
        event.preventDefault();
        const typed = new FormData(event.currentTarget).get("q");
        onSearch(typeof typed === "string" ? typed.trim().slice(0, maxLength) : "");
      }}
    >
      <button
        type="submit"
        aria-label="Search"
        className="absolute inset-y-0 left-0 z-10 flex w-10 items-center justify-center rounded-lg text-muted-foreground hover:text-foreground"
      >
        <SearchIcon />
      </button>
      <Input
        type="search"
        name="q"
        enterKeyHint="search"
        defaultValue={value}
        maxLength={maxLength}
        placeholder={placeholder}
        aria-label={label}
        className="pl-10"
        onChange={(event) => {
          if (event.target.value === "" && value !== "") onSearch("");
        }}
      />
    </form>
  );
}
