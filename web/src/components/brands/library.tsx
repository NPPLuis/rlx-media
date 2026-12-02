import Link from "next/link";
import {
  ChevronRightIcon,
  DownloadIcon,
  FileAudioIcon,
  FileIcon,
  FileImageIcon,
  FileTextIcon,
  FileVideoIcon,
  FolderIcon,
  type LucideIcon,
} from "lucide-react";

import { buttonVariants } from "@/components/ui/button";
import { Table, TableBody, TableCell, TableHead, TableHeader, TableRow } from "@/components/ui/table";
import { brandsRequest, formatBytes, formatDate, type Collaborator, type Resource } from "@/lib/brands/api";
import {
  childFolders,
  folderLabel,
  folderPath,
  isFiltered,
  kindNames,
  mediaDetails,
  libraryHref,
  moveTargets,
  resourcesPath,
  type Folder,
  type LibraryQuery,
  type Tag,
} from "@/lib/brands/library";
import type { Page } from "@/lib/http";

import { FileActions } from "./file-actions";
import { FolderActions } from "./folder-actions";
import { LibraryFilters } from "./library-filters";
import { NewFolder } from "./new-folder";
import { UploadFile } from "./upload-file";

// A library has a handful of folders, tags and people, so the page reads all
// of them to draw the tree, the filters and the move targets. The caps keep a
// runaway library from turning one page view into hundreds of calls.
const MAX_LIST_PAGES = 10;

async function readAll<T>(path: string, token: string): Promise<T[] | null> {
  const items: T[] = [];
  for (let page = 1; page <= MAX_LIST_PAGES; page++) {
    const separator = path.includes("?") ? "&" : "?";
    const result = await brandsRequest<Page<T>>(`${path}${separator}page=${page}&per_page=100`, { token });
    if (!result.ok) return null;
    items.push(...result.data.data);
    if (items.length >= result.data.meta.total || result.data.data.length === 0) break;
  }
  return items;
}

const kindIcons: Record<Resource["kind"], LucideIcon> = {
  image: FileImageIcon,
  video: FileVideoIcon,
  audio: FileAudioIcon,
  document: FileTextIcon,
  other: FileIcon,
};

const plural = (count: number, one: string, many: string) => `${count.toLocaleString("en-GB")} ${count === 1 ? one : many}`;

