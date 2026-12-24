import type { ReactNode } from "react";

/** A titled part of a page, with room for one action beside the title. */
export function PageSection({
  title,
  description,
  level = 2,
  action,
  children,
}: {
  title: string;
  description?: string;
  level?: 1 | 2;
  action?: ReactNode;
  children: ReactNode;
}) {
  const Heading = level === 1 ? "h1" : "h2";
  return (
    <section className="flex min-w-0 flex-col gap-5">
      <div className="flex min-h-9 items-center justify-between gap-4">
        <div className="flex min-w-0 flex-col gap-1">
          <Heading className={level === 1 ? "text-3xl font-semibold" : "text-xl font-semibold"}>{title}</Heading>
          {description && <p className="max-w-prose text-sm text-pretty text-muted-foreground">{description}</p>}
        </div>
        {action}
      </div>
      {children}
    </section>
  );
}
