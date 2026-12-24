import { Suspense } from "react";
import { headers } from "next/headers";
import { notFound } from "next/navigation";

import { addToGoogle, removeCard } from "@/app/join/actions";
import { GiftIcon } from "@/components/icons";
import { CustomerWebCard } from "@/components/loyalty/customer/customer-card";
import { CardDetails } from "@/components/loyalty/customer/details";
import { KeepFresh } from "@/components/loyalty/customer/keep-fresh";
import { RemoveCard } from "@/components/loyalty/customer/remove-card";
import { WalletButtons } from "@/components/loyalty/customer/wallet-buttons";
import { List, ListItem, ListRow, ListTitle } from "@/components/ui/list";
import { Skeleton } from "@/components/ui/skeleton";
import { appleBadge } from "@/lib/loyalty/apple-badge";
import { cardPath, cardVersion, customerWords, joinPath } from "@/lib/loyalty/customer";
import { findCustomerCard } from "@/lib/loyalty/customer-data";
import { walletsFor } from "@/lib/loyalty/wallets";

export default function CardPage({ params }: PageProps<"/card/[token]">) {
  return (
    <main className="mx-auto w-full max-w-md flex-1 px-4 pt-[max(1rem,env(safe-area-inset-top))] pb-12 sm:pt-12">
      <Suspense fallback={<Skeleton className="h-[34rem] w-full rounded-3xl" />}>
        <Card params={params} />
      </Suspense>
    </main>
  );
}

async function Card({ params }: Pick<PageProps<"/card/[token]">, "params">) {
  const { token } = await params;
  const card = await findCustomerCard(token);
  if (!card) notFound();
  const { program } = card;
  const words = customerWords[program.locale];
  const wallets = walletsFor((await headers()).get("user-agent"), program.wallets);
  const badge = wallets.apple ? appleBadge(program.locale) : null;
  return (
    <div lang={program.locale} className="flex flex-col gap-7">
      <title>{`${program.name}, ${program.brand_name}`}</title>
      <KeepFresh address={`${cardPath(token)}/version`} version={cardVersion(card)} />
      <h1 className="sr-only">
        {program.name}, {card.first_name}
      </h1>
      <div>
        <div aria-live="polite" className="drop-shadow-object">
          <CustomerWebCard program={program} card={card} />
        </div>
        <p className="mt-5 text-center text-sm text-pretty text-muted-foreground">{program.status === "active" ? words.show : words.pausedCard}</p>
      </div>
      {(wallets.google || badge) && (
        <WalletButtons
          locale={program.locale}
          google={wallets.google ? addToGoogle.bind(null, token, program.locale) : null}
          apple={badge ? { badge, card: `${cardPath(token)}/apple` } : null}
        />
      )}
      {card.rewards.length > 0 && (
        <section>
          <ListTitle>
            {program.texts.rewards_label}. {words.toUse}
          </ListTitle>
          <List>
            {card.rewards.map((reward) => (
              <ListRow key={reward.id} icon={GiftIcon} title={reward.title} />
            ))}
          </List>
        </section>
      )}
      <CardDetails program={program} />
      <List>
        <ListRow href={`${joinPath(program.slug)}/privacy`} title={words.privacy} />
        <ListItem>
          <RemoveCard locale={program.locale} action={removeCard.bind(null, token, program.slug, program.locale)} />
        </ListItem>
      </List>
    </div>
  );
}
