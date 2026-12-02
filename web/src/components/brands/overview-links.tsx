import Link from "next/link";
import type { LucideIcon } from "lucide-react";
import { FileTextIcon, FilmIcon, FolderIcon, PenToolIcon, SettingsIcon, UsersIcon } from "lucide-react";

import { apps, plannedApps } from "@/lib/apps";
import { formatBytes, type Brand } from "@/lib/brands/api";

type Item = { href: string; title: string; meta: string; icon: LucideIcon };

function plural(n: number, one: string, many: string) {
  return `${n.toLocaleString("en-GB")} ${n === 1 ? one : many}`;
}

/** A grid of links: an icon, a title and one quiet line. Hover shows a surface, nothing is boxed at rest. */
function LinkGrid({ items, label }: { items: Item[]; label: string }) {
  return (
    <ul aria-label={label} className="-mx-3 grid gap-2 sm:grid-cols-2 lg:grid-cols-4">
      {items.map((item) => (
        <li key={item.href}>
          <Link
            href={item.href}
            className="flex h-full flex-col gap-3 rounded-xl p-3 transition-colors hover:bg-muted/50 focus-visible:bg-muted/50 focus-visible:outline-none"
          >
            <span className="flex size-10 items-center justify-center rounded-lg bg-muted">
              <item.icon aria-hidden="true" className="size-5 text-muted-foreground" />
            </span>
            <span className="flex flex-col gap-1">
              <span className="font-medium">{item.title}</span>
              <span className="text-sm text-muted-foreground">{item.meta}</span>
            </span>
          </Link>
        </li>
      ))}
    </ul>
  );
}

export function SectionLinks({ brand, settings }: { brand: Brand; settings: boolean }) {
  const base = `/dashboard/brands/${brand.id}`;
  const blocks = brand.description.length;
  const items: Item[] = [
    {
      href: `${base}/description`,
      title: "Description",
      meta: blocks === 0 ? "Not written yet" : plural(blocks, "block", "blocks"),
      icon: FileTextIcon,
    },
    {
      href: `${base}/files`,
      title: "Files",
      meta:
        brand.resource_count === 0
          ? "No files yet"
          : `${plural(brand.resource_count, "file", "files")}, ${formatBytes(brand.storage_bytes)}`,
      icon: FolderIcon,
    },
    {
      href: `${base}/people`,
      title: "People",
      meta: plural(brand.collaborator_count, "person", "people"),
      icon: UsersIcon,
    },
  ];
  if (settings) {
    items.push({ href: `${base}/settings`, title: "Settings", meta: "Name, logo and deletion", icon: SettingsIcon });
  }
  return <LinkGrid items={items} label="Brand sections" />;
}

const appIcons: Record<string, LucideIcon> = { design: PenToolIcon, video: FilmIcon };

export function AppLinks({ brandId }: { brandId: string }) {
  return (
    <div className="flex flex-col gap-4">
      <LinkGrid
        label="Apps"
        items={apps.map((app) => ({
          href: app.href(brandId),
          title: app.name,
          meta: app.description,
          icon: appIcons[app.id] ?? PenToolIcon,
        }))}
      />
      <p className="text-sm text-muted-foreground">Planned next: {plannedApps}. Not available yet</p>
    </div>
  );
}
