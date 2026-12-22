import { Hint } from "@/components/hint";
import { STATUS_LOOK } from "@/components/status";
import type { Status, Summary } from "@/lib/backend";
import { STATUSES, STATUS_LABELS, formatNumber } from "@/lib/format";
import { useStore } from "@/lib/store";
import { cn } from "@/lib/utils";

type Props = { counts: Summary["counts"]; total: number; active?: Status; onChange(status?: Status): void };

/** The totals of a check. Each one filters the table. */
export function StatusFilter({ counts, total, active, onChange }: Props) {
  const { info } = useStore();
  return (
    <div role="group" aria-label="Filter by status" className="grid grid-cols-5 gap-2">
      <Tile label="Total" count={total} hint="Show every address" isActive={!active} onClick={() => onChange()} />
      {STATUSES.map((status) => (
        <Tile
          key={status}
          label={STATUS_LABELS[status]}
          count={counts[status] ?? 0}
          hint={`${info.statuses[status]} Click to show only these.`}
          className={STATUS_LOOK[status].text}
          isActive={active === status}
          onClick={() => onChange(active === status ? undefined : status)}
        />
      ))}
    </div>
  );
}

type TileProps = { label: string; count: number; hint: string; className?: string; isActive: boolean; onClick(): void };

function Tile({ label, count, hint, className, isActive, onClick }: TileProps) {
  return (
    <Hint text={hint}>
      <button
        type="button"
        aria-pressed={isActive}
        onClick={onClick}
        className={cn(
          "rounded-xl border bg-card px-3.5 py-2.5 text-left shadow-xs transition-colors outline-none hover:bg-accent/60 focus-visible:ring-3 focus-visible:ring-ring/50",
          isActive && "border-primary/60 bg-primary/5",
        )}
      >
        <span className={cn("block text-xs text-muted-foreground", className)}>{label}</span>
        <span className="text-lg font-semibold tabular-nums">{formatNumber(count)}</span>
      </button>
    </Hint>
  );
}
