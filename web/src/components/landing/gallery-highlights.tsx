import { Suspense } from "react";
import Link from "next/link";

import { artColumns } from "@/components/art/art-shelf";
import { TemplateGrid } from "@/components/gallery/template-card";
import { TilesPlaceholder } from "@/components/shell/placeholders";
import { buttonVariants } from "@/components/ui/button";
import { Skeleton } from "@/components/ui/skeleton";
import { galleryRequest, type CategoryCount, type Template } from "@/lib/gallery/api";
import {
  LANDING_COUNT,
  categoryLinks,
  liked,
  mostLikedHref,
  mostLikedPath,
  newestHref,
  newestPath,
  uniqueTemplates,
} from "@/lib/gallery/landing";
import { withPreviews, type CardTemplate } from "@/lib/gallery/previews";
import type { Page } from "@/lib/http";
import { cn } from "@/lib/utils";

const ROW = "lg:grid-cols-4";

/**
 * The gallery on the landing page: its categories, the newest templates and
 * the most liked ones. The landing page is the same for everyone, so the
 * gallery is read as a visitor.
 */
export function GalleryHighlights() {
  return (
    <section aria-labelledby="gallery-heading" className="mx-auto w-full max-w-300 px-5 py-16 sm:px-8 lg:py-20">
      <div className="flex max-w-2xl flex-col gap-3">
        <h2 id="gallery-heading" className="text-3xl font-semibold sm:text-4xl">
          From the gallery
        </h2>
        <p className="text-base text-pretty text-muted-foreground sm:text-lg">
          Designs that members published as templates. Copy one into your brand and change it from there
        </p>
      </div>
      <Suspense fallback={<Placeholder />}>
        <Highlights />
      </Suspense>
    </section>
  );
}

async function Highlights() {
  const [newest, popular, counts] = await Promise.all([
    galleryRequest<Page<Template>>(newestPath),
    galleryRequest<Page<Template>>(mostLikedPath),
    galleryRequest<Page<CategoryCount>>("/categories"),
  ]);
  if (!newest.ok) {
    return <p className="mt-8 text-sm text-muted-foreground">The gallery could not be loaded right now</p>;
  }
  const likedRow = popular.ok ? liked(popular.data.data) : [];
  const cards = new Map(
    (await withPreviews(uniqueTemplates(newest.data.data, likedRow), undefined)).map((t) => [t.id, t]),
  );
  const pick = (list: Template[]) => list.map((t) => cards.get(t.id)).filter((t): t is CardTemplate => t !== undefined);

  return (
    <div className="mt-8 flex flex-col gap-14">
      <Categories counts={counts.ok ? counts.data.data : []} />
      {newest.data.data.length === 0 ? (
        <p className="text-sm text-muted-foreground">
          No templates are published yet. They appear here once members publish their designs
        </p>
      ) : (
        <>
          <Row title="Newest" href={newestHref} templates={pick(newest.data.data)} />
          {likedRow.length > 0 && <Row title="Most liked" href={mostLikedHref} templates={pick(likedRow)} />}
        </>
      )}
    </div>
  );
}

function Categories({ counts }: { counts: CategoryCount[] }) {
  return (
    <nav aria-label="Categories">
      <ul className="flex flex-wrap gap-2">
        {categoryLinks(counts).map((category) => (
          <li key={category.value}>
            <Link href={category.href} className={buttonVariants({ variant: "outline" })}>
              {category.label}
              <span className="font-normal text-muted-foreground tabular-nums">{category.count.toLocaleString("en-GB")}</span>
            </Link>
          </li>
        ))}
      </ul>
    </nav>
  );
}

function Row({ title, href, templates }: { title: string; href: string; templates: CardTemplate[] }) {
  return (
    <div className="flex flex-col gap-6">
      <div className="flex items-center justify-between gap-4">
        <h3 className="text-xl font-semibold">{title}</h3>
        <Link href={href} className={buttonVariants({ variant: "outline", size: "sm" })}>
          See all
          <span className="sr-only">{title.toLowerCase()} templates</span>
        </Link>
      </div>
      <TemplateGrid templates={templates} label={`${title} templates`} className={ROW} />
    </div>
  );
}

function Placeholder() {
  return (
    <div className="mt-8 flex flex-col gap-14">
      <Skeleton aria-hidden="true" className="h-9 w-full max-w-xl pointer-coarse:h-11" />
      <TilesPlaceholder tiles={LANDING_COUNT} className={cn(artColumns, ROW)} tile="aspect-4/3" />
    </div>
  );
}
