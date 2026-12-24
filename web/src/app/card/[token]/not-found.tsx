import { Empty, EmptyDescription, EmptyHeader, EmptyTitle } from "@/components/ui/empty";

/** Without the card there is no telling its language, so this is in both. */
export default function CardNotFound() {
  return (
    <Empty className="min-h-[70dvh]">
      <title>Card</title>
      <EmptyHeader lang="ro">
        <EmptyTitle>Cardul acesta nu mai există</EmptyTitle>
        <EmptyDescription>A fost șters. Poți lua altul scanând din nou afișul</EmptyDescription>
      </EmptyHeader>
      <EmptyHeader>
        <EmptyTitle>This card no longer exists</EmptyTitle>
        <EmptyDescription>It was deleted. You can get another by scanning the poster again</EmptyDescription>
      </EmptyHeader>
    </Empty>
  );
}
