import Link from "next/link";

import { placeIcons } from "@/components/shell/place-icons";
import { Avatar, AvatarFallback } from "@/components/ui/avatar";
import { List, ListRow } from "@/components/ui/list";
import { apps } from "@/lib/apps";
import { roleNames, type BrandColor, type Collaborator, type Resource } from "@/lib/brands/api";
import { initials } from "@/lib/initials";
import { readableOn } from "@/lib/loyalty/looks";

import { FilePicture } from "./file-picture";

const GRAY: BrandColor = { name: "Gray", hex: "#8e8e93" };

/** The apps, each on one of the brand's own colors. */
export function AppLinks({ brandId, colors }: { brandId: string; colors: BrandColor[] }) {
  return (
    <ul className="-mx-3 grid gap-1 sm:grid-cols-2">
      {apps.map((app, i) => {
        const { hex } = colors.length > 0 ? colors[i % colors.length] : GRAY;
        const AppIcon = placeIcons[app.id];
        return (
          <li key={app.id}>
            <Link href={app.href(brandId)} className="flex h-full items-start gap-4 rounded-2xl p-3 transition-colors hover:bg-muted active:bg-muted">
              <span
                className="flex size-14 shrink-0 items-center justify-center rounded-xl inset-ring inset-ring-border"
                style={{ backgroundColor: hex, color: readableOn(hex) }}
              >
                <AppIcon className="size-7" />
              </span>
              <span className="flex min-w-0 flex-col gap-0.5 pt-0.5">
                <span className="text-base font-medium">{app.name}</span>
                <span className="text-xs text-pretty text-muted-foreground">{app.description}</span>
              </span>
            </Link>
          </li>
        );
      })}
    </ul>
  );
}

/** The newest files, as they look. */
export function NewestFiles({ brandId, files }: { brandId: string; files: Resource[] }) {
  return (
    <ul className="grid grid-cols-2 gap-x-4 gap-y-6 sm:grid-cols-4">
      {files.map((file) => (
        <li key={file.id} className="flex min-w-0 flex-col gap-2">
          <FilePicture brandId={brandId} file={file} className="aspect-4/3 rounded-2xl" iconClassName="size-8" />
          <span className="truncate text-xs">{file.name}</span>
        </li>
      ))}
    </ul>
  );
}

/** The people who work on the brand, first the ones who joined first. */
export function PeopleList({ people }: { people: Collaborator[] }) {
  return (
    <List>
      {people.map(({ user, role }) => {
        const name = user.name || user.email;
        return (
          <ListRow
            key={user.id}
            picture={
              <Avatar>
                <AvatarFallback aria-hidden="true">{initials(name)}</AvatarFallback>
              </Avatar>
            }
            title={name}
            value={roleNames[role]}
          />
        );
      })}
    </List>
  );
}
