import { Suspense } from "react";
import Link from "next/link";
import { redirect } from "next/navigation";

import { ChevronRightIcon, SearchIcon, UsersIcon } from "@/components/icons";
import { CustomerFilters } from "@/components/loyalty/customer-filters";
import { StampDots } from "@/components/loyalty/stamp-dots";
import { PageHeader } from "@/components/shell/page-header";
import { HeaderPlaceholder, ListPlaceholder } from "@/components/shell/placeholders";
import { Empty, EmptyDescription, EmptyHeader, EmptyMedia, EmptyTitle } from "@/components/ui/empty";
import { List, ListItem } from "@/components/ui/list";
import { Pagination } from "@/components/ui/pagination";
import { Skeleton } from "@/components/ui/skeleton";
import type { Page } from "@/lib/http";
import { loyaltyRequest } from "@/lib/loyalty/api";
import { cardsHref, cardsPath, formatWhen, parseCardQuery, type CardRow } from "@/lib/loyalty/cards";
import { writtenCode } from "@/lib/loyalty/codes";
import { getLoyalty } from "@/lib/loyalty/data";

export default function CustomersPage({ params, searchParams }: PageProps<"/loyalty/[brandId]/customers">) {
  return (
    <Suspense
      fallback={
        <div className="flex flex-col gap-8">
          <HeaderPlaceholder />
          <Skeleton aria-hidden="true" className="h-9 w-full pointer-coarse:h-11" />
          <ListPlaceholder rows={6} />
        </div>
      }
    >
      <Customers params={params} searchParams={searchParams} />
    </Suspense>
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

  return (
    <div className="flex flex-col gap-8">
      <title>{`Customers, ${brand.name}, rlx media`}</title>
      <PageHeader title="Customers" count={meta.total} back={{ href: `/loyalty/${brand.id}`, label: program.name }} />
      {/* The key resets the search box when the address changes, for example on back. */}
      <CustomerFilters key={`${query.q}|${query.sort}`} brandId={brand.id} query={query} />

      {cards.length === 0 ? (
        <Empty className="py-16">
          <EmptyHeader>
            <EmptyMedia>{query.q ? <SearchIcon /> : <UsersIcon />}</EmptyMedia>
            <EmptyTitle>{query.q ? "No customers match" : query.page > 1 ? "No customers on this page" : "Nobody has the card yet"}</EmptyTitle>
            <EmptyDescription>{query.q ? "Try another name, or the code on the customer's card" : "Customers get it from its poster"}</EmptyDescription>
          </EmptyHeader>
        </Empty>
      ) : (
        <List aria-label="Customers">
          {cards.map((card) => (
            <ListItem key={card.code}>
              <Link
                href={`/loyalty/${brand.id}/customers/${card.code}`}
                className="flex items-center gap-4 px-4 py-3 transition-colors hover:bg-muted focus-visible:outline-offset-[-2px] active:bg-muted"
              >
                <span className="flex min-w-0 flex-1 flex-col">
                  <span className="truncate text-sm">{card.first_name}</span>
                  <span className="text-xs text-muted-foreground tabular-nums">
                    <span className="whitespace-nowrap">{writtenCode(card.code)}</span>
                    {/* On a phone the last use goes here, in place of the column that has no room. */}
                    <span className="block sm:hidden">{formatWhen(card.updated_at, program.timezone)}</span>
                  </span>
                </span>
                <span className="flex shrink-0 flex-col items-end gap-1.5 sm:w-48 sm:items-start">
                  <StampDots small stamps={card.stamps} required={card.stamps_required} />
                  <span className="text-xs text-muted-foreground tabular-nums">
                    {card.stamps} of {card.stamps_required} stamps
                    {card.unused_rewards > 0 && (
                      <span className="text-link max-sm:block max-sm:text-right">
                        <span className="max-sm:sr-only">, </span>
                        {card.unused_rewards === 1 ? "1 reward" : `${card.unused_rewards} rewards`}
                      </span>
                    )}
                  </span>
                </span>
                <span className="hidden w-40 shrink-0 text-right text-sm text-muted-foreground tabular-nums sm:block">{formatWhen(card.updated_at, program.timezone)}</span>
                <ChevronRightIcon className="-mr-1 text-muted-foreground" />
              </Link>
            </ListItem>
          ))}
        </List>
      )}

      <Pagination label="Customer pages" page={query.page} pages={Math.ceil(meta.total / meta.per_page)} href={(page) => cardsHref(brand.id, { ...query, page })} />
    </div>
  );
}
