import { Suspense } from "react";
import type { Metadata } from "next";

import { AccountSettings } from "@/components/dashboard/account-settings";
import { Skeleton } from "@/components/ui/skeleton";
import { requireAccount } from "@/lib/auth/session";
import { formatDate } from "@/lib/brands/api";

export const metadata: Metadata = { title: "Account settings" };

export default function AccountPage() {
  return (
    <div className="flex flex-col gap-8">
      <h1 className="text-2xl font-semibold tracking-tight">Account settings</h1>
      <Suspense fallback={<Skeleton className="h-64 w-full" />}>
        <Settings />
      </Suspense>
    </div>
  );
}

async function Settings() {
  const { account } = await requireAccount();
  return (
    <AccountSettings
      account={{ name: account.name, email: account.email, bio: account.bio, isPrivate: account.is_private }}
      since={formatDate(account.created_at)}
      role={account.role === "admin" ? "Administrator" : "Member"}
    />
  );
}
