import { cn } from "@/lib/utils";

/** How far a card's round is, as plain dots. The number next to it says the same. */
export function StampDots({ stamps, required }: { stamps: number; required: number }) {
  return (
    <ul aria-hidden="true" className="flex flex-wrap gap-1.5">
      {Array.from({ length: required }, (_, i) => (
        <li key={i} className={cn("size-5 rounded-full border-2 border-foreground/40", i < stamps && "border-foreground bg-foreground")} />
      ))}
    </ul>
  );
}
