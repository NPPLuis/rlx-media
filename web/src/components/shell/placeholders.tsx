import { ListItem } from "@/components/ui/list";
import { Skeleton } from "@/components/ui/skeleton";
import { cn } from "@/lib/utils";

// What stands on a page while it loads, in the shape of what comes, so that
// nothing jumps when it does.

/** The title of a page. */
export function HeaderPlaceholder({ action = false }: { action?: boolean }) {
  return (
    <div aria-hidden="true" className="flex items-end justify-between gap-6">
      <Skeleton className="h-10 w-56 max-w-[60%]" />
      {action && <Skeleton className="h-9 w-28 pointer-coarse:h-11" />}
    </div>
  );
}

/** A list of rows, with a title above it and with a picture in each. */
export function ListPlaceholder({ rows = 4, title = false, picture = false, className }: { rows?: number; title?: boolean; picture?: boolean; className?: string }) {
  return (
    <div aria-hidden="true" className={className}>
      {title && <Skeleton className="mb-3 ml-4 h-5 w-28 rounded-sm" />}
      <ul className="surface">
        {Array.from({ length: rows }, (_, i) => (
          <ListItem key={i} inset={picture ? 62 : 16} className="flex h-13 items-center gap-3.5 px-4">
            {picture && <Skeleton className="size-8 rounded-full" />}
            <Skeleton className={cn("h-4 rounded-sm", ["w-40", "w-52", "w-32", "w-44"][i % 4])} />
          </ListItem>
        ))}
      </ul>
    </div>
  );
}

/** Tiles in columns, each a picture with a name under it. */
export function TilesPlaceholder({ tiles = 4, className, tile }: { tiles?: number; className: string; tile: string }) {
  return (
    <div aria-hidden="true" className={className}>
      {Array.from({ length: tiles }, (_, i) => (
        <div key={i} className="flex flex-col gap-3">
          <Skeleton className={cn("w-full rounded-2xl", tile)} />
          <Skeleton className="h-4 w-28 rounded-sm" />
        </div>
      ))}
    </div>
  );
}

/** A piece of writing. */
export function TextPlaceholder({ className }: { className?: string }) {
  return (
    <div aria-hidden="true" className={cn("flex flex-col gap-3", className)}>
      <Skeleton className="mb-1 h-6 w-48 rounded-sm" />
      <Skeleton className="h-4 w-full rounded-sm" />
      <Skeleton className="h-4 w-11/12 rounded-sm" />
      <Skeleton className="h-4 w-2/3 rounded-sm" />
    </div>
  );
}
