import { ChevronDown, Copy, RefreshCw, Send } from "lucide-react";
import { Hint, IconButton } from "@/components/hint";
import { StatusBadge } from "@/components/status";
import { Checkbox } from "@/components/ui/checkbox";
import type { Result } from "@/lib/backend";
import { copyAddresses } from "@/lib/clipboard";
import { canConfirm, formatDate } from "@/lib/format";
import { useStore } from "@/lib/store";
import { TIPS } from "@/lib/tips";
import { cn } from "@/lib/utils";
import type { ResultRow } from "./use-results-table";

// Narrow windows have no room for the provider, so it is shown in the details instead.
export const ROW_GRID =
  "grid grid-cols-[1rem_minmax(0,1.6fr)_6rem_minmax(0,1.1fr)_7.5rem] items-center gap-4 px-4 lg:grid-cols-[1rem_minmax(0,1.8fr)_6rem_minmax(7rem,0.7fr)_minmax(0,1.1fr)_7.5rem]";
export const WIDE_ONLY = "max-lg:hidden";

export type RowActions = { onRecheck(emails: string[]): void; onConfirm(emails: string[]): void };

type Props = { row: ResultRow; isOpen: boolean; onToggle(): void; actions?: RowActions };

export function ResultRowView({ row, isOpen, onToggle, actions }: Props) {
  const { info } = useStore();
  const result = row.original;
  const reason = info.reasons[result.reason];
  return (
    <>
      <div className={cn(ROW_GRID, "h-[39px] transition-colors hover:bg-accent/40", row.getIsSelected() && "bg-primary/5")}>
        <span role="cell" className="flex">
          <Checkbox aria-label={`Select ${result.email}`} checked={row.getIsSelected()} onCheckedChange={(isChecked) => row.toggleSelected(isChecked === true)} />
        </span>
        <span role="cell" data-selectable title={result.email} className="truncate">
          <span className="font-medium">{result.email}</span>
          {result.suggestion && <span className="ml-2 text-xs text-risky">Did you mean {result.suggestion.split("@")[1]}?</span>}
        </span>
        <span role="cell"><StatusBadge status={result.status} /></span>
        <span role="cell" className={cn("truncate text-muted-foreground", WIDE_ONLY)}>{result.provider ?? "—"}</span>
        <span role="cell" className="flex min-w-0">
          <Hint text={reason?.detail ?? result.reason}>
            <span tabIndex={0} className="truncate rounded outline-none focus-visible:ring-3 focus-visible:ring-ring/50">{reason?.title ?? result.reason}</span>
          </Hint>
        </span>
        <span role="cell" className="flex justify-end">
          {actions && canConfirm(result) && (
            <IconButton label={`Confirm ${result.email} by email`} hint={TIPS.confirm} onClick={() => actions.onConfirm([result.email])}><Send /></IconButton>
          )}
          {actions && result.status === "unknown" && (
            <IconButton label={`Check ${result.email} again`} hint={TIPS.recheckOne} onClick={() => actions.onRecheck([result.email])}><RefreshCw /></IconButton>
          )}
          <IconButton label={`Copy ${result.email}`} hint={TIPS.copyOne} onClick={() => copyAddresses([result.email])}><Copy /></IconButton>
          <IconButton label={`Details for ${result.email}`} hint={TIPS.details} aria-expanded={isOpen} onClick={onToggle}>
            <ChevronDown className={cn("transition-transform", isOpen && "rotate-180")} />
          </IconButton>
        </span>
      </div>
      {isOpen && <Details result={result} />}
    </>
  );
}

function Details({ result }: { result: Result }) {
  const { info } = useStore();
  const facts = {
    Provider: result.provider,
    Note: result.flags.role ? "A shared address such as info@ or support@, not one person." : undefined,
    Checked: `${formatDate(result.checked_at)}, took ${(result.duration_ms / 1000).toFixed(1)} s`,
    "Reason code": result.reason,
    "Mail server said": result.smtp_reply,
  };
  return (
    <div role="cell" data-selectable className="space-y-3 border-t bg-muted/40 py-3 pr-4 pl-12 text-xs">
      <p className="max-w-2xl text-pretty text-sm">{info.reasons[result.reason]?.detail}</p>
      <dl className="grid grid-cols-[7rem_minmax(0,1fr)] gap-x-4 gap-y-1.5">
        {Object.entries(facts).filter(([, fact]) => fact).map(([name, fact]) => (
          <div key={name} className="contents">
            <dt className="text-muted-foreground">{name}</dt>
            <dd className="break-words">{fact}</dd>
          </div>
        ))}
      </dl>
    </div>
  );
}
