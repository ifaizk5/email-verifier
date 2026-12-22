import { CircleCheck, CircleQuestionMark, CircleX, TriangleAlert, type LucideIcon } from "lucide-react";
import { Hint } from "@/components/hint";
import type { Status } from "@/lib/backend";
import { STATUS_LABELS } from "@/lib/format";
import { useStore } from "@/lib/store";
import { cn } from "@/lib/utils";

export const STATUS_LOOK: Record<Status, { icon: LucideIcon; text: string; badge: string; bar: string }> = {
  valid: { icon: CircleCheck, text: "text-valid", badge: "bg-valid/10 text-valid", bar: "bg-valid" },
  invalid: { icon: CircleX, text: "text-invalid", badge: "bg-invalid/10 text-invalid", bar: "bg-invalid" },
  risky: { icon: TriangleAlert, text: "text-risky", badge: "bg-risky/10 text-risky", bar: "bg-risky" },
  unknown: { icon: CircleQuestionMark, text: "text-unknown", badge: "bg-unknown/12 text-unknown", bar: "bg-unknown" },
};

export function StatusBadge({ status }: { status: Status }) {
  const { info } = useStore();
  const { icon: Icon, badge } = STATUS_LOOK[status];
  return (
    <Hint text={info.statuses[status]}>
      <span tabIndex={0} className={cn("inline-flex items-center gap-1 rounded-md px-1.5 py-0.5 text-xs font-medium outline-none focus-visible:ring-3 focus-visible:ring-ring/50", badge)}>
        <Icon className="size-3.5" aria-hidden />
        {STATUS_LABELS[status]}
      </span>
    </Hint>
  );
}
