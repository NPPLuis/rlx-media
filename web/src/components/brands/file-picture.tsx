import { FileAudioIcon, FileIcon, FileImageIcon, FileTextIcon, FileVideoIcon, type Icon } from "@/components/icons";
import type { Resource } from "@/lib/brands/api";
import { cn } from "@/lib/utils";

const kindIcons: Record<Resource["kind"], Icon> = { image: FileImageIcon, video: FileVideoIcon, audio: FileAudioIcon, document: FileTextIcon, other: FileIcon };

/** A picture this large is not worth loading for a glance. */
const GLANCE_BYTES = 2 * 1024 * 1024;

type PicturedFile = Pick<Resource, "id" | "kind" | "size_bytes" | "has_thumbnail">;

/** A file as it looks: the picture, a frame of the video, or the sign of its kind. The caller gives it its size and shape. */
export function FilePicture({ brandId, file, className, iconClassName }: { brandId: string; file: PicturedFile; className: string; iconClassName?: string }) {
  const address = `/dashboard/brands/${brandId}/files/${file.id}`;
  const picture = file.has_thumbnail ? `${address}/thumbnail` : file.kind === "image" && file.size_bytes <= GLANCE_BYTES ? address : null;
  const KindIcon = kindIcons[file.kind] ?? FileIcon;
  return (
    <span
      className={cn(
        "relative flex shrink-0 items-center justify-center overflow-hidden bg-muted after:absolute after:inset-0 after:rounded-[inherit] after:inset-ring after:inset-ring-border",
        className,
      )}
    >
      {picture ? (
        // Already small, or a thumbnail from the brands service.
        // eslint-disable-next-line @next/next/no-img-element
        <img src={picture} alt="" loading="lazy" className="size-full object-cover" />
      ) : (
        <KindIcon className={cn("text-muted-foreground", iconClassName)} />
      )}
    </span>
  );
}
