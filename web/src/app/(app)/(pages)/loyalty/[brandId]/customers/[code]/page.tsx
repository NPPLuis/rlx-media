import { Suspense } from "react";
import Link from "next/link";
import { notFound, redirect } from "next/navigation";

import { deleteCard } from "@/app/loyalty/actions";
import { ConfirmButton } from "@/components/brands/confirm-button";
import { GiftIcon } from "@/components/icons";
import { StampDots } from "@/components/loyalty/stamp-dots";
import { PageHeader } from "@/components/shell/page-header";
import { HeaderPlaceholder, ListPlaceholder } from "@/components/shell/placeholders";
import { buttonVariants } from "@/components/ui/button";
import { List, ListGroup, ListItem, ListNote, ListRow } from "@/components/ui/list";
import { brandsRequest, type Collaborator } from "@/lib/brands/api";
import type { Page } from "@/lib/http";
import { loyaltyRequest } from "@/lib/loyalty/api";
import { eventText, formatWhen, type CardDetails, type CardEvent } from "@/lib/loyalty/cards";
import { writtenCode } from "@/lib/loyalty/codes";
import { getLoyalty } from "@/lib/loyalty/data";

export default function CustomerPage({ params }: PageProps<"/loyalty/[brandId]/customers/[code]">) {
  return (
    <Suspense
      fallback={
        <div className="flex max-w-180 flex-col gap-11">
          <HeaderPlaceholder />
          <ListPlaceholder title rows={4} />
        </div>
      }
    >
      <Customer params={params} />
    </Suspense>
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
    <div className="flex max-w-180 flex-col gap-11">
      <title>{`${card.first_name}, ${brand.name}, rlx media`}</title>
      <PageHeader
        title={card.first_name}
        description={
          <span className="tabular-nums">
            {writtenCode(card.code)}, since {formatWhen(card.created_at, program.timezone)}, {card.visits === 1 ? "1 visit" : `${card.visits} visits`}
          </span>
        }
        back={{ href: `/loyalty/${brand.id}/customers`, label: "Customers" }}
      />

      <section aria-label="Stamps" className="flex flex-col gap-5">
        <div className="flex flex-col gap-3">
          <StampDots stamps={card.stamps} required={card.stamps_required} />
          <p className="tabular-nums">
            {card.stamps} of {card.stamps_required} stamps. <span className="text-muted-foreground">A full card earns {card.reward}</span>
          </p>
        </div>
        <Link href={`/loyalty/${brand.id}/scan?card=${card.code}`} className={buttonVariants({ className: "w-fit" })}>
          Add stamps or give a reward
        </Link>
      </section>

      {card.rewards.length > 0 && (
        <ListGroup title="Rewards to give">
          <List>
            {card.rewards.map((reward) => (
              <ListRow key={reward.id} icon={GiftIcon} title={reward.title} />
            ))}
          </List>
        </ListGroup>
      )}

      <ListGroup title="History">
        {card.events.length === 0 ? (
          <p className="px-4 text-sm text-muted-foreground">Nothing yet</p>
        ) : (
          <List aria-label="History">
            {card.events.map((event) => (
              <ListRow
                key={event.id}
                title={
                  <span className={event.undone_at ? "text-muted-foreground" : undefined}>
                    {eventText(event)}
                    {event.undone_at && ", undone"}
                  </span>
                }
                detail={who(event)}
              >
                <span className="shrink-0 text-xs text-muted-foreground tabular-nums sm:text-sm">{formatWhen(event.created_at, program.timezone)}</span>
              </ListRow>
            ))}
          </List>
        )}
        {card.events.length === 20 && <ListNote>The last 20 things done to the card</ListNote>}
      </ListGroup>

      <ListGroup>
        <List>
          <ListItem>
            <ConfirmButton
              row
              title={`Delete ${card.first_name}'s card`}
              description="The card goes with its stamps and rewards, also from the customer's phone. This cannot be undone"
              confirm="Delete card"
              action={deleteCard.bind(null, brand.id, card.code)}
            >
              Delete card
            </ConfirmButton>
          </ListItem>
        </List>
      </ListGroup>
    </div>
  );
}
