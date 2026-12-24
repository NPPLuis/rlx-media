import { HeaderPlaceholder, ListPlaceholder } from "@/components/shell/placeholders";
import { Skeleton } from "@/components/ui/skeleton";

/** The history of a design or a video while it loads: the version that is shown, and the list of them. */
export function VersionsPlaceholder() {
  return (
    <div className="flex flex-col gap-10">
      <HeaderPlaceholder />
      <div className="grid items-start gap-10 xl:grid-cols-[minmax(0,1fr)_20rem]">
        <Skeleton aria-hidden="true" className="aspect-4/3 w-full rounded-2xl" />
        <ListPlaceholder title rows={5} />
      </div>
    </div>
  );
}
