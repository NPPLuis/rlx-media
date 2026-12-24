import { Empty, EmptyDescription, EmptyHeader, EmptyTitle } from "@/components/ui/empty";

/** Without the program there is no telling its language, so this is in both. */
export default function JoinNotFound() {
  return (
    <Empty className="min-h-[70dvh]">
      <title>Card</title>
      <EmptyHeader lang="ro">
        <EmptyTitle>Cardul acesta nu este disponibil</EmptyTitle>
        <EmptyDescription>Adresa este greșită sau cardul nu mai există</EmptyDescription>
      </EmptyHeader>
      <EmptyHeader>
        <EmptyTitle>This card is not available</EmptyTitle>
        <EmptyDescription>The address is wrong, or the card no longer exists</EmptyDescription>
      </EmptyHeader>
    </Empty>
  );
}
