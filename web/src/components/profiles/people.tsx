import Link from "next/link";

import { acceptFollowRequest, declineFollowRequest, removeFollower } from "@/app/u/actions";
import { LinkTabs } from "@/components/ui/link-tabs";
import { List, ListRow } from "@/components/ui/list";
import { Pagination } from "@/components/ui/pagination";
import { authRequest } from "@/lib/auth/api";
import { listHref, listPath, profilePath, type PeopleList, type Person, type Profile } from "@/lib/auth/profiles";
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

/** The lists the viewer may open, with how many people are in each. */
export function ListNav({ profile, lists, current }: { profile: Pick<Profile, "id" | "followers_count" | "following_count">; lists: PeopleList[]; current: PeopleList }) {
  const counts: Partial<Record<PeopleList, number>> = { followers: profile.followers_count, following: profile.following_count };
  return (
    <LinkTabs
      label="People"
      className="sm:-ml-3"
      links={lists.map((list) => ({ href: listHref(profile.id, list), label: names[list], count: counts[list], current: list === current }))}
    />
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

  if (meta.total === 0) {
    return <p className="px-1 text-sm text-muted-foreground">{empty[list]}</p>;
  }

  return (
    <div className="flex flex-col gap-8">
      <List>
        {people.map((person) => (
          <ListRow
            key={person.id}
            picture={<PersonAvatar name={person.name} url={person.avatar_url} />}
            title={
              <Link href={profilePath(person.id)} className="hover:underline">
                {person.name}
              </Link>
            }
            detail={
              <span className="tabular-nums">
                {since[list]} {formatDate(person.since)}
              </span>
            }
          >
            {owner && list === "followers" && (
              <ActionButton action={removeFollower.bind(null, person.id)} variant="ghost" size="sm" label={`Remove ${person.name} from your followers`}>
                Remove
              </ActionButton>
            )}
            {owner && list === "requests" && (
              <>
                <ActionButton action={declineFollowRequest.bind(null, person.id)} variant="ghost" size="sm" label={`Decline ${person.name}`}>
                  Decline
                </ActionButton>
                <ActionButton action={acceptFollowRequest.bind(null, person.id)} size="sm" label={`Accept ${person.name}`}>
                  Accept
                </ActionButton>
              </>
            )}
          </ListRow>
        ))}
      </List>
      <Pagination label={`${names[list]} pages`} page={page} pages={Math.ceil(meta.total / meta.per_page)} href={(n) => listHref(profileId, list, n)} />
    </div>
  );
}
