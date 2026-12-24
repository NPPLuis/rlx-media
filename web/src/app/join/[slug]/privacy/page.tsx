import { Suspense, type ReactNode } from "react";
import Link from "next/link";

import { ChevronLeftIcon } from "@/components/icons";
import { List, ListItem, ListTitle } from "@/components/ui/list";
import { Skeleton } from "@/components/ui/skeleton";
import { customerWords, joinPath } from "@/lib/loyalty/customer";
import { getPublicProgram } from "@/lib/loyalty/customer-data";

export default function CardPrivacyPage({ params }: PageProps<"/join/[slug]/privacy">) {
  return (
    <main className="mx-auto w-full max-w-md flex-1 px-4 pt-[max(1rem,env(safe-area-inset-top))] pb-12 sm:pt-12">
      <Suspense fallback={<Skeleton aria-hidden="true" className="mt-12 h-96 w-full rounded-2xl" />}>
        <Privacy params={params} />
      </Suspense>
    </main>
  );
}

/** What the software keeps about a customer, in plain words. Who answers for it is for the brand to fill in. */
async function Privacy({ params }: Pick<PageProps<"/join/[slug]/privacy">, "params">) {
  const { slug } = await params;
  const program = await getPublicProgram(slug);
  const { data, back } = customerWords[program.locale];
  return (
    <div lang={program.locale} className="flex flex-col gap-8">
      <title>{`${data.title}, ${program.brand_name}`}</title>
      <div>
        <Link href={joinPath(program.slug)} className="-ml-1.5 flex min-h-11 w-fit items-center gap-1 text-link">
          <ChevronLeftIcon />
          {back}
        </Link>
        <h1 className="mt-1 text-3xl font-semibold text-balance">{data.title}</h1>
        <p className="mt-2 text-pretty text-muted-foreground">{data.intro(program.brand_name)}</p>
      </div>
      <List>
        {data.kept.map((item) => (
          <ListItem key={item}>
            <p className="px-4 py-3 text-sm text-pretty">{item}</p>
          </ListItem>
        ))}
      </List>
      <Part title={data.seen}>
        {data.seenText(program.brand_name)}
        {program.wallets.google && `. ${data.google}`}
        {program.wallets.apple && `. ${data.apple}`}
      </Part>
      <Part title={data.long}>
        {data.longText}. {data.cookie}
      </Part>
      <Part title={data.remove}>{data.removeText}</Part>
      <Part title={data.operator}>{program.texts.operator || data.noOperator(program.brand_name)}</Part>
    </div>
  );
}

function Part({ title, children }: { title: string; children: ReactNode }) {
  return (
    <section>
      <ListTitle>{title}</ListTitle>
      <p className="surface px-4 py-3.5 text-sm text-pretty break-words whitespace-pre-line">{children}</p>
    </section>
  );
}
