import { Suspense } from "react";
import { redirect } from "next/navigation";

import { saveCard } from "@/app/loyalty/actions";
import { Shell } from "@/components/dashboard/shell";
import { CardEditor } from "@/components/loyalty/card-editor";
import { Trail } from "@/components/loyalty/trail";
import { Skeleton } from "@/components/ui/skeleton";
import { designsRequest, type Design } from "@/lib/designs/api";
import { getLoyalty } from "@/lib/loyalty/data";
import { toCard } from "@/lib/loyalty/program";
import type { PictureKind } from "@/lib/loyalty/card";

export default function EditCardPage({ params }: PageProps<"/loyalty/[brandId]/edit">) {
  return (
    <Shell>
      <Suspense fallback={<Skeleton className="h-64 w-full" />}>
        <EditCard params={params} />
      </Suspense>
    </Shell>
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
  const picture = (kind: PictureKind) => (program?.images[kind] ? `/dashboard/loyalty/${brand.id}/images/${kind}?v=${program.version}` : null);

  return (
    <div className="flex flex-col gap-10">
      <title>{`${program ? "Edit" : "New"} loyalty card, ${brand.name}, rlx media`}</title>
      <header className="flex flex-col gap-6">
        <Trail brand={brand} page={program ? "Edit card" : "New card"} />
        <h1 className="text-2xl font-semibold tracking-tight">{program ? "Edit card" : "New card"}</h1>
      </header>
      <CardEditor
        // A version that was saved elsewhere starts the editor over with it.
        key={program?.version ?? 0}
        brand={{ id: brand.id, name: brand.name, has_logo: brand.has_logo, updated_at: brand.updated_at, colors: brand.colors, fonts: brand.fonts }}
        saved={program && toCard(program)}
        version={program?.version ?? 0}
        savedPictures={{ logo: picture("logo"), stamp: picture("stamp"), empty: picture("empty"), background: picture("background") }}
        design={design}
        customers={{ cards: stats.cards, inRound: stats.cards_in_round }}
        save={saveCard.bind(null, brand.id)}
      />
    </div>
  );
}
