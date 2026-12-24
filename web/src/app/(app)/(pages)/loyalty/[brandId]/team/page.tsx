import { Suspense } from "react";
import { redirect } from "next/navigation";
import { ScanQrCodeIcon, TrashIcon } from "@/components/icons";

import { invitePhone, removePhone } from "@/app/loyalty/team-actions";
import { ConfirmButton } from "@/components/brands/confirm-button";
import { InvitePhone } from "@/components/loyalty/invite-phone";
import { PageHeader } from "@/components/shell/page-header";
import { HeaderPlaceholder, ListPlaceholder } from "@/components/shell/placeholders";
import { Empty, EmptyContent, EmptyDescription, EmptyHeader, EmptyMedia, EmptyTitle } from "@/components/ui/empty";
import { List, ListRow } from "@/components/ui/list";
import type { Page } from "@/lib/http";
import { loyaltyRequest } from "@/lib/loyalty/api";
import { getLoyalty } from "@/lib/loyalty/data";
import { phoneState, type TeamDevice } from "@/lib/loyalty/team";

export default function TeamPhonesPage({ params }: PageProps<"/loyalty/[brandId]/team">) {
  return (
    <Suspense
      fallback={
        <div className="flex max-w-180 flex-col gap-10">
          <HeaderPlaceholder action />
          <ListPlaceholder rows={3} />
        </div>
      }
    >
      <TeamPhones params={params} />
    </Suspense>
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
    <div className="flex max-w-180 flex-col gap-10">
      <title>{`Team phones, ${brand.name}, rlx media`}</title>
      <PageHeader
        title="Team phones"
        description="Phones that scan loyalty cards without an rlx media account. They cannot see your customers, change the card or open anything else"
        back={{ href: `/loyalty/${brand.id}`, label: program.name }}
      >
        {devices.length > 0 && <InvitePhone action={invitePhone.bind(null, brand.id)} />}
      </PageHeader>

      {devices.length === 0 ? (
        <Empty className="py-16">
          <EmptyHeader>
            <EmptyMedia><ScanQrCodeIcon /></EmptyMedia>
            <EmptyTitle>No phones yet</EmptyTitle>
            <EmptyDescription>Add one for the counter. Editors of the brand can always scan with their own account</EmptyDescription>
          </EmptyHeader>
          <EmptyContent>
            <InvitePhone action={invitePhone.bind(null, brand.id)} />
          </EmptyContent>
        </Empty>
      ) : (
        <List aria-label="Phones">
          {devices.map((device) => (
            <ListRow key={device.id} title={device.name} detail={<span className="tabular-nums">{phoneState(device, program.timezone)}</span>}>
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
            </ListRow>
          ))}
        </List>
      )}
    </div>
  );
}
