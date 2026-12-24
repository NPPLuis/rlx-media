import { Suspense } from "react";
import Link from "next/link";

import { artColumns } from "@/components/art/art-shelf";
import { GalleryFilters } from "@/components/gallery/gallery-filters";
import { TemplateGrid } from "@/components/gallery/template-card";
import { GalleryIcon, SearchIcon, XIcon } from "@/components/icons";
import { PageHeader } from "@/components/shell/page-header";
import { HeaderPlaceholder, TilesPlaceholder } from "@/components/shell/placeholders";
import { buttonVariants } from "@/components/ui/button";
import { Empty, EmptyContent, EmptyDescription, EmptyHeader, EmptyMedia, EmptyTitle } from "@/components/ui/empty";
import { LinkTabs } from "@/components/ui/link-tabs";
import { Pagination } from "@/components/ui/pagination";
import { Skeleton } from "@/components/ui/skeleton";
import { optionalAccount } from "@/lib/auth/session";
import { galleryRead, type TagCount, type Template } from "@/lib/gallery/api";
import { withPreviews } from "@/lib/gallery/previews";
import {
  GALLERY_PATH,
  categories,
  categoryNames,
  filterHref,
  galleryHref,
  isFiltered,
  parseGalleryQuery,
  templatesPath,
  type GalleryQuery,
} from "@/lib/gallery/templates";
import type { Page } from "@/lib/http";
import { cn } from "@/lib/utils";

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
  const tagOptions = tags.ok ? tags.data.data.map((t) => ({ value: t.name, label: t.name })) : [];

  return (
    <div className="flex flex-col gap-8">
      <PageHeader
        title={query.category ? categoryNames[query.category] : "Gallery"}
        count={meta.total}
        description="Designs that members published as templates. Copy one into your brand to start from it"
      />

      <div className="flex flex-col gap-3">
        <LinkTabs
          label="Categories"
          className="sm:-ml-3"
          links={[
            { href: filterHref(query, { category: "" }), label: "All", current: !query.category },
            ...categories.map((c) => ({ href: filterHref(query, { category: c.value }), label: c.label, current: query.category === c.value })),
          ]}
        />
        {/* The key resets the search box when the URL changes, for example on back. */}
        <GalleryFilters key={`${query.q}|${query.tag}|${query.sort}`} query={query} tags={tagOptions} />
        <ScopeFilters query={query} templates={data} />
      </div>

      {templates.length === 0 ? (
        <Empty className="py-16">
          <EmptyHeader>
            <EmptyMedia>{isFiltered(query) ? <SearchIcon /> : <GalleryIcon />}</EmptyMedia>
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

      <Pagination label="Gallery pages" page={query.page} pages={Math.ceil(meta.total / meta.per_page)} href={(page) => galleryHref({ ...query, page })} />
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

function Placeholder() {
  return (
    <div className="flex flex-col gap-8">
      <HeaderPlaceholder />
      <Skeleton aria-hidden="true" className="h-9 w-full pointer-coarse:h-11" />
      <TilesPlaceholder tiles={6} className={cn(artColumns, "lg:grid-cols-3")} tile="aspect-4/3" />
    </div>
  );
}
