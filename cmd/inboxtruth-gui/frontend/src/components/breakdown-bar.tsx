import { STATUS_LOOK } from "@/components/status";
import type { Summary } from "@/lib/backend";
import { STATUSES, STATUS_LABELS, formatNumber } from "@/lib/format";
import { cn } from "@/lib/utils";

/** The share of each status, as one thin bar. */
export function BreakdownBar({ counts, total }: Pick<Summary, "counts" | "total">) {
  const present = STATUSES.filter((status) => counts[status]);
  const label = present.map((status) => `${STATUS_LABELS[status]}: ${formatNumber(counts[status] ?? 0)}`).join(", ");
  return (
    <div role="img" aria-label={label} className="flex h-1.5 w-full gap-0.5 overflow-hidden rounded-full bg-muted">
      {present.map((status) => (
        <div key={status} className={cn("min-w-1 rounded-full", STATUS_LOOK[status].bar)} style={{ width: `${((counts[status] ?? 0) / total) * 100}%` }} />
      ))}
    </div>
  );
}
