import { Suspense } from "react";
import { redirect } from "next/navigation";
import { TrashIcon } from "@/components/icons";

import { invitePhone, removePhone } from "@/app/loyalty/team-actions";
import { ConfirmButton } from "@/components/brands/confirm-button";
import { Shell } from "@/components/dashboard/shell";
import { InvitePhone } from "@/components/loyalty/invite-phone";
import { Trail } from "@/components/loyalty/trail";
import { Separator } from "@/components/ui/separator";
import { Skeleton } from "@/components/ui/skeleton";
import type { Page } from "@/lib/http";
import { loyaltyRequest } from "@/lib/loyalty/api";
import { getLoyalty } from "@/lib/loyalty/data";
import { phoneState, type TeamDevice } from "@/lib/loyalty/team";

export default function TeamPhonesPage({ params }: PageProps<"/loyalty/[brandId]/team">) {
  return (
    <Shell>
      <Suspense fallback={<Skeleton className="h-64 w-full" />}>
        <TeamPhones params={params} />
      </Suspense>
    </Shell>
  );
}

async function TeamPhones({ params }: Pick<PageProps<"/loyalty/[brandId]/team">, "params">) {
  const { brandId } = await params;
  const { brand, token, allowed, program } = await getLoyalty(brandId);
  if (!allowed.manage || !program || program.status === "draft") redirect(`/loyalty/${brand.id}`);

  // A brand can have 50 at most, so they fit on one page.
  const result = await loyaltyRequest<Page<TeamDevice>>(`/brands/${encodeURIComponent(brand.id)}/team-devices?per_page=100`, { token });
  if (!result.ok) throw new Error("The phones could not be loaded");
  const devices = result.data.data;

  return (
    <div className="flex flex-col gap-10">
      <title>{`Team phones, ${brand.name}, rlx media`}</title>
      <header className="flex flex-col gap-6">
        <Trail brand={brand} page="Team phones" />
        <div className="flex flex-col gap-4 sm:flex-row sm:items-center sm:justify-between">
          <div>
            <h1 className="text-2xl font-semibold tracking-tight">Team phones</h1>
            <p className="mt-1 text-sm text-pretty text-muted-foreground">
              Phones that scan loyalty cards without an rlx media account. They cannot see your customers, change the card or open anything else
            </p>
          </div>
          <div>
            <InvitePhone action={invitePhone.bind(null, brand.id)} />
          </div>
        </div>
      </header>

      {devices.length === 0 ? (
        <p className="py-3 text-sm text-muted-foreground">No phones yet. Editors of the brand can always scan with their own account</p>
      ) : (
        <ul aria-label="Phones" className="-mt-3">
          {devices.map((device, i) => (
            <li key={device.id}>
              {i > 0 && <Separator />}
              <div className="flex items-center gap-4 py-3">
                <div className="min-w-0 flex-1">
                  <p className="truncate font-medium">{device.name}</p>
                  <p className="text-sm text-muted-foreground tabular-nums">{phoneState(device, program.timezone)}</p>
                </div>
                <ConfirmButton
                  variant="ghost"
                  size="icon-sm"
                  label={`Remove ${device.name}`}
                  title={`Remove ${device.name}`}
                  description="The phone can no longer scan cards. What it did stays in their history. To use it again, add it with a new link"
                  confirm="Remove phone"
                  action={removePhone.bind(null, brand.id, device.id)}
                >
                  <TrashIcon />
                </ConfirmButton>
              </div>
            </li>
          ))}
        </ul>
      )}
    </div>
  );
}
