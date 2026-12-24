import { StampIcon } from "@/components/icons";
import { Empty, EmptyDescription, EmptyHeader, EmptyMedia, EmptyTitle } from "@/components/ui/empty";

/** Without the program there is no telling its language, so this is in both. */
export default function JoinNotFound() {
  return (
    <Empty role="main" className="min-h-[70dvh]">
      <title>Card</title>
      <EmptyHeader lang="ro">
        <EmptyMedia>
          <StampIcon />
        </EmptyMedia>
        <EmptyTitle role="heading" aria-level={1}>Cardul acesta nu este disponibil</EmptyTitle>
        <EmptyDescription>Adresa este greșită sau cardul nu mai există</EmptyDescription>
      </EmptyHeader>
      <EmptyHeader>
        <EmptyTitle role="heading" aria-level={1}>This card is not available</EmptyTitle>
        <EmptyDescription>The address is wrong, or the card no longer exists</EmptyDescription>
      </EmptyHeader>
    </Empty>
  );
}
