import { Suspense } from "react";
import { redirect } from "next/navigation";

import { findCard, giveReward, stampCard, undoEvent } from "@/app/loyalty/desk-actions";
import { Desk } from "@/components/loyalty/desk";
import { TaskBar } from "@/components/shell/task-bar";
import { Skeleton } from "@/components/ui/skeleton";
import { typedCode } from "@/lib/loyalty/codes";
import { getLoyalty } from "@/lib/loyalty/data";

export default function ScanPage({ params, searchParams }: PageProps<"/loyalty/[brandId]/scan">) {
  return (
    <Suspense fallback={<Skeleton aria-hidden="true" className="mx-auto mt-20 aspect-square w-full max-w-sm rounded-3xl" />}>
      <Scan params={params} searchParams={searchParams} />
    </Suspense>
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
    // As high as the screen, so that a phone has the buttons at the bottom.
    <div className="flex min-h-[calc(100dvh-1.25rem)] flex-col lg:min-h-[calc(100dvh-1.5rem)]">
      <title>{`Scan, ${brand.name}, rlx media`}</title>
      <TaskBar back={{ href: `/loyalty/${brand.id}`, label: "Back to the loyalty card" }} title="Scan loyalty cards" />
      <div className="mx-auto flex w-full max-w-sm flex-1 flex-col pt-4 pb-[env(safe-area-inset-bottom)] sm:flex-none lg:pt-10">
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
    </div>
  );
}
