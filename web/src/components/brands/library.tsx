import { Fragment, type ReactNode } from "react";
import Link from "next/link";

import { ChevronRightIcon, DownloadIcon, FolderIcon, SearchIcon } from "@/components/icons";
import { PageHeader } from "@/components/shell/page-header";
import { buttonVariants } from "@/components/ui/button";
import { Empty, EmptyContent, EmptyDescription, EmptyHeader, EmptyMedia, EmptyTitle } from "@/components/ui/empty";
import { List, ListItem } from "@/components/ui/list";
import { Pagination } from "@/components/ui/pagination";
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
import { FilePicture } from "./file-picture";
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
  const everything = libraryHref(brandId, { sort: query.sort });
  if (!files.ok || path === null) {
    return (
      <div className="flex flex-col gap-8">
        <PageHeader title="Files" />
        {filters}
        <Empty className="py-16">
          <EmptyHeader>
            <EmptyMedia><FolderIcon /></EmptyMedia>
            <EmptyTitle>This folder does not exist any more</EmptyTitle>
            <EmptyDescription>Someone deleted it. What was in it is not lost, since only empty folders can be deleted</EmptyDescription>
          </EmptyHeader>
          <EmptyContent>
            <Link href={everything} className={buttonVariants({ variant: "outline" })}>
              All files
            </Link>
          </EmptyContent>
        </Empty>
      </div>
    );
  }

  const { data: rows, meta } = files.data;
  const current = path.at(-1) ?? null;
  const parent = path.at(-2);
  const subfolders = !filtered && query.page === 1 ? childFolders(folders, query.folder) : [];
  const fileTargets = editable ? moveTargets(folders) : [];
  const nothing = subfolders.length === 0 && rows.length === 0;

  return (
    <div className="flex flex-col gap-8">
      <PageHeader
        title={current ? current.name : "Files"}
        description={current ? undefined : "Logos in other formats, fonts, photos, guidelines and anything else the brand needs, in folders and with tags"}
        back={current ? { href: libraryHref(brandId, { folder: parent?.id ?? null, sort: query.sort }), label: parent?.name ?? "Files" } : undefined}
      >
        {editable && !filtered && (
          <>
            <NewFolder brandId={brandId} parentId={query.folder} parentName={current ? current.name : "the top of the library"} />
            <UploadFile brandId={brandId} folderId={query.folder} />
          </>
        )}
      </PageHeader>
      {filters}

      {filtered && !nothing && (
        <p className="-mb-4 text-sm text-muted-foreground" role="status">
          {plural(meta.total, "file", "files")} found across the library.{" "}
          <Link href={everything} className="text-link underline-offset-4 hover:underline">
            Clear search and filters
          </Link>
        </p>
      )}

      {nothing ? (
        <Empty className="py-16">
          <EmptyHeader>
            <EmptyMedia>{filtered ? <SearchIcon /> : <FolderIcon />}</EmptyMedia>
            <EmptyTitle>{filtered ? "No files match" : current ? "This folder is empty" : "No files yet"}</EmptyTitle>
            <EmptyDescription>
              {filtered
                ? "Try another name, or fewer filters"
                : editable
                  ? "Upload a file, up to 100 MB. Everyone who works on the brand can download it"
                  : "Files that editors upload are listed here"}
            </EmptyDescription>
          </EmptyHeader>
          {filtered && (
            <EmptyContent>
              <Link href={everything} className={buttonVariants({ variant: "outline" })}>
                Clear search and filters
              </Link>
            </EmptyContent>
          )}
        </Empty>
      ) : (
        <List aria-label={current ? `Files in ${current.name}` : "Files"}>
          {subfolders.map((folder) => (
            <ListItem key={folder.id} inset={74} className="flex items-center transition-colors hover:bg-muted">
              <Link
                href={libraryHref(brandId, { folder: folder.id, sort: query.sort })}
                className="flex min-w-0 flex-1 items-center gap-3.5 rounded-2xl py-2.5 pl-4 focus-visible:outline-offset-[-2px]"
              >
                <span className="flex size-11 shrink-0 items-center justify-center rounded-lg bg-muted">
                  <FolderIcon className="size-6 text-link" />
                </span>
                <span className="flex min-w-0 flex-1 flex-col">
                  <span className="truncate text-sm">{folder.name}</span>
                  <span className="truncate text-xs text-muted-foreground tabular-nums">
                    {folder.folder_count + folder.resource_count === 0
                      ? "Empty"
                      : [
                          folder.folder_count > 0 && plural(folder.folder_count, "folder", "folders"),
                          folder.resource_count > 0 && plural(folder.resource_count, "file", "files"),
                        ]
                          .filter(Boolean)
                          .join(", ")}
                  </span>
                </span>
                {!editable && <ChevronRightIcon className="mr-3 text-muted-foreground" />}
              </Link>
              {editable && (
                <div className="pr-2.5 pl-2">
                  <FolderActions
                    brandId={brandId}
                    folder={{ id: folder.id, name: folder.name, parent_id: folder.parent_id, empty: folder.folder_count + folder.resource_count === 0 }}
                    targets={moveTargets(folders, folder.id)}
                  />
                </div>
              )}
            </ListItem>
          ))}
          {rows.map((file) => (
            <FileRow
              key={file.id}
              brandId={brandId}
              file={file}
              links={[
                ...(filtered ? [{ label: folderLabel(folders, file.folder_id), href: libraryHref(brandId, { folder: file.folder_id, sort: query.sort }) }] : []),
                ...file.tags.map((tag) => ({ label: tag, href: libraryHref(brandId, { tag, sort: query.sort }) })),
              ]}
            >
              {editable && (
                <FileActions brandId={brandId} file={{ id: file.id, name: file.name, folder_id: file.folder_id, tags: file.tags }} targets={fileTargets} />
              )}
            </FileRow>
          ))}
        </List>
      )}

      <Pagination label="File pages" page={query.page} pages={Math.ceil(meta.total / meta.per_page)} href={(page) => libraryHref(brandId, { ...query, page })} />
    </div>
  );
}

