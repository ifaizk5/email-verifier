import { Play } from "lucide-react";
import { Hint } from "@/components/hint";
import { Button } from "@/components/ui/button";
import type { Summary } from "@/lib/backend";
import { canContinue } from "@/lib/format";
import { useStore } from "@/lib/store";
import { TIPS } from "@/lib/tips";

/** Shown only for a check that was stopped, or cut off when the app closed. */
export function ContinueButton({ summary }: { summary: Summary }) {
  const { run, continueCheck } = useStore();
  if (!canContinue(summary) || run?.sessionId === summary.id) return null;
  return (
    <Hint text={TIPS.continueCheck}>
      <Button disabled={run !== null} onClick={() => continueCheck(summary)}><Play /> Continue</Button>
    </Hint>
  );
}
