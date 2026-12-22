import { ExternalLink, LoaderCircle } from "lucide-react";
import { useState, type FormEvent } from "react";
import { Card } from "@/components/layout";
import { SettingRow } from "@/components/setting-row";
import { Button } from "@/components/ui/button";
import { Input } from "@/components/ui/input";
import { desktop, type Mailbox } from "@/lib/backend";
import { useStore } from "@/lib/store";

const APP_PASSWORDS = "https://myaccount.google.com/apppasswords";

/** Connects the Gmail address that "Confirm by email" sends from. */
export function MailboxSetting() {
  const { info, mailbox } = useStore();
  if (!mailbox) return null;
  return (
    <Card title="Confirm by email">
      <div className="divide-y">
        <p className="px-5 py-3.5 text-pretty text-xs text-muted-foreground">
          {info.terms.confirm} Normal checks never send an email, and the app only sends when you press the button.
        </p>
        {mailbox.problem && <p role="alert" data-selectable className="px-5 py-3 text-xs text-invalid">{mailbox.problem}</p>}
        {mailbox.address ? <ConnectedMailbox mailbox={mailbox} /> : <MailboxForm />}
      </div>
    </Card>
  );
}

function ConnectedMailbox({ mailbox }: { mailbox: Mailbox }) {
  const { run, removeMailbox } = useStore();
  return (
    <SettingRow label="Connected mailbox" description={`${mailbox.left} of ${mailbox.limit} addresses left for the next 24 hours.`}>
      <div className="flex items-center gap-3">
        <span data-selectable className="text-muted-foreground">{mailbox.address}</span>
        <Button variant="outline" disabled={run !== null} onClick={removeMailbox}>Remove</Button>
      </div>
    </SettingRow>
  );
}

function MailboxForm() {
  const { info, connectMailbox } = useStore();
  const [address, setAddress] = useState("");
  const [password, setPassword] = useState("");
  const [isSaving, setSaving] = useState(false);
  const submit = async (event: FormEvent) => {
    event.preventDefault();
    setSaving(true);
    await connectMailbox(address, password);
    setSaving(false);
  };
  return (
    <form onSubmit={submit} className="divide-y" noValidate>
      <SettingRow id="mailbox-address" label="Gmail address" description="Use a separate account for this, not your main one.">
        <Input id="mailbox-address" type="email" className="w-64" placeholder="name@gmail.com" autoComplete="off" spellCheck={false} value={address} onChange={(event) => setAddress(event.target.value)} />
      </SettingRow>
      <SettingRow id="mailbox-password" label="App password" help={info.terms.appPassword} description="Saved encrypted on this computer. It is sent only to Google.">
        <Input id="mailbox-password" type="password" className="w-64" placeholder="16 letters from Google" autoComplete="off" value={password} onChange={(event) => setPassword(event.target.value)} />
      </SettingRow>
      <div className="flex justify-end gap-2 px-5 py-3">
        <Button type="button" variant="ghost" onClick={() => desktop.BrowserOpenURL(APP_PASSWORDS)}>Create an app password <ExternalLink /></Button>
        <Button type="submit" disabled={isSaving || !address.trim() || !password.trim()}>
          {isSaving && <LoaderCircle className="animate-spin" />} Connect
        </Button>
      </div>
    </form>
  );
}
