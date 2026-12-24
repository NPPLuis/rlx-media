import type { WalletState } from "@/lib/loyalty/api";

/** Whether customers can add the card to a phone wallet, and what went wrong if it did. */
export function WalletStatus({ name, state }: { name: string; state: WalletState }) {
  return (
    <div>
      <h3 className="font-medium">{name}</h3>
      <p className="mt-1 text-sm text-pretty text-muted-foreground">
        {state.configured ? "Customers can add the card from its page" : "Not configured. Customers use the card in the browser"}
      </p>
      {state.problems.map(({ about, count, error }) => (
        <p key={about} role="alert" className="mt-2 text-sm text-pretty text-destructive">
          {about === "program" ? "The last change of the card did not get through" : count === 1 ? "1 customer's card is out of date there" : `${count} customers' cards are out of date there`}
          . {name} says: {error}
        </p>
      ))}
    </div>
  );
}
