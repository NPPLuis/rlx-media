import { formatDate } from "@/lib/brands/api";
import type { WalletState } from "@/lib/loyalty/api";

/** Whether customers can add the card to a phone wallet, and what went wrong if it did. `missing` is what the web app itself still lacks for it. */
export function WalletStatus({ name, state, missing }: { name: string; state: WalletState; missing?: string }) {
  return (
    <div>
      <h3 className="font-medium">{name}</h3>
      {!(state.configured && missing) && (
        <p className="mt-1 text-sm text-pretty text-muted-foreground">
          {state.configured ? "Customers can add the card from its page" : "Not configured. Customers use the card in the browser"}
        </p>
      )}
      {state.configured && missing && (
        <p role="alert" className="mt-1 text-sm text-pretty text-destructive">
          {missing}
        </p>
      )}
      {state.expires_at && expiresSoon(state.expires_at) && (
        <p role="alert" className="mt-2 text-sm text-pretty text-destructive">
          Its certificate stops working on {formatDate(state.expires_at)}. New cards and updates need a new one by then
        </p>
      )}
      {state.problems.map(({ about, count, error }) => (
        <p key={about} role="alert" className="mt-2 text-sm text-pretty text-destructive">
          {about === "program" ? "The last change of the card did not get through" : count === 1 ? "1 customer's card is out of date there" : `${count} customers' cards are out of date there`}
          . {name} says: {error}
        </p>
      ))}
    </div>
  );
}

const expiresSoon = (at: string) => new Date(at).getTime() - Date.now() < 30 * 24 * 60 * 60 * 1000;
