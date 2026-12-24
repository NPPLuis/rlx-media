import { Suspense } from "react";
import Link from "next/link";

import { setStatus } from "@/app/loyalty/actions";
import { Shell } from "@/components/dashboard/shell";
import { Poster } from "@/components/loyalty/poster";
import { StatusButton } from "@/components/loyalty/status-button";
import { Trail } from "@/components/loyalty/trail";
import { WalletStatus } from "@/components/loyalty/wallet-status";
import { BAND_RATIO, WebCard } from "@/components/loyalty/web-card";
import { PageSection } from "@/components/brands/page-section";
import { buttonVariants } from "@/components/ui/button";
import { Empty, EmptyContent, EmptyDescription, EmptyHeader, EmptyTitle } from "@/components/ui/empty";
import { Skeleton } from "@/components/ui/skeleton";
import type { LoyaltyStats } from "@/lib/loyalty/api";
import { appleBadge } from "@/lib/loyalty/apple-badge";
import { cardWords } from "@/lib/loyalty/card";
import { getLoyalty } from "@/lib/loyalty/data";
import { toCard, type Program, type ProgramStatus } from "@/lib/loyalty/program";

const states: Record<ProgramStatus, { label: string; description: string }> = {
  draft: { label: "Draft", description: "Only the people who work on the brand can see it" },
  active: { label: "Active", description: "Customers can get the card and collect stamps" },
  paused: { label: "Paused", description: "Nobody gets new cards or stamps. Rewards already earned can still be given" },
};

export default function LoyaltyPage({ params }: PageProps<"/loyalty/[brandId]">) {
  return (
    <Shell>
      <Suspense fallback={<Skeleton className="h-64 w-full" />}>
        <Loyalty params={params} />
      </Suspense>
    </Shell>
  );
}

async function Loyalty({ params }: Pick<PageProps<"/loyalty/[brandId]">, "params">) {
  const { brandId } = await params;
  const { brand, allowed, program, stats, wallets, known } = await getLoyalty(brandId);
  const title = <title>{`Loyalty, ${brand.name}, rlx media`}</title>;

  if (!program) {
    return (
      <div className="flex flex-col gap-10">
        {title}
        <Trail brand={brand} />
        <Empty className="py-20">
          <EmptyHeader>
            <EmptyTitle>{known ? "No loyalty card yet" : "This brand is not ready for a loyalty card yet"}</EmptyTitle>
            <EmptyDescription>
              {!known
                ? "A new brand takes a moment. One made before there were loyalty cards gets here with its next change, such as a new short description"
                : allowed.edit
                  ? "Customers collect stamps on it and get a reward when it is full. It starts in the brand's colors and with its logo"
                  : "Editors of the brand can make one"}
            </EmptyDescription>
          </EmptyHeader>
          {allowed.edit && (
            <EmptyContent>
              {known ? (
                <Link href={`/loyalty/${brand.id}/edit`} className={buttonVariants()}>
                  Create a card
                </Link>
              ) : (
                <Link href={`/dashboard/brands/${brand.id}`} className={buttonVariants({ variant: "outline" })}>
                  Open the brand
                </Link>
              )}
            </EmptyContent>
          )}
        </Empty>
      </div>
    );
  }

  const state = states[program.status];
  const brandName = program.display_name ?? brand.name;
  return (
    <div className="flex flex-col gap-10">
      {title}
      <header className="flex flex-col gap-6">
        <Trail brand={brand} />
        <div className="flex flex-col gap-4 sm:flex-row sm:items-center sm:justify-between">
          <div>
            <h1 className="text-2xl font-semibold tracking-tight">{program.name}</h1>
            <p className="mt-1 text-sm text-muted-foreground">
              <span className="text-foreground">{state.label}.</span> {state.description}
            </p>
          </div>
          {allowed.edit && (
            <div className="flex flex-wrap gap-2">
              {program.status !== "draft" && (
                <>
                  <Link href={`/loyalty/${brand.id}/scan`} className={buttonVariants()}>
                    Scan a card
                  </Link>
                  <Link href={`/loyalty/${brand.id}/customers`} className={buttonVariants({ variant: "outline" })}>
                    Customers
                  </Link>
                </>
              )}
              {program.status !== "draft" && allowed.manage && (
                <Link href={`/loyalty/${brand.id}/team`} className={buttonVariants({ variant: "outline" })}>
                  Team phones
                </Link>
              )}
              <Link href={`/loyalty/${brand.id}/edit`} className={buttonVariants({ variant: "outline" })}>
                Edit card
              </Link>
              <StatusButton key={program.status} status={program.status} action={setStatus.bind(null, brand.id, program.version)} />
            </div>
          )}
        </div>
      </header>

      <div className="grid gap-x-16 gap-y-14 md:grid-cols-[300px_minmax(0,1fr)]">
        <Example brandId={brand.id} brandName={brandName} program={program} />
        <div className="flex min-w-0 flex-col gap-14">
          {program.status !== "draft" && <Stats stats={stats} />}
          {allowed.edit && program.status !== "draft" && (
            <PageSection title="Poster" description="Customers scan it to get a card">
              <Poster
                card={toCard(program)}
                brandName={brandName}
                logo={program.images.logo ? `/dashboard/loyalty/${brand.id}/images/logo?v=${program.version}` : null}
                address={program.join_url}
              />
            </PageSection>
          )}
          {allowed.edit && program.status !== "draft" && wallets && (
            <PageSection title="Wallets" description="Customers can keep the card in their phone's wallet, where it follows every change">
              <WalletStatus name="Google Wallet" state={wallets.google} />
              <WalletStatus
                name="Apple Wallet"
                state={wallets.apple}
                missing={appleBadge(program.locale) ? undefined : "Customers do not see it yet: Apple's badge is not in the web app. Its README says where to get it"}
              />
            </PageSection>
          )}
          {program.status === "draft" && (
            <PageSection title="Not available yet">
              <p className="text-pretty text-muted-foreground">
                {allowed.edit
                  ? "Look the card over, change what you like and activate it when it is ready. Its poster and the address where customers get it are here from then on"
                  : "Its editors can make it available to customers"}
              </p>
            </PageSection>
          )}
        </div>
      </div>
    </div>
  );
}

