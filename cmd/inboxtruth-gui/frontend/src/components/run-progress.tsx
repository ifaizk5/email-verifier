import { Square } from "lucide-react";
import { Hint } from "@/components/hint";
import { Button } from "@/components/ui/button";
import { Progress } from "@/components/ui/progress";
import { backend } from "@/lib/backend";
import { addresses, formatNumber, formatTimeLeft } from "@/lib/format";
import type { Run } from "@/lib/store";
import { TIPS } from "@/lib/tips";

function describe({ latest, waiting, isEmailing }: Run) {
  if (isEmailing) return "Email sent. Watching your mailbox for bounces, which takes several minutes.";
  if (waiting) {
    const time = new Date(waiting.retryAt).toLocaleTimeString([], { hour: "numeric", minute: "2-digit" });
    return `${addresses(waiting.count)} at busy mail servers. Checking again at ${time}.`;
  }
  return latest ? `Last checked: ${latest}` : "Contacting mail servers…";
}

function explain({ waiting, isEmailing }: Run) {
  if (isEmailing) return TIPS.confirming;
  return waiting ? TIPS.waiting : TIPS.sameProvider;
}

function stopTip({ waiting, isEmailing }: Run) {
  if (isEmailing) return TIPS.stopConfirming;
  return waiting ? TIPS.finishNow : TIPS.stop;
}

export function RunProgress({ run }: { run: Run }) {
  const percentage = Math.floor((run.done / run.expected) * 100);
  const timeLeft = run.secondsLeft && !run.waiting ? ` · ${formatTimeLeft(run.secondsLeft)}` : "";
  return (
    <div className="flex items-center gap-4 rounded-xl border bg-card px-4 py-3 shadow-xs">
      <div className="min-w-0 flex-1 space-y-2">
        <div className="flex justify-between gap-4 text-xs">
          <span className="truncate">{describe(run)}</span>
          <span className="shrink-0 text-muted-foreground tabular-nums">
            {formatNumber(run.done)} done, {formatNumber(run.expected - run.done)} left · {percentage}%{timeLeft}
          </span>
        </div>
        <Progress value={percentage} aria-label="Check progress" />
        <p className="text-xs text-muted-foreground">{explain(run)}</p>
      </div>
      <Hint text={stopTip(run)}>
        <Button variant="outline" onClick={() => backend.Stop()}><Square /> {run.waiting ? "Finish now" : "Stop"}</Button>
      </Hint>
    </div>
  );
}
