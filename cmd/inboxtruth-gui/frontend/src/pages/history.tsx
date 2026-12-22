import { ArrowLeft, History, Trash2 } from "lucide-react";
import { useState, type ReactNode } from "react";
import { BreakdownBar } from "@/components/breakdown-bar";
import { ContinueButton } from "@/components/continue-button";
import { ExportButton } from "@/components/export-button";
import { Hint, IconButton } from "@/components/hint";
import { Card, EmptyState, Page, PageHeader } from "@/components/layout";
import { ResultsView } from "@/components/results/results-view";
import {
  AlertDialog, AlertDialogAction, AlertDialogCancel, AlertDialogContent, AlertDialogDescription, AlertDialogFooter,
  AlertDialogHeader, AlertDialogTitle, AlertDialogTrigger,
} from "@/components/ui/alert-dialog";
import { Button } from "@/components/ui/button";
import { Checkbox } from "@/components/ui/checkbox";
import type { Session, Summary } from "@/lib/backend";
import { exportSession } from "@/lib/export";
import { MODE_LABELS, STATUSES, STATUS_LABELS, addresses, countOf, describeProgress, formatDate, formatNumber } from "@/lib/format";
import { useStore } from "@/lib/store";
import { TIPS } from "@/lib/tips";
import { cn } from "@/lib/utils";

export function HistoryPage() {
  const { opened, summaries, settings, goTo } = useStore();
  if (opened) return <OpenedSession session={opened} />;
  const description = settings.keepHistory
    ? "Earlier checks, saved only on this computer."
    : "New checks are not saved. You can turn this on in Settings.";
  return (
    <Page>
      <PageHeader title="History" description={description} />
      <Card>
        {summaries.length > 0 ? (
          <SessionList summaries={summaries} />
        ) : (
          <EmptyState icon={History} title="No saved checks" description="Finished checks appear here, so you can open or export them later.">
            <Button variant="outline" onClick={() => goTo("checker")}>Check a list</Button>
          </EmptyState>
        )}
      </Card>
    </Page>
  );
}

function SessionList({ summaries }: { summaries: Summary[] }) {
  const { run } = useStore();
  const [ticked, setTicked] = useState<string[]>([]);
  const available = summaries.filter(({ id }) => id !== run?.sessionId);
  const selected = available.filter(({ id }) => ticked.includes(id));
  const isAll = available.length > 0 && selected.length === available.length;
  const toggle = (id: string) => setTicked(ticked.includes(id) ? ticked.filter((other) => other !== id) : [...ticked, id]);
  return (
    <>
      <div className="flex h-12 items-center justify-between gap-4 border-b px-5">
        <Hint text={TIPS.selectChecks}>
          <label className="flex items-center gap-3 text-muted-foreground">
            <Checkbox
              aria-label="Select all checks"
              checked={selected.length > 0 && !isAll ? "indeterminate" : isAll}
              disabled={available.length === 0}
              onCheckedChange={() => setTicked(isAll ? [] : available.map(({ id }) => id))}
            />
            <span aria-live="polite">{selected.length > 0 ? `${formatNumber(selected.length)} selected` : "Select all"}</span>
          </label>
        </Hint>
        {selected.length > 0 && (
          <DeleteDialog summaries={selected}>
            <Button variant="destructive" size="sm"><Trash2 /> Delete selected</Button>
          </DeleteDialog>
        )}
      </div>
      <ul className="divide-y">
        {summaries.map((summary) => (
          <SessionItem key={summary.id} summary={summary} isSelected={selected.includes(summary)} onToggle={() => toggle(summary.id)} />
        ))}
      </ul>
    </>
  );
}

type SessionItemProps = { summary: Summary; isSelected: boolean; onToggle(): void };

function SessionItem({ summary, isSelected, onToggle }: SessionItemProps) {
  const { open, run } = useStore();
  const isRunning = run?.sessionId === summary.id;
  const breakdown = STATUSES.filter((status) => summary.counts[status])
    .map((status) => `${formatNumber(summary.counts[status] ?? 0)} ${STATUS_LABELS[status].toLowerCase()}`)
    .join(", ");
  return (
    <li className={cn("flex items-center gap-4 px-5 py-4", isSelected && "bg-primary/5")}>
      <Checkbox aria-label={`Select the check from ${formatDate(summary.startedAt)}`} checked={isSelected} disabled={isRunning} onCheckedChange={onToggle} />
      <div className="min-w-0 flex-1 space-y-2">
        <p><span className="font-medium">{formatDate(summary.startedAt)}</span> <span className="text-muted-foreground">· {describeProgress(summary)} · {MODE_LABELS[summary.mode]}</span></p>
        <BreakdownBar counts={summary.counts} total={summary.total} />
        <p className="text-xs text-muted-foreground">{breakdown}</p>
      </div>
      <div className="flex items-center gap-2">
        <ContinueButton summary={summary} />
        <Button variant="outline" onClick={() => open(summary.id)}>Open</Button>
        <ExportButton hint="Save every address from this check" isDisabled={false} onExport={(format) => exportSession(summary.id, format)} />
        <DeleteDialog summaries={[summary]}>
          <IconButton label="Delete this check" disabled={isRunning}><Trash2 /></IconButton>
        </DeleteDialog>
      </div>
    </li>
  );
}

/** Asks before deleting. Its child is the button that opens it. */
function DeleteDialog({ summaries, children }: { summaries: Summary[]; children: ReactNode }) {
  const { remove } = useStore();
  const [first, ...others] = summaries;
  const total = summaries.reduce((sum, summary) => sum + summary.total, 0);
  const subject = others.length === 0 ? `the check from ${formatDate(first.startedAt)}` : `${formatNumber(summaries.length)} checks`;
  return (
    <AlertDialog>
      <AlertDialogTrigger asChild>{children}</AlertDialogTrigger>
      <AlertDialogContent>
        <AlertDialogHeader>
          <AlertDialogTitle>{others.length === 0 ? "Delete this check?" : `Delete ${countOf(summaries.length, "check", "checks")}?`}</AlertDialogTitle>
          <AlertDialogDescription>
            This removes {subject} from this computer, with the saved list and results for {addresses(total)}. It cannot be undone.
          </AlertDialogDescription>
        </AlertDialogHeader>
        <AlertDialogFooter>
          <AlertDialogCancel>Keep</AlertDialogCancel>
          <AlertDialogAction variant="destructive" onClick={() => remove(summaries.map(({ id }) => id))}>Delete</AlertDialogAction>
        </AlertDialogFooter>
      </AlertDialogContent>
    </AlertDialog>
  );
}

function OpenedSession({ session }: { session: Session }) {
  const { close } = useStore();
  const { summary } = session;
  return (
    <div className="flex h-full flex-col gap-5 px-8 py-7">
      <PageHeader title={formatDate(summary.startedAt)} description={`${describeProgress(summary)} · ${MODE_LABELS[summary.mode]}`}>
        <ContinueButton summary={summary} />
        <Button variant="outline" onClick={close}><ArrowLeft /> All checks</Button>
      </PageHeader>
      <ResultsView key={summary.id} session={session} />
    </div>
  );
}
