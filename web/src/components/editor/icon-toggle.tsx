import type { Icon } from "@/components/icons";
import { Button } from "@/components/ui/button";
import { cn } from "@/lib/utils";

/** A small icon button that can stay pressed while its option is on. */
export function IconToggle({ label, icon: ToggleIcon, pressed, onClick }: { label: string; icon: Icon; pressed?: boolean; onClick: () => void }) {
  return (
    <Button
      type="button"
      variant="ghost"
      size="icon-sm"
      aria-label={label}
      title={label}
      aria-pressed={pressed}
      onClick={onClick}
      className={cn("rounded-md", pressed && "bg-secondary")}
    >
      <ToggleIcon />
    </Button>
  );
}
