import { cn } from "@/lib/utils";

/** How far a card's round is, as plain dots. The number next to it says the same. */
export function StampDots({ stamps, required, small = false }: { stamps: number; required: number; small?: boolean }) {
  return (
    <ul aria-hidden="true" className={cn("flex flex-wrap", small ? "gap-1" : "gap-2")}>
      {Array.from({ length: required }, (_, i) => (
        <li key={i} className={cn("rounded-full transition-colors duration-350", small ? "size-2" : "size-6", i < stamps ? "bg-foreground" : "bg-secondary-press")} />
      ))}
    </ul>
  );
}
