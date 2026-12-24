import { formatDate } from "@/lib/brands/api";
import { count, showsDetails, type Profile, type Relation } from "@/lib/auth/profiles";

import { FollowControl } from "./follow-control";
import { PersonAvatar } from "./person-avatar";

/** Picture, name, bio, join date and the follow control. The counts are here only when the lists of people are not. */
export function ProfileHeader({ profile, rel }: { profile: Profile; rel: Relation }) {
  const details = showsDetails(profile);
  const followers = count(profile.followers_count, "follower", "followers");
  const following = `${profile.following_count.toLocaleString("en-GB")} following`;

  return (
    <section aria-labelledby="profile-name" className="flex flex-col items-start gap-6 sm:flex-row sm:items-center sm:gap-8">
      <PersonAvatar name={profile.name} url={profile.avatar_url} className="size-28 [&_[data-slot=avatar-fallback]]:text-3xl" />
      <div className="flex max-w-full min-w-0 flex-1 flex-col gap-2">
        <h1 id="profile-name" className="text-3xl font-semibold text-balance break-words sm:text-4xl">
          {profile.name}
        </h1>
        {details && profile.bio && <p className="max-w-prose text-pretty whitespace-pre-line">{profile.bio}</p>}
        <p className="text-sm text-muted-foreground tabular-nums">
          {profile.is_private ? "Private profile" : "Public profile"}
          {details && profile.created_at && <>, joined {formatDate(profile.created_at)}</>}
          {!details && `, ${followers}, ${following}`}
        </p>
      </div>
      <FollowControl userId={profile.id} name={profile.name} rel={rel} />
    </section>
  );
}
