import type { ReactNode } from "react";

/** A titled part of an editor's panel, with room for one action beside the title. */
export function PanelSection({ title, action, children }: { title: string; action?: ReactNode; children: ReactNode }) {
  return (
    <section className="relative flex flex-col gap-3 p-4 not-first:before:absolute not-first:before:inset-x-4 not-first:before:top-0 not-first:before:h-px not-first:before:bg-border">
      <div className="flex min-h-5 items-center justify-between gap-2">
        <h2 className="truncate text-xs font-semibold">{title}</h2>
        {action}
      </div>
      {children}
    </section>
  );
}
