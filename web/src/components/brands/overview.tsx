import Link from "next/link";

import { FileAudioIcon, FileIcon, FileImageIcon, FileTextIcon, FileVideoIcon, type Icon } from "@/components/icons";
import { placeIcons } from "@/components/shell/place-icons";
import { Avatar, AvatarFallback } from "@/components/ui/avatar";
import { List, ListRow } from "@/components/ui/list";
import { apps } from "@/lib/apps";
import { roleNames, type BrandColor, type Collaborator, type Resource } from "@/lib/brands/api";
import { initials } from "@/lib/initials";
import { readableOn } from "@/lib/loyalty/looks";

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

const kindIcons: Record<Resource["kind"], Icon> = { image: FileImageIcon, video: FileVideoIcon, audio: FileAudioIcon, document: FileTextIcon, other: FileIcon };

/** A picture this large is not worth loading for a glance. */
const GLANCE_BYTES = 2 * 1024 * 1024;

/** The newest files, as they look. */
export function NewestFiles({ brandId, files }: { brandId: string; files: Resource[] }) {
  const address = `/dashboard/brands/${brandId}/files`;
  return (
    <ul className="grid grid-cols-2 gap-x-4 gap-y-6 sm:grid-cols-4">
      {files.map((file) => {
        const picture = file.has_thumbnail ? `${address}/${file.id}/thumbnail` : file.kind === "image" && file.size_bytes <= GLANCE_BYTES ? `${address}/${file.id}` : null;
        const KindIcon = kindIcons[file.kind] ?? FileIcon;
        return (
          <li key={file.id} className="flex min-w-0 flex-col gap-2">
            <span className="surface relative flex aspect-4/3 items-center justify-center overflow-hidden after:absolute after:inset-0 after:rounded-2xl after:inset-ring after:inset-ring-border">
              {picture ? (
                // Already small, or a thumbnail from the brands service.
                // eslint-disable-next-line @next/next/no-img-element
                <img src={picture} alt="" className="size-full object-cover" />
              ) : (
                <KindIcon className="size-8 text-muted-foreground" />
              )}
            </span>
            <span className="truncate text-xs">{file.name}</span>
          </li>
        );
      })}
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
            title={
              <span className="flex min-w-0 items-center gap-3">
                <Avatar>
                  <AvatarFallback aria-hidden="true">{initials(name)}</AvatarFallback>
                </Avatar>
                <span className="truncate">{name}</span>
              </span>
            }
            value={roleNames[role]}
          />
        );
      })}
    </List>
  );
}
