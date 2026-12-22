import { ArrowLeft, History, Trash2 } from "lucide-react";
import { BreakdownBar } from "@/components/breakdown-bar";
import { ContinueButton } from "@/components/continue-button";
import { ExportButton } from "@/components/export-button";
import { IconButton } from "@/components/hint";
import { Card, EmptyState, Page, PageHeader } from "@/components/layout";
import { ResultsView } from "@/components/results/results-view";
import {
  AlertDialog, AlertDialogAction, AlertDialogCancel, AlertDialogContent, AlertDialogDescription, AlertDialogFooter,
  AlertDialogHeader, AlertDialogTitle, AlertDialogTrigger,
} from "@/components/ui/alert-dialog";
import { Button } from "@/components/ui/button";
import type { Session, Summary } from "@/lib/backend";
import { exportSession } from "@/lib/export";
import { MODE_LABELS, STATUSES, STATUS_LABELS, addresses, describeProgress, formatDate, formatNumber } from "@/lib/format";
import { useStore } from "@/lib/store";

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
          <ul className="divide-y">{summaries.map((summary) => <SessionItem key={summary.id} summary={summary} />)}</ul>
        ) : (
          <EmptyState icon={History} title="No saved checks" description="Finished checks appear here, so you can open or export them later.">
            <Button variant="outline" onClick={() => goTo("checker")}>Check a list</Button>
          </EmptyState>
        )}
      </Card>
    </Page>
  );
}

function SessionItem({ summary }: { summary: Summary }) {
  const { open, run } = useStore();
  const breakdown = STATUSES.filter((status) => summary.counts[status])
    .map((status) => `${formatNumber(summary.counts[status] ?? 0)} ${STATUS_LABELS[status].toLowerCase()}`)
    .join(", ");
  return (
    <li className="flex items-center gap-6 px-5 py-4">
      <div className="min-w-0 flex-1 space-y-2">
        <p><span className="font-medium">{formatDate(summary.startedAt)}</span> <span className="text-muted-foreground">· {describeProgress(summary)} · {MODE_LABELS[summary.mode]}</span></p>
        <BreakdownBar counts={summary.counts} total={summary.total} />
        <p className="text-xs text-muted-foreground">{breakdown}</p>
      </div>
      <div className="flex items-center gap-2">
        <ContinueButton summary={summary} />
        <Button variant="outline" onClick={() => open(summary.id)}>Open</Button>
        <ExportButton hint="Save every address from this check" isDisabled={false} onExport={(format) => exportSession(summary.id, format)} />
        <DeleteButton summary={summary} isDisabled={run?.sessionId === summary.id} />
      </div>
    </li>
  );
}

function DeleteButton({ summary, isDisabled }: { summary: Summary; isDisabled: boolean }) {
  const { remove } = useStore();
  return (
    <AlertDialog>
      <AlertDialogTrigger asChild>
        <IconButton label="Delete this check" disabled={isDisabled}><Trash2 /></IconButton>
      </AlertDialogTrigger>
      <AlertDialogContent>
        <AlertDialogHeader>
          <AlertDialogTitle>Delete this check?</AlertDialogTitle>
          <AlertDialogDescription>
            The results for {addresses(summary.total)} from {formatDate(summary.startedAt)} will be removed from this computer. This cannot be undone.
          </AlertDialogDescription>
        </AlertDialogHeader>
        <AlertDialogFooter>
          <AlertDialogCancel>Keep</AlertDialogCancel>
          <AlertDialogAction variant="destructive" onClick={() => remove(summary.id)}>Delete</AlertDialogAction>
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
