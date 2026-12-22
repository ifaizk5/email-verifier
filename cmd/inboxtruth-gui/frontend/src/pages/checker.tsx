import { LoaderCircle, MailCheck, Plus, RefreshCw } from "lucide-react";
import { ContinueButton } from "@/components/continue-button";
import { Hint } from "@/components/hint";
import { PageHeader } from "@/components/layout";
import { ListInput, ListSummary } from "@/components/list-input";
import { NetworkBadge } from "@/components/network-badge";
import { ResultsView } from "@/components/results/results-view";
import { Button } from "@/components/ui/button";
import type { Session } from "@/lib/backend";
import { MODE_LABELS } from "@/lib/format";
import { useStore } from "@/lib/store";
import { TIPS } from "@/lib/tips";

export function CheckerPage() {
  const { live, isEditing } = useStore();
  return (
    <div className="flex h-full flex-col gap-5 px-8 py-7">
      {live && !isEditing ? <LiveResults session={live} /> : <NewList />}
    </div>
  );
}

function NewList() {
  const { live, entries, run, isStarting, check, setEditing } = useStore();
  const isBusy = isStarting || run !== null;
  return (
    <>
      <PageHeader title="Email Checker" description="Paste addresses in any layout. Names, commas and extra columns are fine.">
        {live && <Button variant="ghost" onClick={() => setEditing(false)}>Back to results</Button>}
        <NetworkBadge />
      </PageHeader>
      <NetworkNotice />
      <ListInput />
      <div className="flex items-center justify-between gap-4">
        <ListSummary />
        <Button size="lg" className="px-5" disabled={isBusy || entries.addresses.length === 0} onClick={check}>
          {isBusy ? <LoaderCircle className="animate-spin" /> : <MailCheck />}
          {isBusy ? "Checking…" : "Check Emails"}
        </Button>
      </div>
    </>
  );
}

function NetworkNotice() {
  const { info, network, settings, retryNetwork } = useStore();
  if (!network || network.canReachMailServers || settings.quickOnly) return null;
  const place = settings.server ? "Your server" : "This network";
  return (
    <div role="status" className="flex items-center justify-between gap-4 rounded-xl border border-risky/40 bg-risky/5 px-4 py-3">
      <p className="text-pretty">
        <span className="font-medium">{network.problem ? "Your server is not connected." : "Quick check will be used."}</span>{" "}
        {network.problem ? "Fix or remove it in Settings before checking." : `${place} cannot reach mail servers. ${info.terms.quickCheck}`}
      </p>
      <Hint text={TIPS.retryNetwork}>
        <Button variant="outline" onClick={retryNetwork}><RefreshCw /> Try again</Button>
      </Hint>
    </div>
  );
}

function LiveResults({ session }: { session: Session }) {
  const { info, run, setEditing, startNewList } = useStore();
  const isFull = session.summary.mode === "full";
  return (
    <>
      <PageHeader title="Results" description={`${MODE_LABELS[session.summary.mode]}. ${isFull ? info.terms.fullCheck : info.terms.quickCheck}`}>
        <ContinueButton summary={session.summary} />
        <Button variant="ghost" onClick={() => setEditing(true)}>Edit list</Button>
        <Button disabled={run !== null} onClick={startNewList}><Plus /> New list</Button>
      </PageHeader>
      <ResultsView key={session.summary.id} session={session} />
    </>
  );
}
