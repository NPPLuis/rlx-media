import { XIcon } from "@/components/icons";

import { removeCollaborator } from "@/app/dashboard/brands/actions";
import { Avatar, AvatarFallback } from "@/components/ui/avatar";
import { List, ListGroup, ListRow } from "@/components/ui/list";
import { brandsRequest, roleNames, type Collaborator } from "@/lib/brands/api";
import type { Page } from "@/lib/http";
import { initials } from "@/lib/initials";

import { AddCollaborator } from "./add-collaborator";
import { CollaboratorRole } from "./collaborator-role";
import { ConfirmButton } from "./confirm-button";

export async function Collaborators({
  brandId,
  brandName,
  token,
  manage,
  currentUserId,
}: {
  brandId: string;
  brandName: string;
  token: string;
  manage: boolean;
  currentUserId: string;
}) {
  const result = await brandsRequest<Page<Collaborator>>(
    `/brands/${encodeURIComponent(brandId)}/collaborators?per_page=100`,
    { token },
  );
  if (!result.ok) throw new Error("The collaborators could not be loaded");
  const people = result.data.data;

  return (
    <div className="flex max-w-180 flex-col gap-11">
      {manage && <AddCollaborator brandId={brandId} />}
      <ListGroup title={people.length === 1 ? "1 person" : `${people.length} people`}>
        <List>
          {people.map((person) => {
            const self = person.user.id === currentUserId;
            const name = person.user.name || person.user.email || "Unknown";
            const removable = person.role !== "owner" && (manage || self);
            return (
              <ListRow
                key={person.user.id}
                picture={
                  <Avatar>
                    <AvatarFallback aria-hidden="true">{initials(name)}</AvatarFallback>
                  </Avatar>
                }
                title={
                  <>
                    {name}
                    {self && <span className="text-muted-foreground"> (you)</span>}
                  </>
                }
                detail={<span className="block truncate">{person.user.email}</span>}
              >
                {manage && person.role !== "owner" ? (
                  <CollaboratorRole brandId={brandId} userId={person.user.id} name={name} role={person.role} />
                ) : (
                  <span className="text-sm text-muted-foreground">{roleNames[person.role]}</span>
                )}
                {removable && (
                  <ConfirmButton
                    variant="ghost"
                    size="icon-sm"
                    label={self ? `Leave ${brandName}` : `Remove ${name}`}
                    title={self ? `Leave ${brandName}` : `Remove ${name}`}
                    description={self ? "You will lose access to the brand until someone invites you again" : `${name} will lose access to the brand`}
                    confirm={self ? "Leave brand" : "Remove"}
                    action={removeCollaborator.bind(null, brandId, person.user.id)}
                  >
                    <XIcon />
                  </ConfirmButton>
                )}
              </ListRow>
            );
          })}
        </List>
      </ListGroup>
    </div>
  );
}
