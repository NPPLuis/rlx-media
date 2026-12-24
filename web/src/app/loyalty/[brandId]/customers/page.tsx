import { Suspense } from "react";
import Link from "next/link";
import { redirect } from "next/navigation";
import { ChevronRightIcon } from "lucide-react";

import { Shell } from "@/components/dashboard/shell";
import { CustomerFilters } from "@/components/loyalty/customer-filters";
import { Trail } from "@/components/loyalty/trail";
import { buttonVariants } from "@/components/ui/button";
import { Separator } from "@/components/ui/separator";
import { Skeleton } from "@/components/ui/skeleton";
import type { Page } from "@/lib/http";
import { loyaltyRequest } from "@/lib/loyalty/api";
import { cardsHref, cardsPath, formatWhen, parseCardQuery, type CardQuery, type CardRow } from "@/lib/loyalty/cards";
import { writtenCode } from "@/lib/loyalty/codes";
import { getLoyalty } from "@/lib/loyalty/data";

export default function CustomersPage({ params, searchParams }: PageProps<"/loyalty/[brandId]/customers">) {
  return (
    <Shell>
      <Suspense fallback={<Skeleton className="h-64 w-full" />}>
        <Customers params={params} searchParams={searchParams} />
      </Suspense>
    </Shell>
  );
}

const one = (value: string | string[] | undefined) => (Array.isArray(value) ? value[0] : value);

async function Customers({ params, searchParams }: Pick<PageProps<"/loyalty/[brandId]/customers">, "params" | "searchParams">) {
  const { brandId } = await params;
  const { q, sort, page } = await searchParams;
  const { brand, token, allowed, program } = await getLoyalty(brandId);
  if (!allowed.edit || !program || program.status === "draft") redirect(`/loyalty/${brand.id}`);

  const query = parseCardQuery({ q: one(q), sort: one(sort), page: one(page) });
  const result = await loyaltyRequest<Page<CardRow>>(cardsPath(brand.id, query), { token });
  if (!result.ok) throw new Error("The customers could not be loaded");
  const { data: cards, meta } = result.data;
  const pages = Math.max(1, Math.ceil(meta.total / meta.per_page));

  return (
    <div className="flex flex-col gap-8">
      <title>{`Customers, ${brand.name}, rlx media`}</title>
      <Trail brand={brand} page="Customers" />
      <h1 className="text-2xl font-semibold tracking-tight">
        Customers
        <span className="ml-2 text-base font-normal text-muted-foreground tabular-nums">{meta.total.toLocaleString("en-GB")}</span>
      </h1>
      {/* The key resets the search box when the address changes, for example on back. */}
      <CustomerFilters key={`${query.q}|${query.sort}`} brandId={brand.id} query={query} />

      {cards.length === 0 ? (
        <p className="py-3 text-sm text-muted-foreground">
          {query.q ? "No customers match this search" : query.page > 1 ? "No customers on this page" : "Nobody has the card yet. Customers get it from its poster"}
        </p>
      ) : (
        <ul aria-label="Customers">
          {cards.map((card, i) => (
            <li key={card.code}>
              {i > 0 && <Separator />}
              <Link
                href={`/loyalty/${brand.id}/customers/${card.code}`}
                className="-mx-3 flex items-center gap-4 rounded-lg px-3 py-3 transition-colors outline-none hover:bg-muted/50 focus-visible:ring-3 focus-visible:ring-ring/50"
              >
                <span className="flex min-w-0 flex-1 flex-col gap-0.5 sm:flex-row sm:items-center sm:gap-4">
                  <span className="flex min-w-0 flex-1 items-baseline gap-2">
                    <span className="truncate font-medium">{card.first_name}</span>
                    <span className="shrink-0 font-mono text-xs text-muted-foreground">{writtenCode(card.code)}</span>
                  </span>
                  <span className="text-sm text-muted-foreground tabular-nums sm:w-56">
                    {card.stamps} of {card.stamps_required} stamps
                    {card.unused_rewards > 0 && (
                      <span className="text-foreground">, {card.unused_rewards === 1 ? "1 reward" : `${card.unused_rewards} rewards`}</span>
                    )}
                  </span>
                  <span className="text-sm text-muted-foreground tabular-nums sm:w-40 sm:text-right">{formatWhen(card.updated_at, program.timezone)}</span>
                </span>
                <ChevronRightIcon aria-hidden="true" className="size-4 shrink-0 text-muted-foreground" />
              </Link>
            </li>
          ))}
        </ul>
      )}

      {pages > 1 && <Pagination brandId={brand.id} query={query} pages={pages} />}
    </div>
  );
}

function Pagination({ brandId, query, pages }: { brandId: string; query: CardQuery; pages: number }) {
  return (
    <nav aria-label="Customer pages" className="flex items-center justify-center gap-4 text-sm">
      {query.page > 1 && (
        <Link href={cardsHref(brandId, { ...query, page: query.page - 1 })} className={buttonVariants({ variant: "outline" })}>
          Previous
        </Link>
      )}
      <span className="text-muted-foreground tabular-nums">
        Page {query.page} of {pages}
      </span>
      {query.page < pages && (
        <Link href={cardsHref(brandId, { ...query, page: query.page + 1 })} className={buttonVariants({ variant: "outline" })}>
          Next
        </Link>
      )}
    </nav>
  );
}
