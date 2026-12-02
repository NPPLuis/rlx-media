export type Stat = { label: string; value: string };

/** A row of figures. Plain text on the page, no boxes. */
export function StatList({ stats }: { stats: Stat[] }) {
  return (
    <dl className="grid grid-cols-2 gap-x-6 gap-y-8 sm:grid-cols-4">
      {stats.map((stat) => (
        <div key={stat.label}>
          <dt className="text-sm text-muted-foreground">{stat.label}</dt>
          <dd className="mt-1 text-3xl font-semibold tracking-tight tabular-nums">{stat.value}</dd>
        </div>
      ))}
    </dl>
  );
}
