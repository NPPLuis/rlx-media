import { XIcon } from "@/components/icons";

import { removeCollaborator } from "@/app/dashboard/brands/actions";
import { Avatar, AvatarFallback } from "@/components/ui/avatar";
import { Separator } from "@/components/ui/separator";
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
    <div className="flex flex-col gap-6">
      {manage && <AddCollaborator brandId={brandId} />}
      <ul>
        {people.map((person, i) => {
          const self = person.user.id === currentUserId;
          const name = person.user.name || person.user.email || "Unknown";
          const removable = person.role !== "owner" && (manage || self);
          return (
            <li key={person.user.id}>
              {i > 0 && <Separator />}
              <div className="flex items-center gap-3 py-3">
                <Avatar>
                  <AvatarFallback>{initials(name)}</AvatarFallback>
                </Avatar>
                <div className="min-w-0 flex-1">
                  <p className="truncate text-sm font-medium">
                    {name}
                    {self && <span className="font-normal text-muted-foreground"> (you)</span>}
                  </p>
                  <p className="truncate text-xs text-muted-foreground">{person.user.email}</p>
                </div>
                {manage && person.role !== "owner" ? (
                  <CollaboratorRole brandId={brandId} userId={person.user.id} name={name} role={person.role} />
                ) : (
                  <span className="text-sm text-muted-foreground">{roleNames[person.role]}</span>
                )}
                {removable ? (
                  <ConfirmButton
                    variant="ghost"
                    size="icon-sm"
                    label={self ? `Leave ${brandName}` : `Remove ${name}`}
                    title={self ? `Leave ${brandName}` : `Remove ${name}`}
                    description={
                      self
                        ? "You will lose access to the brand until someone invites you again"
                        : `${name} will lose access to the brand`
                    }
                    confirm={self ? "Leave brand" : "Remove"}
                    action={removeCollaborator.bind(null, brandId, person.user.id)}
                  >
                    <XIcon />
                  </ConfirmButton>
                ) : (
                  <span className="size-7 shrink-0" aria-hidden="true" />
                )}
              </div>
            </li>
          );
        })}
      </ul>
    </div>
  );
}
