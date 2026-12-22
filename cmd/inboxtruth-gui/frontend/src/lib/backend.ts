// Typed access to the Go methods and events that Wails puts on `window`.

export type Status = "valid" | "invalid" | "risky" | "unknown";
export type ExportFormat = "csv" | "txt" | "json";
export type Theme = "system" | "light" | "dark";
export type Mode = "fast" | "full";

export type Result = {
  email: string;
  status: Status;
  reason: string;
  flags: { role: boolean; disposable: boolean };
  provider?: string;
  suggestion?: string;
  smtp_reply?: string;
  retryable: boolean;
  checked_at: string;
  duration_ms: number;
};

export type Summary = {
  id: string;
  startedAt: string;
  mode: Mode;
  expected: number;
  hasSource: boolean;
  total: number;
  counts: Partial<Record<Status, number>>;
};

export type Session = { summary: Summary; results: Result[] };
export type Progress = { sessionId: string; results: Result[]; secondsLeft: number };
export type Entries = { addresses: string[]; duplicates: number; unreadable: string[] };
export type Exported = { path: string; hasLostColumns: boolean };
export type Network = { canReachMailServers: boolean; helo: string; hasReverseDNS: boolean; problem: string };
export type Waiting = { sessionId: string; count: number; retryAt: string };

/** The connected mailbox and the message it would send. Address is empty when there is none. */
export type Mailbox = { address: string; problem: string; left: number; limit: number; subject: string; body: string };

export type Settings = {
  theme: Theme;
  exportFormat: ExportFormat;
  keepHistory: boolean;
  sidebarCollapsed: boolean;
  quickOnly: boolean;
  hostname: string;
  sender: string;
  perProvider: number;
  workers: number;
  server: string;
  retryBusy: boolean;
};

export type Info = {
  version: string;
  statuses: Record<Status, string>;
  reasons: Record<string, { title: string; detail: string }>;
  terms: Record<string, string>;
};

type Backend = {
  Info(): Promise<Info>;
  Network(): Promise<Network>;
  RetryNetwork(): Promise<Network>;
  Settings(): Promise<Settings>;
  SaveSettings(settings: Settings): Promise<Settings>;
  ChooseFiles(): Promise<string[]>;
  Inspect(text: string): Promise<Entries>;
  Check(text: string): Promise<Summary>;
  Continue(sessionId: string): Promise<Summary>;
  Recheck(sessionId: string, emails: string[]): Promise<Summary>;
  Confirm(sessionId: string, emails: string[]): Promise<Summary>;
  Mailbox(): Promise<Mailbox>;
  ConnectMailbox(address: string, appPassword: string): Promise<Mailbox>;
  RemoveMailbox(): Promise<Mailbox>;
  Stop(): Promise<void>;
  Sessions(): Promise<Summary[]>;
  OpenSession(id: string): Promise<Session>;
  DeleteSessions(ids: string[]): Promise<void>;
  Export(sessionId: string, emails: string[], format: ExportFormat): Promise<Exported>;
};

type Runtime = {
  EventsOn(event: string, handler: (payload: never) => void): () => void;
  ClipboardSetText(text: string): Promise<boolean>;
  BrowserOpenURL(url: string): void;
  WindowSetSystemDefaultTheme(): void;
  WindowSetLightTheme(): void;
  WindowSetDarkTheme(): void;
  WindowMinimise(): void;
  WindowToggleMaximise(): void;
  WindowIsMaximised(): Promise<boolean>;
  Quit(): void;
};

declare global {
  interface Window {
    go: { main: { App: Backend } };
    runtime: Runtime;
  }
}

export const backend = window.go.main.App;
export const desktop = window.runtime;

export function onEvent<Payload>(event: string, handler: (payload: Payload) => void) {
  return desktop.EventsOn(event, handler as (payload: never) => void);
}

/** Wails rejects with a plain string. */
export function messageOf(error: unknown) {
  const text = error instanceof Error ? error.message : String(error);
  return text.charAt(0).toUpperCase() + text.slice(1);
}
