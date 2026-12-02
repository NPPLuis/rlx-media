import Link from "next/link";

import type { CardTemplate } from "@/lib/gallery/previews";
import { categoryNames, templatePath } from "@/lib/gallery/templates";
import { cn } from "@/lib/utils";

import { TemplatePreview } from "./template-preview";

const count = (n: number, one: string, many: string) => `${n.toLocaleString("en-GB")} ${n === 1 ? one : many}`;

/** One template in a grid: its preview, title, brand and counts. */
export function TemplateCard({ template }: { template: CardTemplate }) {
  return (
    <Link
      href={templatePath(template.id)}
      className="group flex flex-col gap-3 rounded-xl outline-none focus-visible:ring-3 focus-visible:ring-ring/50"
    >
      <TemplatePreview
        scene={template.scene}
        width={template.width}
        height={template.height}
        className="transition-colors group-hover:bg-muted"
      />
      <span className="flex min-w-0 flex-col gap-0.5">
        <span className="truncate text-sm font-medium">{template.title}</span>
        <span className="truncate text-xs text-muted-foreground">
          {[template.brand.name, categoryNames[template.category]].filter(Boolean).join(", ")}
        </span>
        <span className="text-xs text-muted-foreground tabular-nums">
          {count(template.likes_count, "like", "likes")}, {count(template.copies_count, "copy", "copies")}
        </span>
      </span>
    </Link>
  );
}

/** A grid of template cards. The columns can be changed for a short row. */
export function TemplateGrid({
  templates,
  label,
  className = "sm:grid-cols-3 lg:grid-cols-4",
}: {
  templates: CardTemplate[];
  label: string;
  className?: string;
}) {
  return (
    <ul aria-label={label} className={cn("grid grid-cols-2 gap-x-6 gap-y-10", className)}>
      {templates.map((template) => (
        <li key={template.id} className="min-w-0">
          <TemplateCard template={template} />
        </li>
      ))}
    </ul>
  );
}
