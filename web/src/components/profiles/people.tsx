import Link from "next/link";

import { acceptFollowRequest, declineFollowRequest, removeFollower } from "@/app/u/actions";
import { buttonVariants } from "@/components/ui/button";
import { Separator } from "@/components/ui/separator";
import { authRequest } from "@/lib/auth/api";
import { listHref, listPath, profilePath, type PeopleList, type Person } from "@/lib/auth/profiles";
import { formatDate } from "@/lib/brands/api";
import type { Page } from "@/lib/http";

import { ActionButton } from "./action-button";
import { PersonAvatar } from "./person-avatar";

const names: Record<PeopleList, string> = { followers: "Followers", following: "Following", requests: "Requests" };

const empty: Record<PeopleList, string> = {
  followers: "No followers yet",
  following: "Not following anyone yet",
  requests: "No follow requests waiting",
};

const since: Record<PeopleList, string> = {
  followers: "Following since",
  following: "Followed since",
  requests: "Asked on",
};

/** Links between the lists the viewer may open. */
export function ListNav({ profileId, lists, current }: { profileId: string; lists: PeopleList[]; current: PeopleList }) {
  return (
    <nav aria-label="People" className="flex gap-6 text-sm">
      {lists.map((list) => (
        <Link
          key={list}
          href={listHref(profileId, list)}
          aria-current={list === current ? "page" : undefined}
          className={
            list === current
              ? "font-medium text-foreground"
              : "text-muted-foreground transition-colors hover:text-foreground"
          }
        >
          {names[list]}
        </Link>
      ))}
    </nav>
  );
}

/**
 * One page of a list. On their own profile the owner can remove followers and
 * answer requests.
 */
export async function People({
  profileId,
  list,
  page,
  owner,
  token,
}: {
  profileId: string;
  list: PeopleList;
  page: number;
  owner: boolean;
  token?: string;
}) {
  const result = await authRequest<Page<Person>>(listPath(profileId, list, page), { token });
  if (!result.ok) throw new Error("The list could not be loaded");
  const { data: people, meta } = result.data;
  const pages = Math.max(1, Math.ceil(meta.total / meta.per_page));

  if (meta.total === 0) {
    return <p className="py-3 text-sm text-muted-foreground">{empty[list]}</p>;
  }

  return (
    <div className="flex flex-col gap-6">
      <ul>
        {people.map((person, i) => (
          <li key={person.id}>
            {i > 0 && <Separator />}
            <div className="flex items-center gap-3 py-3">
              <PersonAvatar name={person.name} url={person.avatar_url} />
              <div className="min-w-0 flex-1">
                <Link href={profilePath(person.id)} className="block truncate text-sm font-medium hover:underline">
                  {person.name}
                </Link>
                <p className="truncate text-xs text-muted-foreground">
                  {since[list]} {formatDate(person.since)}
                </p>
              </div>
              {owner && list === "followers" && (
                <ActionButton
                  action={removeFollower.bind(null, person.id)}
                  variant="ghost"
                  size="sm"
                  label={`Remove ${person.name} from your followers`}
                >
                  Remove
                </ActionButton>
              )}
              {owner && list === "requests" && (
                <div className="flex items-start gap-2">
                  <ActionButton
                    action={declineFollowRequest.bind(null, person.id)}
                    variant="ghost"
                    size="sm"
                    label={`Decline ${person.name}`}
                  >
                    Decline
                  </ActionButton>
                  <ActionButton action={acceptFollowRequest.bind(null, person.id)} size="sm" label={`Accept ${person.name}`}>
                    Accept
                  </ActionButton>
                </div>
              )}
            </div>
          </li>
        ))}
      </ul>
      {pages > 1 && (
        <nav aria-label={`${names[list]} pages`} className="flex items-center justify-center gap-4 text-sm">
          {page > 1 && (
            <Link href={listHref(profileId, list, page - 1)} className={buttonVariants({ variant: "outline" })}>
              Previous
            </Link>
          )}
          <span className="text-muted-foreground tabular-nums">
            Page {page} of {pages}
          </span>
          {page < pages && (
            <Link href={listHref(profileId, list, page + 1)} className={buttonVariants({ variant: "outline" })}>
              Next
            </Link>
          )}
        </nav>
      )}
    </div>
  );
}
