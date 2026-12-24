import { Skeleton } from "@/components/ui/skeleton";

/** An editor before it has loaded: its bar, the ground of the work and the panels around it. */
export function EditorPlaceholder({ timeline = false }: { timeline?: boolean }) {
  return (
    <div aria-hidden="true" className="flex h-dvh flex-col bg-card">
      <div className="flex h-14 shrink-0 items-center px-4">
        <Skeleton className="h-5 w-44 rounded-sm" />
      </div>
      <div className="flex min-h-0 flex-1 gap-3 px-3 pb-3">
        <div className="flex-1" />
        <div className="panel hidden w-72 lg:block" />
      </div>
      {timeline && <div className="panel mx-3 mb-3 h-64 shrink-0" />}
    </div>
  );
}
