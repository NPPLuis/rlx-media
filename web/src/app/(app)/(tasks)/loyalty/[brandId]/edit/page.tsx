import { Suspense } from "react";
import { redirect } from "next/navigation";

import { saveCard } from "@/app/loyalty/actions";
import { CardEditor } from "@/components/loyalty/card-editor";
import { Skeleton } from "@/components/ui/skeleton";
import { designsRequest, type Design } from "@/lib/designs/api";
import { getLoyalty } from "@/lib/loyalty/data";
import { toCard } from "@/lib/loyalty/program";
import type { PictureKind } from "@/lib/loyalty/card";

export default function EditCardPage({ params }: PageProps<"/loyalty/[brandId]/edit">) {
  return (
    <Suspense fallback={<Placeholder />}>
      <EditCard params={params} />
    </Suspense>
  );
}

/** The bar, the card on its ground and the panel with its settings. */
function Placeholder() {
  return (
    <div aria-hidden="true" className="flex flex-col lg:h-[calc(100dvh-1.5rem)]">
      <div className="flex h-16 shrink-0 items-center justify-between lg:pr-1 lg:pl-3">
        <Skeleton className="h-5 w-40 rounded-sm" />
        <Skeleton className="h-9 w-24 pointer-coarse:h-11" />
      </div>
      <div className="flex min-h-0 flex-1 flex-col gap-3 lg:grid lg:grid-cols-[minmax(0,1fr)_380px]">
        <div className="flex h-62 items-center lg:h-auto lg:justify-center">
          <Skeleton className="h-60 w-39 rounded-xl lg:h-112 lg:w-75 lg:rounded-3xl" />
        </div>
        <div className="surface h-112 lg:h-auto" />
      </div>
    </div>
  );
}

async function EditCard({ params }: Pick<PageProps<"/loyalty/[brandId]/edit">, "params">) {
  const { brandId } = await params;
  const { brand, token, allowed, program, stats, known } = await getLoyalty(brandId);
  // Viewers can look at the card on its own page, which also says when a brand has to wait.
  if (!allowed.edit || !known) redirect(`/loyalty/${brand.id}`);

  const source = program?.background_design;
  const found = source ? await designsRequest<Design>(`/designs/${encodeURIComponent(source.id)}`, { token }) : null;
  const design = found?.ok ? { id: found.data.id, name: found.data.name, version: found.data.version } : null;
  const title = program ? "Edit loyalty card" : "New loyalty card";
  const picture = (kind: PictureKind) => (program?.images[kind] ? `/dashboard/loyalty/${brand.id}/images/${kind}?v=${program.version}` : null);

  return (
    <>
      <title>{`${title}, ${brand.name}, rlx media`}</title>
      <CardEditor
        // A version that was saved elsewhere starts the editor over with it.
        key={program?.version ?? 0}
        title={title}
        brand={{ id: brand.id, name: brand.name, has_logo: brand.has_logo, updated_at: brand.updated_at, colors: brand.colors, fonts: brand.fonts }}
        saved={program && toCard(program)}
        version={program?.version ?? 0}
        savedPictures={{ logo: picture("logo"), stamp: picture("stamp"), empty: picture("empty"), background: picture("background") }}
        design={design}
        customers={{ cards: stats.cards, inRound: stats.cards_in_round }}
        save={saveCard.bind(null, brand.id)}
      />
    </>
  );
}
