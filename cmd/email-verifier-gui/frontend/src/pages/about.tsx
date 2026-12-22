import { ExternalLink } from "lucide-react";
import { Card, Page, PageHeader } from "@/components/layout";
import { Logo } from "@/components/logo";
import { Button } from "@/components/ui/button";
import { desktop } from "@/lib/backend";
import { useStore } from "@/lib/store";

const REPOSITORY = "https://github.com/ifaizk5/email-verifier";
const TERMS = [["smtp", "SMTP"], ["dns", "DNS"], ["mx", "MX record"], ["tls", "TLS"], ["port25", "Port 25"]];

export function AboutPage() {
  const { info } = useStore();
  const facts = [
    ["Version", info.version],
    ["Built with", "Go, Wails, React and TypeScript"],
    ["License", "MIT License. Copyright (c) 2026 ifaizk5"],
  ];
  return (
    <Page>
      <PageHeader icon={<Logo size={48} />} title="About Email Verifier" description="Checks whether an email address exists by asking its mail server. Checks never send an email.">
        <Button variant="outline" onClick={() => desktop.BrowserOpenURL(REPOSITORY)}>Source on GitHub <ExternalLink /></Button>
      </PageHeader>
      <Card><FactList facts={facts} /></Card>
      <Card title="Words you may see"><FactList facts={TERMS.map(([key, name]) => [name, info.terms[key]])} /></Card>
    </Page>
  );
}

function FactList({ facts }: { facts: string[][] }) {
  return (
    <dl className="divide-y">
      {facts.map(([name, text]) => (
        <div key={name} className="grid grid-cols-[7rem_minmax(0,1fr)] gap-4 px-5 py-3">
          <dt className="font-medium">{name}</dt>
          <dd data-selectable className="text-pretty text-muted-foreground">{text}</dd>
        </div>
      ))}
    </dl>
  );
}
