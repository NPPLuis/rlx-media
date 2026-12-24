import { Suspense } from "react";

import { findCard, giveReward, leaveTeam, stampCard, undoEvent } from "@/app/scan/actions";
import { ConfirmButton } from "@/components/brands/confirm-button";
import { Desk } from "@/components/loyalty/desk";
import { Empty, EmptyDescription, EmptyHeader, EmptyTitle } from "@/components/ui/empty";
import { Skeleton } from "@/components/ui/skeleton";
import { loyaltyRequest } from "@/lib/loyalty/api";
import { phoneAuthorization } from "@/lib/loyalty/phone";
import type { TeamPhone } from "@/lib/loyalty/team";

export default function PhonePage() {
  return (
    <main className="mx-auto w-full max-w-sm flex-1 px-6 py-8">
      <title>Scan loyalty cards</title>
      <Suspense fallback={<Skeleton className="h-64 w-full" />}>
        <Phone />
      </Suspense>
    </main>
  );
}

/** The counter for a phone of the team: its brand, who has it and the scanner. */
async function Phone() {
  const headers = await phoneAuthorization();
  const phone = headers.Authorization ? await loyaltyRequest<TeamPhone>("/team", { headers }) : null;
  if (phone && !phone.ok && phone.status !== 401) throw new Error("The phone could not be checked");
  if (!phone?.ok) {
    return (
      <Empty className="min-h-[70dvh]">
        <EmptyHeader>
          <EmptyTitle>This phone cannot scan cards</EmptyTitle>
          <EmptyDescription>It was removed, or it was never added. Ask the owner of the brand for a link and open it here</EmptyDescription>
        </EmptyHeader>
      </Empty>
    );
  }
  return (
    <div className="flex min-h-[calc(100dvh-4rem)] flex-col gap-8">
      <header className="flex items-baseline justify-between gap-4 text-sm">
        <h1 className="truncate font-medium">{phone.data.brand_name}</h1>
        <p className="truncate text-muted-foreground">{phone.data.name}</p>
      </header>
      <Desk actions={{ find: findCard, stamp: stampCard, give: giveReward, undo: undoEvent }} />
      <div className="mt-auto pt-8 text-center">
        <ConfirmButton
          variant="ghost"
          size="sm"
          title="Stop scanning with this phone"
          description="It can no longer scan cards. To use it again, the owner of the brand has to make a new link"
          confirm="Stop scanning"
          action={leaveTeam}
        >
          Stop scanning with this phone
        </ConfirmButton>
      </div>
    </div>
  );
}
