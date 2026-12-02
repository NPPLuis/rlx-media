import Link from "next/link";
import { DownloadIcon, Trash2Icon } from "lucide-react";

import { deleteResource } from "@/app/dashboard/brands/actions";
import { buttonVariants } from "@/components/ui/button";
import { Table, TableBody, TableCell, TableHead, TableHeader, TableRow } from "@/components/ui/table";
import { brandsRequest, formatBytes, formatDate, type Resource } from "@/lib/brands/api";
import type { Page } from "@/lib/http";

import { ConfirmButton } from "./confirm-button";
import { UploadFile } from "./upload-file";

const PER_PAGE = 20;

export async function Files({
  brandId,
  token,
  editable,
  page,
}: {
  brandId: string;
  token: string;
  editable: boolean;
  page: number;
}) {
  const result = await brandsRequest<Page<Resource>>(
    `/brands/${encodeURIComponent(brandId)}/resources?sort=-created_at&page=${page}&per_page=${PER_PAGE}`,
    { token },
  );
  if (!result.ok) throw new Error("The files could not be loaded");
  const { data: files, meta } = result.data;
  const pages = Math.max(1, Math.ceil(meta.total / meta.per_page));
  const base = `/dashboard/brands/${brandId}`;

  return (
    <div className="flex flex-col gap-6">
      {editable && <UploadFile brandId={brandId} />}
      {files.length === 0 ? (
        <p className="text-sm text-muted-foreground">No files yet</p>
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
            {files.map((file) => (
              <TableRow key={file.id}>
                <TableCell className="max-w-0 w-full">
                  <span className="block truncate font-medium">{file.name}</span>
                  <span className="block text-xs text-muted-foreground sm:hidden tabular-nums">
                    {formatBytes(file.size_bytes)}
                  </span>
                </TableCell>
                <TableCell className="hidden text-right tabular-nums sm:table-cell">{formatBytes(file.size_bytes)}</TableCell>
                <TableCell className="hidden md:table-cell">{file.uploaded_by.name || "Unknown"}</TableCell>
                <TableCell className="hidden tabular-nums md:table-cell">{formatDate(file.created_at)}</TableCell>
                <TableCell>
                  <div className="flex justify-end gap-1">
                    <a
                      href={`${base}/files/${file.id}`}
                      download
                      aria-label={`Download ${file.name}`}
                      className={buttonVariants({ variant: "ghost", size: "icon-sm" })}
                    >
                      <DownloadIcon />
                    </a>
                    {editable && (
                      <ConfirmButton
                        variant="ghost"
                        size="icon-sm"
                        label={`Delete ${file.name}`}
                        title={`Delete ${file.name}`}
                        description="The file is removed from the brand for everyone. This cannot be undone"
                        confirm="Delete file"
                        action={deleteResource.bind(null, brandId, file.id)}
                      >
                        <Trash2Icon />
                      </ConfirmButton>
                    )}
                  </div>
                </TableCell>
              </TableRow>
            ))}
          </TableBody>
        </Table>
      )}
      {pages > 1 && (
        <nav aria-label="File pages" className="flex items-center justify-center gap-4 text-sm">
          {page > 1 && (
            <Link href={`${base}/files?page=${page - 1}`} className={buttonVariants({ variant: "outline" })}>
              Previous
            </Link>
          )}
          <span className="text-muted-foreground tabular-nums">
            Page {page} of {pages}
          </span>
          {page < pages && (
            <Link href={`${base}/files?page=${page + 1}`} className={buttonVariants({ variant: "outline" })}>
              Next
            </Link>
          )}
        </nav>
      )}
    </div>
  );
}
