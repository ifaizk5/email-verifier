import { useState, type FormEvent } from "react";
import { toast } from "sonner";
import { Card } from "@/components/layout";
import { SettingRow } from "@/components/setting-row";
import { Button } from "@/components/ui/button";
import { Input } from "@/components/ui/input";
import type { Settings } from "@/lib/backend";
import { useStore } from "@/lib/store";

type Advanced = Pick<Settings, "hostname" | "sender" | "perProvider" | "workers">;

const DEFAULTS: Advanced = { hostname: "", sender: "", perProvider: 1, workers: 20 };

export function AdvancedSettings() {
  const { info, network, settings, saveSettings } = useStore();
  const { hostname, sender, perProvider, workers } = settings;
  const [draft, setDraft] = useState<Advanced>({ hostname, sender, perProvider, workers });
  const change = (changes: Partial<Advanced>) => setDraft({ ...draft, ...changes });
  const save = async (values: Advanced) => {
    if (await saveSettings(values)) toast.success("Settings saved", { description: "They apply to the next check." });
  };
  const submit = (event: FormEvent) => {
    event.preventDefault();
    save(draft);
  };
  const reset = () => {
    setDraft(DEFAULTS);
    save(DEFAULTS);
  };
  return (
    <Card title="Advanced">
      <form onSubmit={submit} noValidate className="divide-y">
        <SettingRow id="hostname" label="Hostname" help={info.terms.hostname}>
          <Input id="hostname" className="w-64" placeholder={network?.helo || "Detected for you"} value={draft.hostname} onChange={(event) => change({ hostname: event.target.value })} />
        </SettingRow>
        <SettingRow id="sender" label="Sender address" help={info.terms.sender}>
          <Input id="sender" className="w-64" placeholder="Not needed" value={draft.sender} onChange={(event) => change({ sender: event.target.value })} />
        </SettingRow>
        <SettingRow id="per-provider" label="Connections per provider" help={info.terms.perProvider}>
          <Input id="per-provider" type="number" min={1} max={5} className="w-20" value={draft.perProvider} onChange={(event) => change({ perProvider: Math.trunc(event.target.valueAsNumber || 0) })} />
        </SettingRow>
        <SettingRow id="workers" label="Addresses at the same time" help={info.terms.workers}>
          <Input id="workers" type="number" min={1} max={100} className="w-20" value={draft.workers} onChange={(event) => change({ workers: Math.trunc(event.target.valueAsNumber || 0) })} />
        </SettingRow>
        <div className="flex justify-end gap-2 px-5 py-3">
          <Button type="button" variant="ghost" onClick={reset}>Use defaults</Button>
          <Button type="submit">Save</Button>
        </div>
      </form>
    </Card>
  );
}
