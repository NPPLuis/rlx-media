"use server";

import { refresh } from "next/cache";

import { authRequest } from "@/lib/auth/api";
import { isUserId } from "@/lib/auth/profiles";
import { requireAccount } from "@/lib/auth/session";
import { done, failure, type FormState } from "@/lib/forms";

type Call = { method: "PUT" | "POST" | "DELETE"; path: (id: string) => string };

const calls = {
  follow: { method: "PUT", path: (id) => `/users/${id}/follow` },
  unfollow: { method: "DELETE", path: (id) => `/users/${id}/follow` },
  accept: { method: "POST", path: (id) => `/users/me/follow-requests/${id}/accept` },
  decline: { method: "DELETE", path: (id) => `/users/me/follow-requests/${id}` },
  removeFollower: { method: "DELETE", path: (id) => `/users/me/followers/${id}` },
} satisfies Record<string, Call>;

async function run(call: Call, userId: string): Promise<FormState> {
  if (!isUserId(userId)) return { message: "This profile does not exist" };
  const { token } = await requireAccount();
  const result = await authRequest(call.path(encodeURIComponent(userId)), { method: call.method, token });
  if (!result.ok) {
    if (result.error.code === "user_not_found") return { message: "This profile no longer exists" };
    // Someone else already withdrew or answered the request; the refreshed page shows where things stand.
    if (result.error.code !== "follow_not_found") return failure(result);
  }
  refresh();
  return done();
}

/** Follows the user, or asks to when the profile is private. */
export async function followUser(userId: string): Promise<FormState> {
  return run(calls.follow, userId);
}

/** Unfollows the user, or withdraws a pending request. */
export async function unfollowUser(userId: string): Promise<FormState> {
  return run(calls.unfollow, userId);
}

export async function acceptFollowRequest(userId: string): Promise<FormState> {
  return run(calls.accept, userId);
}

export async function declineFollowRequest(userId: string): Promise<FormState> {
  return run(calls.decline, userId);
}

export async function removeFollower(userId: string): Promise<FormState> {
  return run(calls.removeFollower, userId);
}