export async function Library({
  brandId,
  token,
  editable,
  query,
}: {
  brandId: string;
  token: string;
  editable: boolean;
  query: LibraryQuery;
}) {
  const base = `/brands/${encodeURIComponent(brandId)}`;
  const [files, folders, tags, people] = await Promise.all([
    brandsRequest<Page<Resource>>(resourcesPath(brandId, query), { token }),
    readAll<Folder>(`${base}/folders`, token),
    readAll<Tag>(`${base}/tags?sort=name`, token),
    readAll<Collaborator>(`${base}/collaborators`, token),
  ]);
  if (!folders || !tags || !people) throw new Error("The library could not be loaded");

  const filtered = isFiltered(query);
  const path = !filtered && query.folder ? folderPath(folders, query.folder) : [];
  if (!files.ok) {
    if (files.error.code !== "folder_not_found") throw new Error("The files could not be loaded");
  }
  const filters = (
    <LibraryFilters
      key={`${query.q}|${query.type}|${query.tag}|${query.author}|${query.sort}`}
      brandId={brandId}
      query={query}
      tags={tags.map((t) => ({ value: t.name, label: `${t.name} (${t.count})` }))}
      authors={people.map((p) => ({ value: p.user.id, label: p.user.name || p.user.email }))}
    />
  );
  if (!files.ok || path === null) {
    return (
      <div className="flex flex-col gap-6">
        {filters}
        <p className="text-sm text-muted-foreground">
          This folder does not exist any more.{" "}
          <Link href={libraryHref(brandId, { sort: query.sort })} className="text-foreground underline underline-offset-4">
            Go to all files
          </Link>
        </p>
      </div>
    );
  }

  const { data: rows, meta } = files.data;
  const pages = Math.max(1, Math.ceil(meta.total / meta.per_page));
  const current = path.at(-1) ?? null;
  const subfolders = !filtered && query.page === 1 ? childFolders(folders, query.folder) : [];
  const fileTargets = editable ? moveTargets(folders) : [];
  const here = current ? current.name : "the top of the library";

  return (
    <div className="flex flex-col gap-6">
      {filters}

      <div className="flex flex-col gap-3 sm:flex-row sm:items-center sm:justify-between">
        {filtered ? (
          <p className="text-sm text-muted-foreground" role="status">
            {plural(meta.total, "file", "files")} found across the library.{" "}
            <Link
              href={libraryHref(brandId, { sort: query.sort })}
              className="text-foreground underline underline-offset-4"
            >
              Clear search and filters
            </Link>
          </p>
        ) : (
          <Breadcrumbs brandId={brandId} path={path} sort={query.sort} />
        )}
        {editable && !filtered && (
          <div className="flex gap-2">
            <UploadFile brandId={brandId} folderId={query.folder} folderName={here} />
            <NewFolder brandId={brandId} parentId={query.folder} parentName={here} />
          </div>
        )}
      </div>

      {subfolders.length === 0 && rows.length === 0 ? (
        <p className="py-3 text-sm text-muted-foreground">
          {filtered ? "No files match" : current ? "This folder is empty" : "No files yet"}
        </p>
      ) : (
        <Table>
          <TableHeader>
            <TableRow>
              <TableHead>Name</TableHead>
              <TableHead className="hidden text-right sm:table-cell">Size</TableHead>
              <TableHead className="hidden md:table-cell">Added by</TableHead>
              <TableHead className="hidden md:table-cell">Added</TableHead>
              <TableHead className="w-0">
                <span className="sr-only">Actions</span>
              </TableHead>
            </TableRow>
          </TableHeader>
          <TableBody>
            {subfolders.map((folder) => (
              <TableRow key={folder.id}>
                <TableCell className="w-full max-w-0">
                  <div className="flex items-center gap-3">
                    <FolderIcon aria-hidden="true" className="size-4 shrink-0 text-muted-foreground" />
                    <div className="min-w-0">
                      <Link
                        href={libraryHref(brandId, { folder: folder.id, sort: query.sort })}
                        className="block truncate font-medium hover:underline"
                      >
                        {folder.name}
                      </Link>
                      <span className="block truncate text-xs text-muted-foreground tabular-nums">
                        {folder.folder_count + folder.resource_count === 0
                          ? "Empty"
                          : [
                              folder.folder_count > 0 && plural(folder.folder_count, "folder", "folders"),
                              folder.resource_count > 0 && plural(folder.resource_count, "file", "files"),
                            ]
                              .filter(Boolean)
                              .join(", ")}
                      </span>
                    </div>
                  </div>
                </TableCell>
                <TableCell className="hidden sm:table-cell" />
                <TableCell className="hidden md:table-cell" />
                <TableCell className="hidden tabular-nums md:table-cell">{formatDate(folder.created_at)}</TableCell>
                <TableCell>
                  <div className="flex justify-end gap-1">
                    {editable && (
                      <FolderActions
                        brandId={brandId}
                        folder={{
                          id: folder.id,
                          name: folder.name,
                          parent_id: folder.parent_id,
                          empty: folder.folder_count + folder.resource_count === 0,
                        }}
                        targets={moveTargets(folders, folder.id)}
                      />
                    )}
                  </div>
                </TableCell>
              </TableRow>
            ))}
            {rows.map((file) => {
              const Icon = kindIcons[file.kind] ?? FileIcon;
              const details = mediaDetails(file);
              return (
                <TableRow key={file.id}>
                  <TableCell className="w-full max-w-0">
                    <div className="flex items-center gap-3">
                      {file.has_thumbnail ? (
                        // A small JPEG from the brands service; next/image would only re-encode it.
                        // eslint-disable-next-line @next/next/no-img-element
                        <img
                          src={`/dashboard/brands/${brandId}/files/${file.id}/thumbnail`}
                          alt={kindNames[file.kind] ?? "File"}
                          width={64}
                          height={36}
                          loading="lazy"
                          className="h-9 w-16 shrink-0 rounded-sm bg-muted object-cover"
                        />
                      ) : (
                        <Icon aria-label={kindNames[file.kind] ?? "File"} className="size-4 shrink-0 text-muted-foreground" />
                      )}
                      <div className="min-w-0">
                        <span className="block truncate font-medium">{file.name}</span>
                        <span className="block truncate text-xs text-muted-foreground">
                          <span className="tabular-nums sm:hidden">{formatBytes(file.size_bytes)}</span>
                          {details.length > 0 && (
                            <span className="tabular-nums">
                              <span className="sm:hidden">, </span>
                              {details.join(", ")}
                            </span>
                          )}
                          {filtered && (
                            <>
                              <span className={details.length > 0 ? undefined : "sm:hidden"}>, </span>
                              <Link
                                href={libraryHref(brandId, { folder: file.folder_id, sort: query.sort })}
                                className="hover:text-foreground hover:underline"
                              >
                                {folderLabel(folders, file.folder_id)}
                              </Link>
                            </>
                          )}
                        </span>
                        {file.tags.length > 0 && (
                          <span className="block truncate text-xs text-muted-foreground">
                            <span className="sr-only">Tags: </span>
                            {file.tags.map((tag, i) => (
                              <span key={tag}>
                                {i > 0 && ", "}
                                <Link
                                  href={libraryHref(brandId, { tag, sort: query.sort })}
                                  className="hover:text-foreground hover:underline"
                                >
                                  {tag}
                                </Link>
                              </span>
                            ))}
                          </span>
                        )}
                      </div>
                    </div>
                  </TableCell>
                  <TableCell className="hidden text-right tabular-nums sm:table-cell">{formatBytes(file.size_bytes)}</TableCell>
                  <TableCell className="hidden md:table-cell">{file.uploaded_by.name || "Unknown"}</TableCell>
                  <TableCell className="hidden tabular-nums md:table-cell">{formatDate(file.created_at)}</TableCell>
                  <TableCell>
                    <div className="flex justify-end gap-1">
                      <a
                        href={`/dashboard/brands/${brandId}/files/${file.id}`}
                        download
                        aria-label={`Download ${file.name}`}
                        className={buttonVariants({ variant: "ghost", size: "icon-sm" })}
                      >
                        <DownloadIcon />
                      </a>
                      {editable && (
                        <FileActions
                          brandId={brandId}
                          file={{ id: file.id, name: file.name, folder_id: file.folder_id, tags: file.tags }}
                          targets={fileTargets}
                        />
                      )}
                    </div>
                  </TableCell>
                </TableRow>
              );
            })}
          </TableBody>
        </Table>
      )}

      {pages > 1 && (
        <nav aria-label="File pages" className="flex items-center justify-center gap-4 text-sm">
          {query.page > 1 && (
            <Link href={libraryHref(brandId, { ...query, page: query.page - 1 })} className={buttonVariants({ variant: "outline" })}>
              Previous
            </Link>
          )}
          <span className="text-muted-foreground tabular-nums">
            Page {query.page} of {pages}
          </span>
          {query.page < pages && (
            <Link href={libraryHref(brandId, { ...query, page: query.page + 1 })} className={buttonVariants({ variant: "outline" })}>
              Next
            </Link>
          )}
        </nav>
      )}
    </div>
  );
}

function Breadcrumbs({ brandId, path, sort }: { brandId: string; path: Folder[]; sort: LibraryQuery["sort"] }) {
  const crumbs = [{ id: null as string | null, name: "All files" }, ...path];
  return (
    <nav aria-label="Folder" className="min-w-0">
      <ol className="flex min-w-0 flex-wrap items-center gap-1 text-sm">
        {crumbs.map((crumb, i) => {
          const last = i === crumbs.length - 1;
          return (
            <li key={crumb.id ?? "root"} className="flex min-w-0 items-center gap-1">
              {i > 0 && <ChevronRightIcon aria-hidden="true" className="size-4 shrink-0 text-muted-foreground" />}
              {last ? (
                <span aria-current="page" className="truncate font-medium">
                  {crumb.name}
                </span>
              ) : (
                <Link
                  href={libraryHref(brandId, { folder: crumb.id, sort })}
                  className="truncate text-muted-foreground transition-colors hover:text-foreground"
                >
                  {crumb.name}
                </Link>
              )}
            </li>
          );
        })}
      </ol>
    </nav>
  );
}
