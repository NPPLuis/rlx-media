import { ListItem } from "@/components/ui/list";
import { formatDate } from "@/lib/brands/api";
import type { WalletState } from "@/lib/loyalty/api";

/** Whether customers can add the card to a phone wallet, and what went wrong if it did. `missing` is what the web app itself still lacks for it. */
export function WalletStatus({ name, state, missing }: { name: string; state: WalletState; missing?: string }) {
  const problems = [
    ...(state.configured && missing ? [missing] : []),
    ...(state.expires_at && expiresSoon(state.expires_at) ? [`Its certificate stops working on ${formatDate(state.expires_at)}. New cards and updates need a new one by then`] : []),
    ...state.problems.map(({ about, count, error }) => {
      const what = about === "program" ? "The last change of the card did not get through" : count === 1 ? "1 customer's card is out of date there" : `${count} customers' cards are out of date there`;
      return `${what}. ${name} says: ${error}`;
    }),
  ];
  return (
    <ListItem>
      <div className="flex flex-col gap-1 px-4 py-3">
        <h3 className="text-sm">{name}</h3>
        {!(state.configured && missing) && (
          <p className="text-xs text-pretty text-muted-foreground">
            {state.configured ? "Customers can add the card from its page" : "Not configured. Customers use the card in the browser"}
          </p>
        )}
        {problems.map((problem) => (
          <p key={problem} role="alert" className="text-xs text-pretty text-destructive">
            {problem}
          </p>
        ))}
      </div>
    </ListItem>
  );
}

const expiresSoon = (at: string) => new Date(at).getTime() - Date.now() < 30 * 24 * 60 * 60 * 1000;
