import { Suspense } from "react";
import { cookies } from "next/headers";
import { redirect } from "next/navigation";

import { CustomerWebCard } from "@/components/loyalty/customer/customer-card";
import { CardDetails } from "@/components/loyalty/customer/details";
import { JoinForm } from "@/components/loyalty/customer/join-form";
import { Skeleton } from "@/components/ui/skeleton";
import { CARD_COOKIE, cardPath, customerWords } from "@/lib/loyalty/customer";
import { findCustomerCard, getPublicProgram } from "@/lib/loyalty/customer-data";

export default function JoinPage({ params, searchParams }: PageProps<"/join/[slug]">) {
  return (
    <main className="mx-auto w-full max-w-md flex-1 px-4 pt-[max(1rem,env(safe-area-inset-top))] pb-12 sm:pt-12">
      <Suspense fallback={<Skeleton aria-hidden="true" className="h-[25rem] w-full rounded-3xl" />}>
        <Join params={params} searchParams={searchParams} />
      </Suspense>
    </main>
  );
}

async function Join({ params, searchParams }: Pick<PageProps<"/join/[slug]">, "params" | "searchParams">) {
  const { slug } = await params;
  const { deleted } = await searchParams;
  const program = await getPublicProgram(slug);
  // Whoever scans the poster again gets the card they have.
  const mine = (await cookies()).get(CARD_COOKIE)?.value;
  if (mine && (await findCustomerCard(mine))) redirect(cardPath(mine));

  const words = customerWords[program.locale];
  return (
    <div lang={program.locale} className="flex flex-col gap-8">
      <title>{`${program.name}, ${program.brand_name}`}</title>
      {deleted && (
        <p role="status" className="surface px-4 py-3.5 text-center text-sm">
          {words.deleted}
        </p>
      )}
      <div className="drop-shadow-object">
        <CustomerWebCard program={program} />
      </div>
      <div className="px-2 text-center">
        <h1 className="text-2xl font-semibold text-balance">{words.rule(program.stamps_required, program.reward)}</h1>
        <p className="mt-2 text-pretty text-muted-foreground">
          {program.daily_limit !== null && `${words.limit(program.daily_limit)}. `}
          {words.noApp}
        </p>
      </div>
      {program.status === "active" ? <JoinForm slug={program.slug} locale={program.locale} /> : <p className="text-center">{words.paused}</p>}
      <CardDetails program={program} />
    </div>
  );
}
