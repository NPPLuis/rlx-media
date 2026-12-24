import { Suspense } from "react";
import Link from "next/link";
import { notFound, redirect } from "next/navigation";

import { deleteCard } from "@/app/loyalty/actions";
import { ConfirmButton } from "@/components/brands/confirm-button";
import { PageSection } from "@/components/brands/page-section";
import { Shell } from "@/components/dashboard/shell";
import { StampDots } from "@/components/loyalty/stamp-dots";
import { Trail } from "@/components/loyalty/trail";
import { buttonVariants } from "@/components/ui/button";
import { Separator } from "@/components/ui/separator";
import { Skeleton } from "@/components/ui/skeleton";
import { brandsRequest, type Collaborator } from "@/lib/brands/api";
import type { Page } from "@/lib/http";
import { loyaltyRequest } from "@/lib/loyalty/api";
import { eventText, formatWhen, type CardDetails, type CardEvent } from "@/lib/loyalty/cards";
import { writtenCode } from "@/lib/loyalty/codes";
import { getLoyalty } from "@/lib/loyalty/data";
import { cn } from "@/lib/utils";

export default function CustomerPage({ params }: PageProps<"/loyalty/[brandId]/customers/[code]">) {
  return (
    <Shell>
      <Suspense fallback={<Skeleton className="h-64 w-full" />}>
        <Customer params={params} />
      </Suspense>
    </Shell>
  );
}

async function Customer({ params }: Pick<PageProps<"/loyalty/[brandId]/customers/[code]">, "params">) {
  const { brandId, code } = await params;
  const { brand, account, token, allowed, program } = await getLoyalty(brandId);
  if (!allowed.edit || !program) redirect(`/loyalty/${brand.id}`);

  const path = `/brands/${encodeURIComponent(brand.id)}`;
  const [found, people] = await Promise.all([
    loyaltyRequest<CardDetails>(`${path}/cards/${encodeURIComponent(code)}`, { token }),
    brandsRequest<Page<Collaborator>>(`${path}/collaborators?per_page=100`, { token }),
  ]);
  if (!found.ok) {
    if (found.status === 404) notFound();
    throw new Error("The card could not be loaded");
  }
  const card = found.data;
  const names = new Map(people.ok ? people.data.data.map(({ user }) => [user.id, user.name]) : []);
  const who = ({ actor_id: id, actor_name: phone }: CardEvent) => phone ?? (id === account.id ? "You" : (names.get(id) ?? "Someone else"));

  return (
    <div className="flex flex-col gap-10">
      <title>{`${card.first_name}, ${brand.name}, rlx media`}</title>
      <header className="flex flex-col gap-6">
        <Trail brand={brand} page={{ name: card.first_name, under: { name: "Customers", href: `/loyalty/${brand.id}/customers` } }} />
        <div className="flex flex-col gap-4 sm:flex-row sm:items-center sm:justify-between">
          <div>
            <h1 className="text-2xl font-semibold tracking-tight">{card.first_name}</h1>
            <p className="mt-1 text-sm text-muted-foreground tabular-nums">
              <span className="font-mono">{writtenCode(card.code)}</span>, since {formatWhen(card.created_at, program.timezone)}, {card.visits === 1 ? "1 visit" : `${card.visits} visits`}
            </p>
          </div>
          <div className="flex flex-wrap gap-2">
            <Link href={`/loyalty/${brand.id}/scan?card=${card.code}`} className={buttonVariants()}>
              Add stamps or give a reward
            </Link>
            <ConfirmButton
              variant="outline"
              title={`Delete ${card.first_name}'s card`}
              description="The card goes with its stamps and rewards, also from the customer's phone. This cannot be undone"
              confirm="Delete card"
              action={deleteCard.bind(null, brand.id, card.code)}
            >
              Delete card
            </ConfirmButton>
          </div>
        </div>
      </header>

      <section aria-label="Stamps" className="flex flex-col gap-2">
        <StampDots stamps={card.stamps} required={card.stamps_required} />
        <p className="tabular-nums">
          {card.stamps} of {card.stamps_required} stamps
        </p>
        <p className="text-sm text-muted-foreground">A full card earns {card.reward}</p>
      </section>

      {card.rewards.length > 0 && (
        <PageSection title="Rewards to give">
          <ul className="flex flex-col gap-1">
            {card.rewards.map((reward) => (
              <li key={reward.id}>{reward.title}</li>
            ))}
          </ul>
        </PageSection>
      )}

      <PageSection title="History" description={card.events.length === 20 ? "The last 20 things done to the card" : undefined}>
        {card.events.length === 0 ? (
          <p className="text-sm text-muted-foreground">Nothing yet</p>
        ) : (
          <ul aria-label="History" className="-mt-3">
            {card.events.map((event, i) => (
              <li key={event.id}>
                {i > 0 && <Separator />}
                <div className="flex flex-col gap-0.5 py-3 sm:flex-row sm:items-baseline sm:justify-between sm:gap-4">
                  <p className={cn("min-w-0", event.undone_at && "text-muted-foreground")}>
                    {eventText(event)}
                    {event.undone_at && ", undone"}
                  </p>
                  <p className="shrink-0 text-sm text-muted-foreground tabular-nums">
                    {who(event)}, {formatWhen(event.created_at, program.timezone)}
                  </p>
                </div>
              </li>
            ))}
          </ul>
        )}
      </PageSection>
    </div>
  );
}
