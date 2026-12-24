import { Suspense } from "react";
import type { Metadata } from "next";

import { AccountSettings } from "@/components/dashboard/account-settings";
import { PageHeader } from "@/components/shell/page-header";
import { ListPlaceholder } from "@/components/shell/placeholders";
import { requireAccount } from "@/lib/auth/session";
import { formatDate } from "@/lib/brands/api";

export const metadata: Metadata = { title: "Account settings" };

export default function AccountPage() {
  return (
    <div className="flex flex-col gap-10">
      <PageHeader title="Account settings" />
      <Suspense
        fallback={
          <div className="flex max-w-180 flex-col gap-11">
            <ListPlaceholder title rows={3} />
            <ListPlaceholder title rows={2} />
          </div>
        }
      >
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
