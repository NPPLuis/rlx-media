import { Suspense } from "react";
import { headers } from "next/headers";
import Link from "next/link";
import { notFound } from "next/navigation";

import { addToGoogle, removeCard } from "@/app/join/actions";
import { CustomerWebCard } from "@/components/loyalty/customer/customer-card";
import { CardDetails } from "@/components/loyalty/customer/details";
import { KeepFresh } from "@/components/loyalty/customer/keep-fresh";
import { RemoveCard } from "@/components/loyalty/customer/remove-card";
import { WalletButtons } from "@/components/loyalty/customer/wallet-buttons";
import { Skeleton } from "@/components/ui/skeleton";
import { appleBadge } from "@/lib/loyalty/apple-badge";
import { cardPath, cardVersion, customerWords, joinPath } from "@/lib/loyalty/customer";
import { findCustomerCard } from "@/lib/loyalty/customer-data";
import { walletsFor } from "@/lib/loyalty/wallets";

export default function CardPage({ params }: PageProps<"/card/[token]">) {
  return (
    <main className="mx-auto w-full max-w-sm flex-1 px-6 py-8">
      <Suspense fallback={<Skeleton className="h-[32rem] w-full rounded-3xl" />}>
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
    <div lang={program.locale} className="flex flex-col gap-8">
      <title>{`${program.name}, ${program.brand_name}`}</title>
      <KeepFresh address={`${cardPath(token)}/version`} version={cardVersion(card)} />
      <h1 className="sr-only">
        {program.name}, {card.first_name}
      </h1>
      <div aria-live="polite">
        <CustomerWebCard program={program} card={card} />
      </div>
      <p className="text-center text-sm text-pretty text-muted-foreground">{program.status === "active" ? words.show : words.pausedCard}</p>
      {(wallets.google || badge) && (
        <WalletButtons
          locale={program.locale}
          google={wallets.google ? addToGoogle.bind(null, token, program.locale) : null}
          apple={badge ? { badge, card: `${cardPath(token)}/apple` } : null}
        />
      )}
      {card.rewards.length > 0 && (
        <section>
          <h2 className="font-medium">{program.texts.rewards_label}</h2>
          <p className="text-sm text-muted-foreground">{words.toUse}</p>
          <ul className="mt-2 flex flex-col gap-1">
            {card.rewards.map((reward) => (
              <li key={reward.id}>{reward.title}</li>
            ))}
          </ul>
        </section>
      )}
      <CardDetails program={program} />
      <div className="flex flex-col items-center gap-2 text-sm">
        <Link href={`${joinPath(program.slug)}/privacy`} className="underline underline-offset-4">
          {words.privacy}
        </Link>
        <RemoveCard locale={program.locale} action={removeCard.bind(null, token, program.slug, program.locale)} />
      </div>
    </div>
  );
}
