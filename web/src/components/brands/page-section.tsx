import type { ReactNode } from "react";

/** A titled part of a brand page. Headings only, no boxes. */
export function PageSection({
  title,
  description,
  level = 2,
  children,
}: {
  title: string;
  description?: string;
  level?: 1 | 2;
  children: ReactNode;
}) {
  const Heading = level === 1 ? "h1" : "h2";
  return (
    <section className="flex flex-col gap-6">
      <div className="flex flex-col gap-1">
        <Heading className={level === 1 ? "text-2xl font-semibold tracking-tight" : "text-xl font-semibold tracking-tight"}>
          {title}
        </Heading>
        {description && <p className="text-sm text-muted-foreground">{description}</p>}
      </div>
      {children}
    </section>
  );
}
