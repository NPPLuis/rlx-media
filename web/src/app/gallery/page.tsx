import { Suspense } from "react";
import Link from "next/link";
import { XIcon } from "@/components/icons";

import { GalleryFilters } from "@/components/gallery/gallery-filters";
import { TemplateGrid } from "@/components/gallery/template-card";
import { buttonVariants } from "@/components/ui/button";
import { Empty, EmptyContent, EmptyDescription, EmptyHeader, EmptyTitle } from "@/components/ui/empty";
import { Skeleton } from "@/components/ui/skeleton";
import { optionalAccount } from "@/lib/auth/session";
import { galleryRead, type TagCount, type Template } from "@/lib/gallery/api";
import { withPreviews } from "@/lib/gallery/previews";
import {
  GALLERY_PATH,
  categoryNames,
  filterHref,
  galleryHref,
  isFiltered,
  parseGalleryQuery,
  templatesPath,
  type GalleryQuery,
} from "@/lib/gallery/templates";
import type { Page } from "@/lib/http";

export default function GalleryPage({ searchParams }: PageProps<"/gallery">) {
  return (
    <Suspense fallback={<Placeholder />}>
      <Gallery searchParams={searchParams} />
    </Suspense>
  );
}

function one(value: string | string[] | undefined) {
  return Array.isArray(value) ? value[0] : value;
}

async function Gallery({ searchParams }: Pick<PageProps<"/gallery">, "searchParams">) {
  const params = await searchParams;
  const query = parseGalleryQuery({
    q: one(params.q),
    type: one(params.type),
    category: one(params.category),
    tag: one(params.tag),
    brand: one(params.brand),
    author: one(params.author),
    sort: one(params.sort),
    page: one(params.page),
  });
  const token = (await optionalAccount())?.token;
  const [list, tags] = await Promise.all([
    galleryRead<Page<Template>>(templatesPath(query), token),
    galleryRead<Page<TagCount>>("/tags?sort=-count&per_page=100", token),
  ]);
  if (!list.ok) throw new Error("The gallery could not be loaded");
  const { data, meta } = list.data;
  const templates = await withPreviews(data, token);
  const pages = Math.max(1, Math.ceil(meta.total / meta.per_page));
  const tagOptions = tags.ok ? tags.data.data.map((t) => ({ value: t.name, label: t.name })) : [];

  return (
    <div className="flex flex-col gap-8">
      <header className="flex flex-col gap-1">
        <h1 className="text-2xl font-semibold tracking-tight">
          {query.category ? categoryNames[query.category] : "Gallery"}
          <span className="ml-2 text-base font-normal text-muted-foreground tabular-nums">
            {meta.total.toLocaleString("en-GB")}
          </span>
        </h1>
        <p className="text-sm text-muted-foreground">
          Designs that members published as templates. Copy one into your brand to start from it
        </p>
      </header>

      {/* The key resets the search box when the URL changes, for example on back. */}
      <GalleryFilters key={`${query.q}|${query.category}|${query.tag}|${query.sort}`} query={query} tags={tagOptions} />
      <ScopeFilters query={query} templates={data} />

      {templates.length === 0 ? (
        <Empty className="py-20">
          <EmptyHeader>
            <EmptyTitle>{query.page > 1 ? "No templates on this page" : isFiltered(query) ? "No templates match" : "No templates yet"}</EmptyTitle>
            <EmptyDescription>
              {query.page > 1
                ? "The list ends before this page"
                : isFiltered(query)
                  ? "Try another search or fewer filters"
                  : "Templates appear here once members publish their designs"}
            </EmptyDescription>
          </EmptyHeader>
          {(isFiltered(query) || query.page > 1) && (
            <EmptyContent>
              <Link href={GALLERY_PATH} className={buttonVariants({ variant: "outline" })}>
                Show every template
              </Link>
            </EmptyContent>
          )}
        </Empty>
      ) : (
        <TemplateGrid templates={templates} label="Templates" />
      )}

      {pages > 1 && <Pagination query={query} pages={pages} />}
    </div>
  );
}

/**
 * The brand and author filters, which are set from a template's page rather
 * than chosen from a list. Their names come from the templates shown.
 */
function ScopeFilters({ query, templates }: { query: GalleryQuery; templates: Template[] }) {
  const scopes: { key: "brand" | "author"; label: string }[] = [];
  if (query.brand) {
    const name = templates.find((t) => t.brand.id === query.brand)?.brand.name;
    scopes.push({ key: "brand", label: name ? `From ${name}` : "From one brand" });
  }
  if (query.author) {
    const name = templates.find((t) => t.author.id === query.author)?.author.name;
    scopes.push({ key: "author", label: name ? `By ${name}` : "By one member" });
  }
  if (scopes.length === 0) return null;
  return (
    <ul aria-label="Other filters" className="flex flex-wrap gap-2">
      {scopes.map((scope) => (
        <li key={scope.key}>
          <Link
            href={filterHref(query, { [scope.key]: "" })}
            className={buttonVariants({ variant: "outline", size: "sm" })}
            aria-label={`${scope.label}, remove this filter`}
          >
            {scope.label}
            <XIcon aria-hidden="true" />
          </Link>
        </li>
      ))}
    </ul>
  );
}

function Pagination({ query, pages }: { query: GalleryQuery; pages: number }) {
  return (
    <nav aria-label="Gallery pages" className="flex items-center justify-center gap-4 text-sm">
      {query.page > 1 && (
        <Link href={galleryHref({ ...query, page: query.page - 1 })} className={buttonVariants({ variant: "outline" })}>
          Previous
        </Link>
      )}
      <span className="text-muted-foreground tabular-nums">
        Page {query.page} of {pages}
      </span>
      {query.page < pages && (
        <Link href={galleryHref({ ...query, page: query.page + 1 })} className={buttonVariants({ variant: "outline" })}>
          Next
        </Link>
      )}
    </nav>
  );
}

function Placeholder() {
  return (
    <div className="flex flex-col gap-8" aria-hidden="true">
      <Skeleton className="h-8 w-40" />
      <Skeleton className="h-20 w-full" />
      <div className="grid grid-cols-2 gap-x-6 gap-y-10 sm:grid-cols-3 lg:grid-cols-4">
        {[0, 1, 2, 3].map((i) => (
          <Skeleton key={i} className="aspect-square w-full rounded-xl" />
        ))}
      </div>
    </div>
  );
}
