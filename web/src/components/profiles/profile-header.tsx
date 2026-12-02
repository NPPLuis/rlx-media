import Link from "next/link";

import { formatDate } from "@/lib/brands/api";
import { count, listHref, showsDetails, type Profile, type Relation } from "@/lib/auth/profiles";

import { FollowControl } from "./follow-control";
import { PersonAvatar } from "./person-avatar";

/** Picture, name, bio, join date, the two counts and the follow control. */
export function ProfileHeader({ profile, rel }: { profile: Profile; rel: Relation }) {
  const details = showsDetails(profile);
  const followers = count(profile.followers_count, "follower", "followers");
  const following = `${profile.following_count.toLocaleString("en-GB")} following`;

  return (
    <section aria-labelledby="profile-name" className="flex flex-col gap-6">
      <div className="flex flex-col gap-6 sm:flex-row sm:items-start sm:justify-between">
        <div className="flex min-w-0 items-center gap-4">
          <PersonAvatar
            name={profile.name}
            url={profile.avatar_url}
            className="size-20 [&_[data-slot=avatar-fallback]]:text-2xl"
          />
          <div className="flex min-w-0 flex-col gap-1">
            <h1 id="profile-name" className="truncate text-2xl font-semibold tracking-tight">
              {profile.name}
            </h1>
            <p className="text-sm text-muted-foreground">
              {profile.is_private ? "Private profile" : "Public profile"}
              {details && profile.created_at && <>, joined {formatDate(profile.created_at)}</>}
            </p>
          </div>
        </div>
        <div className="sm:shrink-0">
          <FollowControl userId={profile.id} name={profile.name} rel={rel} />
        </div>
      </div>

      {details && profile.bio && <p className="max-w-prose text-pretty whitespace-pre-line">{profile.bio}</p>}

      <p className="flex gap-6 text-sm tabular-nums">
        {details ? (
          <>
            <Link href={listHref(profile.id, "followers")} className="hover:underline">
              {followers}
            </Link>
            <Link href={listHref(profile.id, "following")} className="hover:underline">
              {following}
            </Link>
          </>
        ) : (
          <>
            <span>{followers}</span>
            <span>{following}</span>
          </>
        )}
      </p>
    </section>
  );
}
