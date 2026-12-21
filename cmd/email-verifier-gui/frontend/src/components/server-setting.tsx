import { LoaderCircle } from "lucide-react";
import { useState, type FormEvent } from "react";
import { SettingRow } from "@/components/setting-row";
import { Button } from "@/components/ui/button";
import { Input } from "@/components/ui/input";
import type { Network } from "@/lib/backend";
import { useStore } from "@/lib/store";

// The label already says this part.
const PREFIX = "your server could not be used: ";

function describe(server: string, network: Network | null) {
  if (!server) return "Optional. Use it when mail servers refuse your home connection.";
  if (!network) return "Connecting…";
  if (network.problem) return `Not connected: ${network.problem.replace(PREFIX, "")}.`;
  if (!network.canReachMailServers) return "Connected, but it cannot reach mail servers. Its host may block port 25, or its SSH settings may block forwarding.";
  if (!network.hasReverseDNS) return "Connected. Its IP address has no matching name, so some mail servers may still refuse. Set reverse DNS at its host.";
  return "Connected. Mail servers now see your server instead of this computer.";
}

/** Lets full checks start from a server the user rents, instead of this computer. */
export function ServerSetting() {
  const { info, network, run, settings, connectServer } = useStore();
  const [draft, setDraft] = useState(settings.server);
  const [isSaving, setSaving] = useState(false);
  const save = async (server: string) => {
    setSaving(true);
    await connectServer(server);
    setSaving(false);
  };
  const submit = (event: FormEvent) => {
    event.preventDefault();
    save(draft);
  };
  const remove = () => {
    setDraft("");
    save("");
  };
  const isBusy = isSaving || run !== null;
  return (
    <SettingRow id="server" label="Your own server" help={info.terms.server} description={<span role="status" data-selectable>{describe(settings.server, network)}</span>}>
      <form onSubmit={submit} className="flex gap-2">
        <Input id="server" className="w-56" placeholder="user@verify.example.com" spellCheck={false} autoComplete="off" value={draft} onChange={(event) => setDraft(event.target.value)} />
        {settings.server && <Button type="button" variant="ghost" disabled={isBusy} onClick={remove}>Remove</Button>}
        <Button type="submit" variant="outline" disabled={isBusy || !draft.trim()}>
          {isSaving && <LoaderCircle className="animate-spin" />} Connect
        </Button>
      </form>
    </SettingRow>
  );
}
