import { StampIcon } from "@/components/icons";
import { Empty, EmptyDescription, EmptyHeader, EmptyMedia, EmptyTitle } from "@/components/ui/empty";

/** Without the card there is no telling its language, so this is in both. */
export default function CardNotFound() {
  return (
    <Empty role="main" className="min-h-[70dvh]">
      <title>Card</title>
      <EmptyHeader lang="ro">
        <EmptyMedia>
          <StampIcon />
        </EmptyMedia>
        <EmptyTitle role="heading" aria-level={1}>Cardul acesta nu mai există</EmptyTitle>
        <EmptyDescription>A fost șters. Poți lua altul scanând din nou afișul</EmptyDescription>
      </EmptyHeader>
      <EmptyHeader>
        <EmptyTitle role="heading" aria-level={1}>This card no longer exists</EmptyTitle>
        <EmptyDescription>It was deleted. You can get another by scanning the poster again</EmptyDescription>
      </EmptyHeader>
    </Empty>
  );
}
