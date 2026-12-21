import type { ReactNode } from "react";
import { HelpTip } from "@/components/hint";
import { Label } from "@/components/ui/label";

type Props = { id?: string; label: string; description?: ReactNode; help?: string; children: ReactNode };

export function SettingRow({ id, label, description, help, children }: Props) {
  return (
    <div className="flex items-center justify-between gap-8 px-5 py-3.5">
      <div className="space-y-0.5">
        <div className="flex items-center gap-1.5">
          <Label htmlFor={id}>{label}</Label>
          {help && <HelpTip about={label.toLowerCase()} text={help} />}
        </div>
        {description && <p className="text-pretty text-xs text-muted-foreground">{description}</p>}
      </div>
      <div className="shrink-0">{children}</div>
    </div>
  );
}
