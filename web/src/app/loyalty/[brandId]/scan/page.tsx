import { Suspense } from "react";
import { redirect } from "next/navigation";

import { findCard, giveReward, stampCard, undoEvent } from "@/app/loyalty/desk-actions";
import { Shell } from "@/components/dashboard/shell";
import { Desk } from "@/components/loyalty/desk";
import { Trail } from "@/components/loyalty/trail";
import { Skeleton } from "@/components/ui/skeleton";
import { typedCode } from "@/lib/loyalty/codes";
import { getLoyalty } from "@/lib/loyalty/data";

export default function ScanPage({ params, searchParams }: PageProps<"/loyalty/[brandId]/scan">) {
  return (
    <Shell>
      <Suspense fallback={<Skeleton className="h-64 w-full" />}>
        <Scan params={params} searchParams={searchParams} />
      </Suspense>
    </Shell>
  );
}

async function Scan({ params, searchParams }: Pick<PageProps<"/loyalty/[brandId]/scan">, "params" | "searchParams">) {
  const { brandId } = await params;
  const { card } = await searchParams;
  const { brand, allowed, program } = await getLoyalty(brandId);
  if (!allowed.edit || !program || program.status === "draft") redirect(`/loyalty/${brand.id}`);

  // The page of a customer's card opens the counter with that card.
  const code = typeof card === "string" ? typedCode(card) : null;
  const found = code ? await findCard(brand.id, code) : null;

  return (
    <div className="mx-auto flex w-full max-w-sm flex-col gap-8">
      <title>{`Scan, ${brand.name}, rlx media`}</title>
      <Trail brand={brand} page="Scan" />
      <h1 className="sr-only">Scan a loyalty card</h1>
      <Desk
        key={code}
        open={found?.ok ? found.card : null}
        actions={{
          find: findCard.bind(null, brand.id),
          stamp: stampCard.bind(null, brand.id),
          give: giveReward.bind(null, brand.id),
          undo: undoEvent.bind(null, brand.id),
        }}
      />
    </div>
  );
}
