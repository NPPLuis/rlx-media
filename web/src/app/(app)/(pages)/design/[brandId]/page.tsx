import { Suspense } from "react";

import { copyDesignAtSize, deleteDesign } from "@/app/design/actions";
import { PenToolIcon } from "@/components/icons";
import { ArtFrame } from "@/components/art/art-frame";
import { ArtShelf, ArtTile, artColumns } from "@/components/art/art-shelf";
import { ItemMenu } from "@/components/art/item-menu";
import { NewDesign } from "@/components/design/new-design";
import { BrandFontFaces } from "@/components/fonts/brand-font-faces";
import { TemplatePreview } from "@/components/gallery/template-preview";
import { PageHeader } from "@/components/shell/page-header";
import { HeaderPlaceholder, TilesPlaceholder } from "@/components/shell/placeholders";
import { Empty, EmptyContent, EmptyDescription, EmptyHeader, EmptyMedia, EmptyTitle } from "@/components/ui/empty";
import { Pagination } from "@/components/ui/pagination";
import { formatDate } from "@/lib/brands/api";
import { getBrand } from "@/lib/brands/data";
import { formats } from "@/lib/design/formats";
import { readDocument } from "@/lib/design/scene";
import { designsRequest, type Design, type DesignSummary } from "@/lib/designs/api";
import { MAX_PREVIEW_CHARS } from "@/lib/gallery/previews";
import type { Page } from "@/lib/http";
import { pageOf } from "@/lib/page";
import { unbroken } from "@/lib/utils";

const PER_PAGE = 24;

export default function DesignsPage({ params, searchParams }: PageProps<"/design/[brandId]">) {
  return (
    <Suspense
      fallback={
        <div className="flex flex-col gap-10">
          <HeaderPlaceholder action />
          <TilesPlaceholder tiles={6} className={artColumns} tile="aspect-4/3" />
        </div>
      }
    >
      <Designs params={params} searchParams={searchParams} />
    </Suspense>
  );
}

async function Designs({ params, searchParams }: Pick<PageProps<"/design/[brandId]">, "params" | "searchParams">) {
  const { brandId } = await params;
  const page = pageOf((await searchParams).page);
  const { brand, token, allowed } = await getBrand(brandId);
  const result = await designsRequest<Page<DesignSummary>>(
    `/brands/${encodeURIComponent(brand.id)}/designs?sort=-updated_at&page=${page}&per_page=${PER_PAGE}`,
    { token },
  );
  if (!result.ok) throw new Error("The designs could not be loaded");
  const { data: designs, meta } = result.data;

  return (
    <div className="flex flex-col gap-10">
      <title>{`Designs, ${brand.name}, rlx media`}</title>
      <PageHeader title="Designs" description={`Posts, stories, slides and print pieces for ${brand.name}`}>
        {allowed.edit && designs.length > 0 && <NewDesign brandId={brand.id} />}
      </PageHeader>

      {designs.length === 0 ? (
        <Empty className="py-16">
          <EmptyHeader>
            <EmptyMedia><PenToolIcon /></EmptyMedia>
            <EmptyTitle>{page > 1 ? "No designs on this page" : "No designs yet"}</EmptyTitle>
            <EmptyDescription>
              {allowed.edit
                ? "Start with a format, then draw with shapes, the pen and text, and place the brand's images"
                : "Editors of the brand can start one"}
            </EmptyDescription>
          </EmptyHeader>
          {allowed.edit && (
            <EmptyContent>
              <NewDesign brandId={brand.id} label="Create a design" />
            </EmptyContent>
          )}
        </Empty>
      ) : (
        <>
          <BrandFontFaces brandId={brand.id} fonts={brand.fonts} />
          <ArtShelf label="Designs">
            {designs.map((design) => (
              <ArtTile
                key={design.id}
                href={`/design/${brand.id}/${design.id}`}
                name={design.name}
                detail={`${unbroken(`${design.width} × ${design.height}`)}, ${unbroken(formatDate(design.updated_at))}`}
                menu={
                  allowed.edit && (
                    <ItemMenu
                      copy={{
                        item: { name: design.name, width: design.width, height: design.height },
                        formats,
                        noun: "design",
                        description: "A new design with the layers refitted to the new artboard. This one stays as it is",
                        action: copyDesignAtSize.bind(null, brand.id, design.id),
                      }}
                      remove={{
                        title: `Delete ${design.name}`,
                        description: "The design is deleted for everyone who works on the brand. This cannot be undone",
                        confirm: "Delete design",
                        action: deleteDesign.bind(null, brand.id, design.id),
                      }}
                    />
                  )
                }
              >
                <Suspense fallback={<ArtFrame width={design.width} height={design.height} />}>
                  <DesignArt design={design} token={token} />
                </Suspense>
              </ArtTile>
            ))}
          </ArtShelf>
        </>
      )}

      <Pagination label="Design pages" page={page} pages={Math.ceil(meta.total / meta.per_page)} href={(n) => `/design/${brand.id}?page=${n}`} />
    </div>
  );
}

/** A design as it is saved. A listing has no documents, so each one is read on its own. */
async function DesignArt({ design, token }: { design: DesignSummary; token: string }) {
  const result = await designsRequest<Design>(`/designs/${encodeURIComponent(design.id)}`, { token });
  const { width, height } = design;
  const scene = result.ok && JSON.stringify(result.data.document).length <= MAX_PREVIEW_CHARS ? readDocument(result.data.document, width, height) : null;
  return <TemplatePreview brandFonts scene={scene} width={width} height={height} />;
}
