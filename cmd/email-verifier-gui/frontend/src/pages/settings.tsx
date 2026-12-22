import { RefreshCw } from "lucide-react";
import { AdvancedSettings } from "@/components/advanced-settings";
import { Card, Page, PageHeader } from "@/components/layout";
import { MailboxSetting } from "@/components/mailbox-setting";
import { ServerSetting } from "@/components/server-setting";
import { SettingRow } from "@/components/setting-row";
import { Button } from "@/components/ui/button";
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from "@/components/ui/select";
import { Switch } from "@/components/ui/switch";
import type { ExportFormat, Theme } from "@/lib/backend";
import { EXPORT_FORMATS } from "@/lib/format";
import { useStore } from "@/lib/store";
import { TIPS } from "@/lib/tips";

const THEMES: Record<Theme, string> = { system: "Same as Windows", light: "Light", dark: "Dark" };

export function SettingsPage() {
  return (
    <Page>
      <PageHeader title="Settings" description="Everything is already set up. Change these only if you want to." />
      <GeneralSettings />
      <NetworkSettings />
      <MailboxSetting />
      <AdvancedSettings />
    </Page>
  );
}

function GeneralSettings() {
  const { settings, saveSettings } = useStore();
  return (
    <Card title="General">
      <div className="divide-y">
        <SettingRow id="theme" label="Theme">
          <Select value={settings.theme} onValueChange={(theme) => saveSettings({ theme: theme as Theme })}>
            <SelectTrigger id="theme" className="w-44"><SelectValue /></SelectTrigger>
            <SelectContent position="popper">
              {Object.entries(THEMES).map(([theme, label]) => <SelectItem key={theme} value={theme}>{label}</SelectItem>)}
            </SelectContent>
          </Select>
        </SettingRow>
        <SettingRow id="export-format" label="Export format" description="Chosen first when you export. You can change it each time." help={TIPS.exportFormat}>
          <Select value={settings.exportFormat} onValueChange={(format) => saveSettings({ exportFormat: format as ExportFormat })}>
            <SelectTrigger id="export-format" className="w-44"><SelectValue /></SelectTrigger>
            <SelectContent position="popper">
              {EXPORT_FORMATS.map((format) => <SelectItem key={format} value={format}>{format.toUpperCase()}</SelectItem>)}
            </SelectContent>
          </Select>
        </SettingRow>
        <SettingRow id="keep-history" label="Save checks in History" description={TIPS.keepHistory}>
          <Switch id="keep-history" checked={settings.keepHistory} onCheckedChange={(keepHistory) => saveSettings({ keepHistory })} />
        </SettingRow>
      </div>
    </Card>
  );
}

function NetworkSettings() {
  const { info, network, settings, saveSettings, retryNetwork } = useStore();
  const canReach = network?.canReachMailServers;
  const connection = canReach ? "Mail servers can be reached" : "Mail servers cannot be reached";
  const isFull = canReach && !settings.quickOnly;
  const isDetecting = !network && !settings.quickOnly;
  const isStopped = Boolean(network?.problem) && !settings.quickOnly;
  const kinds = [
    [isDetecting, "Checking…"],
    [isStopped, "Waiting for your server"],
    [isFull, "Full check"],
  ] as const;
  const kind = kinds.find(([applies]) => applies)?.[1] ?? "Quick check";
  return (
    <Card title="Network">
      <div className="divide-y">
        <SettingRow label="Connection" description={network ? connection : "Checking…"} help={info.terms.port25}>
          <Button variant="outline" disabled={!network} onClick={retryNetwork}><RefreshCw className={network ? "" : "animate-spin"} /> Retry</Button>
        </SettingRow>
        <ServerSetting />
        <SettingRow label="Kind of check" help={isFull ? info.terms.fullCheck : info.terms.quickCheck}>
          <span className="text-muted-foreground">{kind}</span>
        </SettingRow>
        <SettingRow label="Detected name" help={info.terms.hostname}>
          <span data-selectable className="font-mono text-xs text-muted-foreground">{network ? network.helo || "Not detected" : "Checking…"}</span>
        </SettingRow>
        <SettingRow id="retry-busy" label="Check busy mail servers again" description={TIPS.retryBusy}>
          <Switch id="retry-busy" checked={settings.retryBusy} onCheckedChange={(retryBusy) => saveSettings({ retryBusy })} />
        </SettingRow>
        <SettingRow id="quick-only" label="Always use the quick check" description={info.terms.quickCheck}>
          <Switch id="quick-only" checked={settings.quickOnly} onCheckedChange={(quickOnly) => saveSettings({ quickOnly })} />
        </SettingRow>
      </div>
    </Card>
  );
}
