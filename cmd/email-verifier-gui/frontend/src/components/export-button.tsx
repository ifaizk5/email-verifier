import { Download } from "lucide-react";
import { useState } from "react";
import { Hint } from "@/components/hint";
import { Button } from "@/components/ui/button";
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from "@/components/ui/select";
import type { ExportFormat } from "@/lib/backend";
import { EXPORT_FORMATS } from "@/lib/format";
import { useStore } from "@/lib/store";
import { TIPS } from "@/lib/tips";

type Props = { hint: string; isDisabled: boolean; onExport(format: ExportFormat): Promise<void> };

export function ExportButton({ hint, isDisabled, onExport }: Props) {
  const { settings } = useStore();
  const [format, setFormat] = useState(settings.exportFormat);
  const [isSaving, setSaving] = useState(false);
  const save = async () => {
    setSaving(true);
    await onExport(format);
    setSaving(false);
  };
  return (
    <div className="flex">
      <Hint text={hint}>
        <Button variant="outline" className="rounded-r-none" disabled={isDisabled || isSaving} onClick={save}><Download /> Export</Button>
      </Hint>
      <Select value={format} onValueChange={(value) => setFormat(value as ExportFormat)}>
        <Hint text={TIPS.exportFormat}>
          <SelectTrigger aria-label="Export format" className="-ml-px rounded-l-none"><SelectValue /></SelectTrigger>
        </Hint>
        <SelectContent position="popper" align="end">
          {EXPORT_FORMATS.map((option) => <SelectItem key={option} value={option}>{option.toUpperCase()}</SelectItem>)}
        </SelectContent>
      </Select>
    </div>
  );
}
