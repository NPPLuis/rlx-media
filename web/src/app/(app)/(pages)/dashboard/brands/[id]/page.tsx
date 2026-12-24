import { Suspense } from "react";
import Link from "next/link";

import { BrandLogo } from "@/components/brands/brand-logo";
import { ColorsEditor } from "@/components/brands/colors-editor";
import { FontsEditor } from "@/components/brands/fonts-editor";
import { AppLinks, NewestFiles, PeopleList } from "@/components/brands/overview";
import { PageSection } from "@/components/brands/page-section";
import { buttonVariants } from "@/components/ui/button";
import { Skeleton } from "@/components/ui/skeleton";
import { brandsRequest, formatBytes, formatDate, roleNames, type Collaborator, type Resource } from "@/lib/brands/api";
import { getBrand } from "@/lib/brands/data";
import { firstParagraph } from "@/lib/brands/description";
import type { Page } from "@/lib/http";

export default function BrandOverviewPage({ params }: PageProps<"/dashboard/brands/[id]">) {
  return (
    <Suspense fallback={<Placeholder />}>
      <Overview params={params} />
    </Suspense>
  );
}

const count = (n: number, one: string, many: string) => `${n.toLocaleString("en-GB")} ${n === 1 ? one : many}`;

async function Overview({ params }: Pick<PageProps<"/dashboard/brands/[id]">, "params">) {
  const { id } = await params;
  const { brand, allowed, token } = await getBrand(id);
  const owner = brand.owner.name && brand.role !== "owner" ? `, owned by ${brand.owner.name}` : "";
  const base = `/dashboard/brands/${brand.id}`;
  const service = `/brands/${encodeURIComponent(brand.id)}`;
  // A glance at each. Their own pages say so when they cannot be loaded.
  const [files, people] = await Promise.all([
    brandsRequest<Page<Resource>>(`${service}/resources?sort=-created_at&per_page=4`, { token }),
    brandsRequest<Page<Collaborator>>(`${service}/collaborators?per_page=4`, { token }),
  ]);
  const about = firstParagraph(brand.description);

  return (
    <div className="flex flex-col gap-14 lg:gap-20">
      <header className="flex flex-col gap-5 sm:flex-row sm:items-center sm:gap-7">
        <BrandLogo brand={brand} size="xl" />
        <div className="min-w-0">
          <h1 className="text-3xl font-semibold text-balance break-words sm:text-4xl">{brand.name}</h1>
          {brand.short_description ? (
            <p className="mt-1 max-w-prose text-lg text-pretty text-muted-foreground">{brand.short_description}</p>
          ) : (
            allowed.edit && <p className="mt-1 text-sm text-muted-foreground">No short description yet. Add one in Settings</p>
          )}
          <p className="mt-2 text-xs text-muted-foreground">
            {roleNames[brand.role]}
            {owner}. Updated {formatDate(brand.updated_at)}
          </p>
        </div>
      </header>

      <ColorsEditor key={`colors-${brand.updated_at}`} brandId={brand.id} colors={brand.colors} editable={allowed.edit} />

      <PageSection title="Apps" description="Open the brand in an app. Its colors and fonts come with it">
        <AppLinks brandId={brand.id} colors={brand.colors} />
      </PageSection>

      <PageSection title="Description" action={<More href={`${base}/description`}>{about || !allowed.edit ? "Read all" : "Write it"}</More>}>
        {about ? (
          <p className="line-clamp-5 max-w-3xl text-xl text-pretty">{about}</p>
        ) : (
          <p className="text-sm text-muted-foreground">Not written yet</p>
        )}
      </PageSection>

      <PageSection
        title="Files"
        description={brand.resource_count === 0 ? undefined : `${count(brand.resource_count, "file", "files")}, ${formatBytes(brand.storage_bytes)}`}
        action={<More href={`${base}/files`}>See all</More>}
      >
        {files.ok && files.data.data.length > 0 ? (
          <NewestFiles brandId={brand.id} files={files.data.data} />
        ) : (
          <p className="text-sm text-muted-foreground">{brand.resource_count === 0 ? "No files yet" : "The newest files could not be shown right now"}</p>
        )}
      </PageSection>

      <div className="grid gap-14 lg:grid-cols-2 lg:gap-12">
        <PageSection title="People" description={count(brand.collaborator_count, "person", "people")} action={<More href={`${base}/people`}>See all</More>}>
          {people.ok ? <PeopleList people={people.data.data} /> : <p className="text-sm text-muted-foreground">They could not be shown right now</p>}
        </PageSection>
        <FontsEditor key={`fonts-${brand.updated_at}`} brandId={brand.id} fonts={brand.fonts} editable={allowed.edit} />
      </div>
    </div>
  );
}

function More({ href, children }: { href: string; children: string }) {
  return (
    <Link href={href} className={buttonVariants({ variant: "outline" })}>
      {children}
    </Link>
  );
}

function Placeholder() {
  return (
    <div className="flex flex-col gap-14 lg:gap-20" aria-hidden="true">
      <div className="flex flex-col gap-5 sm:flex-row sm:items-center sm:gap-7">
        <Skeleton className="size-28 shrink-0 rounded-3xl" />
        <div className="flex min-w-0 flex-col gap-3">
          <Skeleton className="h-10 w-64 max-w-full" />
          <Skeleton className="h-5 w-56 max-w-full rounded-sm" />
        </div>
      </div>
      <Skeleton className="h-72 w-full rounded-2xl" />
    </div>
  );
}
