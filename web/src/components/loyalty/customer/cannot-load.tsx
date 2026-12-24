import { StampIcon } from "@/components/icons";
import { Button } from "@/components/ui/button";
import { Empty, EmptyContent, EmptyDescription, EmptyHeader, EmptyMedia, EmptyTitle } from "@/components/ui/empty";

/** For customers when their card cannot be read. Its language is not known then, so this is in both. */
export function CannotLoad({ retry }: { retry: () => void }) {
  return (
    <Empty role="main" className="min-h-[70dvh]">
      <EmptyHeader lang="ro">
        <EmptyMedia>
          <StampIcon />
        </EmptyMedia>
        {/* With a hyphen that does not end a line. */}
        <EmptyTitle level={1}>{"Cardul nu s\u2011a putut deschide"}</EmptyTitle>
        <EmptyDescription>Verifică dacă ai internet și încearcă din nou</EmptyDescription>
      </EmptyHeader>
      <EmptyHeader>
        <EmptyTitle level={1}>The card could not be opened</EmptyTitle>
        <EmptyDescription>Check your connection, then try again</EmptyDescription>
      </EmptyHeader>
      <EmptyContent>
        <Button variant="outline" onClick={retry}>
          <span lang="ro">Încearcă din nou</span> / Try again
        </Button>
      </EmptyContent>
    </Empty>
  );
}
