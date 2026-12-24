import { ArtShelf, ArtTile } from "@/components/art/art-shelf";
import type { CardTemplate } from "@/lib/gallery/previews";
import { categoryNames, templatePath } from "@/lib/gallery/templates";

import { TemplatePreview } from "./template-preview";

const count = (n: number, one: string, many: string) => `${n.toLocaleString("en-GB")} ${n === 1 ? one : many}`;

/** Templates next to each other: how each looks, whose it is and what people did with it. The columns can be changed for a short row. */
export function TemplateGrid({ templates, label, className = "lg:grid-cols-3" }: { templates: CardTemplate[]; label: string; className?: string }) {
  return (
    <ArtShelf label={label} className={className}>
      {templates.map((template) => (
        <ArtTile
          key={template.id}
          href={templatePath(template.id)}
          name={template.title}
          detail={
            <>
              <span className="block truncate">{[template.brand.name, categoryNames[template.category]].filter(Boolean).join(", ")}</span>
              <span className="block truncate">
                {count(template.likes_count, "like", "likes")}, {count(template.copies_count, "copy", "copies")}
              </span>
            </>
          }
        >
          <TemplatePreview scene={template.scene} width={template.width} height={template.height} />
        </ArtTile>
      ))}
    </ArtShelf>
  );
}