/** One file: how it looks, what it is, where it lies and what its tags are. */
function FileRow({
  brandId,
  file,
  links,
  children,
}: {
  brandId: string;
  file: Resource;
  /** Its folder, when the list does not show one, and its tags. */
  links: { label: string; href: string }[];
  children: ReactNode;
}) {
  const added = formatDate(file.created_at);
  return (
    <ListItem inset={74}>
      <div className="flex items-center gap-3.5 py-2.5 pr-2.5 pl-4">
        <FilePicture brandId={brandId} file={file} className="size-11 rounded-lg" />
        <div className="flex min-w-0 flex-1 flex-col">
          <span className="truncate text-sm">
            <span className="sr-only">{kindNames[file.kind] ?? "File"} </span>
            {file.name}
          </span>
          <span className="truncate text-xs text-muted-foreground tabular-nums">
            {[formatBytes(file.size_bytes), ...mediaDetails(file)].join(", ")}
            <span className="md:hidden">, {added}</span>
            {links.map((link) => (
              <Fragment key={link.href}>
                {", "}
                <Link href={link.href} className="text-link hover:underline">
                  {link.label}
                </Link>
              </Fragment>
            ))}
          </span>
        </div>
        <span className="hidden w-36 truncate text-sm text-muted-foreground lg:block">
          <span className="sr-only">Added by </span>
          {file.uploaded_by.name || "Unknown"}
        </span>
        <span className="hidden w-28 shrink-0 text-right text-sm text-muted-foreground tabular-nums md:block">
          <span className="sr-only">Added on </span>
          {added}
        </span>
        <div className="flex shrink-0">
          <a
            href={`/dashboard/brands/${brandId}/files/${file.id}`}
            download
            aria-label={`Download ${file.name}`}
            className={buttonVariants({ variant: "ghost", size: "icon-sm" })}
          >
            <DownloadIcon />
          </a>
          {children}
        </div>
      </div>
    </ListItem>
  );
}
