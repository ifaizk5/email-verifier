import { useMemo, useState } from "react";
import { RunProgress } from "@/components/run-progress";
import type { Result, Session, Status, Summary } from "@/lib/backend";
import { useStore } from "@/lib/store";
import { ConfirmDialog } from "./confirm-dialog";
import { ResultsTableView } from "./results-table";
import { ResultsToolbar } from "./results-toolbar";
import { StatusFilter } from "./status-filter";
import { useResultsTable } from "./use-results-table";

function summarize(results: Result[]) {
  const counts: Summary["counts"] = {};
  const providers = new Set<string>();
  for (const { status, provider } of results) {
    counts[status] = (counts[status] ?? 0) + 1;
    if (provider) providers.add(provider);
  }
  return { counts, providers: [...providers].sort((a, b) => a.localeCompare(b)) };
}

/** Everything about one check: progress, totals, tools and the table. */
export function ResultsView({ session: { summary, results } }: { session: Session }) {
  const { info, run, recheck, confirmByEmail } = useStore();
  const [toConfirm, setToConfirm] = useState<string[]>([]);
  const { counts, providers } = useMemo(() => summarize(results), [results]);
  const table = useResultsTable(results, info.reasons);
  const statusColumn = table.getColumn("status");
  const isRunning = run?.sessionId === summary.id;
  const actions = run ? undefined : { onRecheck: (emails: string[]) => recheck(summary.id, emails), onConfirm: setToConfirm };
  return (
    <div className="flex min-h-0 flex-1 flex-col gap-4">
      {isRunning && <RunProgress run={run} />}
      <StatusFilter
        counts={counts}
        total={results.length}
        active={statusColumn?.getFilterValue() as Status | undefined}
        onChange={(status) => statusColumn?.setFilterValue(status)}
      />
      <ResultsToolbar table={table} sessionId={summary.id} providers={providers} actions={actions} />
      <ResultsTableView table={table} isRunning={isRunning} actions={actions} />
      <ConfirmDialog emails={toConfirm} onClose={() => setToConfirm([])} onSend={(emails) => confirmByEmail(summary.id, emails)} />
    </div>
  );
}
