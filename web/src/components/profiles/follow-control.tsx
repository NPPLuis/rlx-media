import Link from "next/link";

import { followUser, unfollowUser } from "@/app/u/actions";
import { buttonVariants } from "@/components/ui/button";
import type { Relation } from "@/lib/auth/profiles";

import { ActionButton } from "./action-button";

/** The one follow control that fits how the viewer relates to the profile. */
export function FollowControl({ userId, name, rel }: { userId: string; name: string; rel: Relation }) {
  switch (rel) {
    case "visitor":
      return (
        <Link href="/login" className={buttonVariants({ variant: "outline" })}>
          Sign in to follow
        </Link>
      );
    case "owner":
      return (
        <Link href="/dashboard/account" className={buttonVariants({ variant: "outline" })}>
          Edit profile
        </Link>
      );
    case "follow":
      return (
        <ActionButton action={followUser.bind(null, userId)} label={`Follow ${name}`}>
          Follow
        </ActionButton>
      );
    case "request":
      return (
        <ActionButton action={followUser.bind(null, userId)} label={`Ask to follow ${name}`}>
          Ask to follow
        </ActionButton>
      );
    case "requested":
      return (
        <ActionButton action={unfollowUser.bind(null, userId)} variant="outline" label={`Withdraw the request to ${name}`}>
          Withdraw request
        </ActionButton>
      );
    case "following":
      return (
        <ActionButton action={unfollowUser.bind(null, userId)} variant="outline" label={`Unfollow ${name}`}>
          Unfollow
        </ActionButton>
      );
  }
}
