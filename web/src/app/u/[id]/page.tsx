import { Suspense } from "react";
import { notFound } from "next/navigation";

import { LockIcon } from "@/components/icons";
import { ListNav, People } from "@/components/profiles/people";
import { ProfileHeader } from "@/components/profiles/profile-header";
import { ListPlaceholder } from "@/components/shell/placeholders";
import { Skeleton } from "@/components/ui/skeleton";
import { authRequest } from "@/lib/auth/api";
import { availableLists, isUserId, pickList, pickPage, relation, type Profile, type Relation } from "@/lib/auth/profiles";
import { optionalAccount } from "@/lib/auth/session";

export default function ProfilePage({ params, searchParams }: PageProps<"/u/[id]">) {
  return (
    <Suspense fallback={<Placeholder />}>
      <Content params={params} searchParams={searchParams} />
    </Suspense>
  );
}

function one(value: string | string[] | undefined) {
  return Array.isArray(value) ? value[0] : value;
}

async function Content({ params, searchParams }: PageProps<"/u/[id]">) {
  const [{ id }, query] = await Promise.all([params, searchParams]);
  if (!isUserId(id)) notFound();

  const session = await optionalAccount();
  const result = await authRequest<Profile>(`/users/${encodeURIComponent(id)}`, { token: session?.token });
  if (!result.ok) {
    if (result.status === 404) notFound();
    throw new Error("The profile could not be loaded");
  }
  const profile = result.data;
  const rel = relation(profile, session?.account.id ?? null);
  const lists = availableLists(profile, rel);
  const list = pickList(one(query.list), lists);
  const page = pickPage(one(query.page));

  return (
    <div className="mx-auto flex w-full max-w-3xl flex-col gap-12">
      <title>{`${profile.name}, rlx media`}</title>
      <ProfileHeader profile={profile} rel={rel} />
      {list ? (
        <section aria-label="People" className="flex flex-col gap-4">
          <ListNav profile={profile} lists={lists} current={list} />
          <Suspense key={`${list}-${page}`} fallback={<ListPlaceholder picture rows={3} />}>
            <People profileId={profile.id} list={list} page={page} owner={rel === "owner"} token={session?.token} />
          </Suspense>
        </section>
      ) : (
        <PrivateNotice name={profile.name} rel={rel} />
      )}
    </div>
  );
}

/** What a viewer who may not see the details is told instead. */
function PrivateNotice({ name, rel }: { name: string; rel: Relation }) {
  const next =
    rel === "requested"
      ? `Your request is waiting for ${name} to accept it`
      : rel === "visitor"
        ? `Sign in and ask to follow ${name} to see their bio and the people they follow`
        : `Ask to follow ${name} to see their bio and the people they follow`;
  return (
    <section aria-labelledby="private-title" className="surface flex flex-col items-center gap-2 px-6 py-12 text-center">
      <LockIcon className="mb-2 size-8 text-muted-foreground" />
      <h2 id="private-title" className="text-lg font-semibold">
        This profile is private
      </h2>
      <p className="max-w-sm text-sm text-pretty text-muted-foreground">{next}</p>
    </section>
  );
}

function Placeholder() {
  return (
    <div className="mx-auto flex w-full max-w-3xl flex-col gap-12">
      <div aria-hidden="true" className="flex flex-col items-start gap-6 sm:flex-row sm:items-center sm:gap-8">
        <Skeleton className="size-28 rounded-full" />
        <div className="flex flex-col gap-3">
          <Skeleton className="h-10 w-64" />
          <Skeleton className="h-4 w-44 rounded-sm" />
        </div>
      </div>
      <ListPlaceholder picture rows={3} />
    </div>
  );
}
