import { Suspense } from "react";

import { findCard, giveReward, leaveTeam, stampCard, undoEvent } from "@/app/scan/actions";
import { ScanQrCodeIcon } from "@/components/icons";
import { ConfirmButton } from "@/components/brands/confirm-button";
import { Desk } from "@/components/loyalty/desk";
import { Empty, EmptyDescription, EmptyHeader, EmptyMedia, EmptyTitle } from "@/components/ui/empty";
import { Skeleton } from "@/components/ui/skeleton";
import { loyaltyRequest } from "@/lib/loyalty/api";
import { phoneAuthorization } from "@/lib/loyalty/phone";
import type { TeamPhone } from "@/lib/loyalty/team";

export default function PhonePage() {
  return (
    <main className="mx-auto flex w-full max-w-sm flex-1 flex-col px-5 pt-[max(1.25rem,env(safe-area-inset-top))] pb-[max(1.25rem,env(safe-area-inset-bottom))] sm:pt-12">
      <title>Scan loyalty cards</title>
      <Suspense fallback={<Skeleton aria-hidden="true" className="mt-12 aspect-square w-full rounded-3xl" />}>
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
          <EmptyMedia><ScanQrCodeIcon /></EmptyMedia>
          <EmptyTitle level={1}>This phone cannot scan cards</EmptyTitle>
          <EmptyDescription>It was removed, or it was never added. Ask the owner of the brand for a link and open it here</EmptyDescription>
        </EmptyHeader>
      </Empty>
    );
  }
  return (
    <div className="flex flex-1 flex-col gap-6">
      <header className="flex items-baseline justify-between gap-4">
        <h1 className="truncate text-base font-semibold">{phone.data.brand_name}</h1>
        <p className="truncate text-sm text-muted-foreground">{phone.data.name}</p>
      </header>
      <Desk actions={{ find: findCard, stamp: stampCard, give: giveReward, undo: undoEvent }} />
      <div className="text-center text-muted-foreground">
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
