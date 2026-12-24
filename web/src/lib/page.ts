/** The page of a list that an address asks for: a whole number from 1 up. */
export function pageOf(value: string | string[] | undefined): number {
  const first = Array.isArray(value) ? value[0] : value;
  return Math.max(1, Math.min(10_000, Number.parseInt(first ?? "1", 10) || 1));
}