/** The card with some of its stamps, as its web page shows it. */
function Example({ brandId, brandName, program }: { brandId: string; brandName: string; program: Program }) {
  const card = toCard(program);
  const stamps = Math.ceil(card.stampsRequired / 2);
  const picture = (name: string) => `/dashboard/loyalty/${brandId}/pictures/${name}?v=${program.design_version}`;
  return (
    <figure className="w-full max-w-[300px] justify-self-center">
      <WebCard
        colors={card.style.colors}
        brand={brandName}
        name={card.name}
        /* eslint-disable @next/next/no-img-element -- the service draws these at the size they are shown */
        logo={<img src={picture("wide-logo.png")} alt="" className="h-10 w-auto max-w-28 shrink-0 object-contain object-left" />}
        band={<img src={picture(`strip-${stamps}-of-${card.stampsRequired}.png`)} alt="" className="w-full" style={{ aspectRatio: BAND_RATIO }} />}
        /* eslint-enable @next/next/no-img-element */
        words={cardWords(card, stamps, [])}
      />
      <figcaption className="mt-3 text-center text-sm text-muted-foreground">
        With {stamps} of {card.stampsRequired} stamps
      </figcaption>
    </figure>
  );
}

function Stats({ stats }: { stats: LoyaltyStats }) {
  const numbers = [
    { label: stats.cards === 1 ? "Customer" : "Customers", value: stats.cards },
    { label: "Stamps", value: stats.stamps },
    { label: "Rewards earned", value: stats.rewards_earned },
    { label: "Rewards given", value: stats.rewards_claimed },
  ];
  return (
    <dl className="grid grid-cols-2 gap-x-6 gap-y-8 sm:grid-cols-4">
      {numbers.map(({ label, value }) => (
        <div key={label} className="flex flex-col-reverse gap-1">
          <dt className="text-sm text-muted-foreground">{label}</dt>
          <dd className="text-3xl font-semibold tracking-tight tabular-nums">{value.toLocaleString("en-GB")}</dd>
        </div>
      ))}
    </dl>
  );
}
