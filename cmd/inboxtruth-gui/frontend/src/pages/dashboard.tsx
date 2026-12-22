import { ArrowRight, Inbox, MailCheck } from "lucide-react";
import { BreakdownBar } from "@/components/breakdown-bar";
import { ContinueButton } from "@/components/continue-button";
import { HelpTip } from "@/components/hint";
import { Card, EmptyState, Page, PageHeader } from "@/components/layout";
import { Logo } from "@/components/logo";
import { STATUS_LOOK } from "@/components/status";
import { Button } from "@/components/ui/button";
import type { Status, Summary } from "@/lib/backend";
import { MODE_LABELS, STATUSES, STATUS_LABELS, describeProgress, formatDate, formatNumber } from "@/lib/format";
import { useStore } from "@/lib/store";
import { TIPS } from "@/lib/tips";
import { cn } from "@/lib/utils";

const sum = (values: number[]) => values.reduce((total, value) => total + value, 0);

export function DashboardPage() {
  const { info, summaries, goTo } = useStore();
  return (
    <Page>
      <PageHeader
        icon={<Logo size={48} />}
        title={<>InboxTruth <span className="ml-1 text-sm font-normal text-muted-foreground">{info.version}</span></>}
        description="Find out which email addresses exist, without sending an email."
      >
        <Button size="lg" className="px-4" onClick={() => goTo("checker")}><MailCheck /> Start Verification</Button>
      </PageHeader>
      <Totals summaries={summaries} />
      <LatestCheck summary={summaries[0]} />
      <Card title="What the results mean">
        <dl className="divide-y">
          {STATUSES.map((status) => <Meaning key={status} status={status} text={info.statuses[status]} />)}
        </dl>
      </Card>
    </Page>
  );
}

function Totals({ summaries }: { summaries: Summary[] }) {
  const countOf = (status: Status) => sum(summaries.map(({ counts }) => counts[status] ?? 0));
  return (
    <section className="space-y-2">
      <h2 className="flex items-center gap-1.5 text-xs font-medium text-muted-foreground">
        All saved checks <HelpTip about="this total" text={TIPS.totals} />
      </h2>
      <dl className="grid grid-cols-5 divide-x rounded-xl border bg-card shadow-xs">
        <Total label="Total" count={sum(summaries.map(({ total }) => total))} />
        {STATUSES.map((status) => <Total key={status} label={STATUS_LABELS[status]} count={countOf(status)} className={STATUS_LOOK[status].text} />)}
      </dl>
    </section>
  );
}

function Total({ label, count, className }: { label: string; count: number; className?: string }) {
  return (
    <div className="px-5 py-4">
      <dt className={cn("text-xs text-muted-foreground", className)}>{label}</dt>
      <dd className="text-2xl font-semibold tracking-tight tabular-nums">{formatNumber(count)}</dd>
    </div>
  );
}

function LatestCheck({ summary }: { summary?: Summary }) {
  const { open } = useStore();
  if (!summary) {
    return (
      <Card title="Latest check">
        <EmptyState icon={Inbox} title="No checks yet" description="Your latest check will appear here. Paste a list to begin." />
      </Card>
    );
  }
  return (
    <Card title="Latest check">
      <div className="flex items-center gap-6 px-5 py-4">
        <div className="min-w-0 flex-1 space-y-2.5">
          <p><span className="font-medium">{describeProgress(summary)}</span> <span className="text-muted-foreground">· {formatDate(summary.startedAt)} · {MODE_LABELS[summary.mode]}</span></p>
          <BreakdownBar counts={summary.counts} total={summary.total} />
        </div>
        <ContinueButton summary={summary} />
        <Button variant="outline" onClick={() => open(summary.id)}>View results <ArrowRight /></Button>
      </div>
    </Card>
  );
}

function Meaning({ status, text }: { status: Status; text: string }) {
  const { icon: Icon, text: color } = STATUS_LOOK[status];
  return (
    <div className="grid grid-cols-[7rem_minmax(0,1fr)] gap-4 px-5 py-3">
      <dt className={cn("flex items-center gap-2 font-medium", color)}><Icon className="size-4" aria-hidden /> {STATUS_LABELS[status]}</dt>
      <dd className="text-pretty text-muted-foreground">{text}</dd>
    </div>
  );
}
