import { Suspense, type ReactNode } from "react";
import Link from "next/link";

import { Skeleton } from "@/components/ui/skeleton";
import { customerWords, joinPath } from "@/lib/loyalty/customer";
import { getPublicProgram } from "@/lib/loyalty/customer-data";

export default function CardPrivacyPage({ params }: PageProps<"/join/[slug]/privacy">) {
  return (
    <main className="mx-auto w-full max-w-sm flex-1 px-6 py-8">
      <Suspense fallback={<Skeleton className="h-96 w-full" />}>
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
        <h1 className="text-2xl font-semibold tracking-tight text-balance">{data.title}</h1>
        <p className="mt-2 text-pretty text-muted-foreground">{data.intro(program.brand_name)}</p>
      </div>
      <ul className="flex list-disc flex-col gap-2 pl-5">
        {data.kept.map((item) => (
          <li key={item}>{item}</li>
        ))}
      </ul>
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
      <p>
        <Link href={joinPath(program.slug)} className="underline underline-offset-4">
          {back}
        </Link>
      </p>
    </div>
  );
}

function Part({ title, children }: { title: string; children: ReactNode }) {
  return (
    <section>
      <h2 className="font-medium">{title}</h2>
      <p className="mt-1 text-pretty break-words whitespace-pre-line text-muted-foreground">{children}</p>
    </section>
  );
}
