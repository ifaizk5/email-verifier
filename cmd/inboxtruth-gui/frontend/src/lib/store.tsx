import { createContext, use, useCallback, useEffect, useMemo, useState, type ReactNode } from "react";
import { toast } from "sonner";
import {
  backend, messageOf, onEvent,
  type Entries, type Info, type Mailbox, type Network, type Progress, type Result, type Session, type Settings, type Summary, type Waiting,
} from "./backend";
import { addresses, canContinue, countOf } from "./format";

export type Page = "dashboard" | "checker" | "history" | "settings" | "about";
export type Run = { sessionId: string; done: number; expected: number; latest: string; secondsLeft?: number; waiting?: Waiting; isEmailing?: boolean };

const NO_ENTRIES: Entries = { addresses: [], duplicates: 0, unreadable: [] };
const INSPECT_DELAY_MS = 200;

type Store = {
  info: Info;
  settings: Settings;
  network: Network | null;
  mailbox: Mailbox | null;
  summaries: Summary[];
  page: Page;
  draft: string;
  entries: Entries;
  isEditing: boolean;
  isStarting: boolean;
  live: Session | null;
  opened: Session | null;
  run: Run | null;
  goTo(page: Page): void;
  setDraft(text: string): void;
  setEditing(isEditing: boolean): void;
  startNewList(): void;
  check(): Promise<void>;
  continueCheck(summary: Summary): Promise<void>;
  recheck(sessionId: string, emails: string[]): Promise<void>;
  confirmByEmail(sessionId: string, emails: string[]): Promise<void>;
  open(id: string): Promise<void>;
  close(): void;
  remove(ids: string[]): Promise<void>;
  saveSettings(changes: Partial<Settings>): Promise<boolean>;
  retryNetwork(): Promise<void>;
  connectServer(server: string): Promise<void>;
  connectMailbox(address: string, appPassword: string): Promise<void>;
  removeMailbox(): Promise<void>;
};

const StoreContext = createContext<Store | null>(null);

export function useStore() {
  const store = use(StoreContext);
  if (!store) throw new Error("useStore needs a StoreProvider");
  return store;
}

/** Replaces results for known addresses and adds the rest. */
function merge(session: Session | null, { sessionId, results }: Progress): Session | null {
  if (session?.summary.id !== sessionId) return session;
  const fresh = new Map(results.map((result) => [result.email, result]));
  const kept = session.results.map((result) => {
    const newer = fresh.get(result.email);
    fresh.delete(result.email);
    return newer ?? result;
  });
  const merged = fresh.size > 0 ? [...kept, ...fresh.values()] : kept;
  return { summary: { ...session.summary, total: merged.length }, results: merged };
}

/** Tells whether full checks work now. The details are in Settings and next to the list. */
function announceNetwork({ canReachMailServers, problem }: Network) {
  if (problem) toast.error("Your server could not be used", { description: "Settings shows the reason." });
  else if (canReachMailServers) toast.success("Full check is available");
  else toast.warning("Mail servers cannot be reached", { description: "Quick check will be used." });
}

const withSummary = (session: Session | null, summary: Summary) =>
  session?.summary.id === summary.id ? { ...session, summary } : session;

function announce(summary: Summary, checked: number, expected: number) {
  if (checked < expected) {
    toast.info(`Stopped after ${addresses(checked)}`, { description: "The results so far are kept." + (canContinue(summary) ? " You can continue later." : "") });
    return;
  }
  toast.success("Check finished", { description: `${addresses(checked)} checked, ${summary.counts.valid ?? 0} valid in this list.` });
}

export function StoreProvider({ info, initialSettings, children }: { info: Info; initialSettings: Settings; children: ReactNode }) {
  const [settings, setSettings] = useState(initialSettings);
  const [network, setNetwork] = useState<Network | null>(null);
  const [mailbox, setMailbox] = useState<Mailbox | null>(null);
  const [summaries, setSummaries] = useState<Summary[]>([]);
  const [page, goTo] = useState<Page>("dashboard");
  const [draft, setDraft] = useState("");
  const [entries, setEntries] = useState(NO_ENTRIES);
  const [isEditing, setEditing] = useState(true);
  const [isStarting, setStarting] = useState(false);
  const [live, setLive] = useState<Session | null>(null);
  const [opened, setOpened] = useState<Session | null>(null);
  const [run, setRun] = useState<Run | null>(null);

  const refreshSummaries = useCallback(async () => setSummaries(await backend.Sessions()), []);

  useEffect(() => {
    backend.Network().then((found) => {
      setNetwork(found);
      if (!found.canReachMailServers) announceNetwork(found);
    });
    backend.Mailbox().then(setMailbox);
    refreshSummaries();
  }, [refreshSummaries]);

  useEffect(() => {
    const stopStarted = onEvent<Summary>("started", (summary) => {
      setLive({ summary, results: [] });
      setRun({ sessionId: summary.id, done: 0, expected: summary.expected, latest: "" });
      setEditing(false);
    });
    const stopResults = onEvent<Progress>("results", (progress) => {
      setLive((session) => merge(session, progress));
      setOpened((session) => merge(session, progress));
      setRun((current) => current && {
        ...current,
        // Second checks of busy servers were already counted.
        done: Math.min(current.done + progress.results.length, current.expected),
        latest: (progress.results.at(-1) as Result).email,
        secondsLeft: progress.secondsLeft,
        waiting: undefined,
      });
    });
    const stopWaiting = onEvent<Waiting>("waiting", (waiting) => setRun((current) => current && { ...current, waiting }));
    const stopUnsaved = onEvent<string>("unsaved", (problem) => toast.warning("Progress is not being saved", {
      id: "unsaved", description: `Keep the app open until the check ends. ${problem}`,
    }));
    return () => {
      stopStarted();
      stopUnsaved();
      stopWaiting();
      stopResults();
    };
  }, []);

  useEffect(() => {
    let isCurrent = true;
    const timer = setTimeout(async () => {
      try {
        const found = await backend.Inspect(draft);
        if (isCurrent) setEntries(found);
      } catch (error) {
        toast.error("This list could not be read", { description: messageOf(error) });
      }
    }, INSPECT_DELAY_MS);
    return () => {
      isCurrent = false;
      clearTimeout(timer);
    };
  }, [draft]);

  const finish = useCallback(async (summary: Summary) => {
    setLive((session) => withSummary(session, summary));
    setOpened((session) => withSummary(session, summary));
    await refreshSummaries();
  }, [refreshSummaries]);

  const check = useCallback(async () => {
    setStarting(true);
    try {
      const summary = await backend.Check(draft);
      await finish(summary);
      announce(summary, summary.total, summary.expected);
    } catch (error) {
      toast.error("The check could not be completed", { description: messageOf(error) });
    } finally {
      setStarting(false);
      setRun(null);
    }
  }, [draft, finish]);

  const continueCheck = useCallback(async ({ id, total, expected }: Summary) => {
    setRun({ sessionId: id, done: total, expected, latest: "" });
    try {
      setOpened(await backend.OpenSession(id));
      goTo("history");
      const summary = await backend.Continue(id);
      await finish(summary);
      announce(summary, summary.total, summary.expected);
    } catch (error) {
      toast.error("This check could not continue", { description: messageOf(error) });
    } finally {
      setRun(null);
    }
  }, [finish]);

  const recheck = useCallback(async (sessionId: string, emails: string[]) => {
    setRun({ sessionId, done: 0, expected: emails.length, latest: "" });
    try {
      await finish(await backend.Recheck(sessionId, emails));
      toast.success("Recheck finished");
    } catch (error) {
      toast.error("The recheck could not be completed", { description: messageOf(error) });
    } finally {
      setRun(null);
    }
  }, [finish]);

  const confirmByEmail = useCallback(async (sessionId: string, emails: string[]) => {
    setRun({ sessionId, done: 0, expected: emails.length, latest: "", isEmailing: true });
    try {
      await finish(await backend.Confirm(sessionId, emails));
      toast.success("Confirming finished");
    } catch (error) {
      toast.error("Not every address was confirmed", { description: messageOf(error) });
      await refreshSummaries(); // Some answers may have arrived before the problem.
    } finally {
      setMailbox(await backend.Mailbox());
      setRun(null);
    }
  }, [finish, refreshSummaries]);

  const open = useCallback(async (id: string) => {
    try {
      setOpened(await backend.OpenSession(id));
      goTo("history");
    } catch (error) {
      toast.error("This check could not be opened", { description: messageOf(error) });
    }
  }, []);

  const remove = useCallback(async (ids: string[]) => {
    try {
      await backend.DeleteSessions(ids);
      toast.success(`${countOf(ids.length, "check", "checks")} deleted`);
    } catch (error) {
      toast.error("Not everything was deleted", { description: messageOf(error) });
    }
    setOpened((session) => (session && ids.includes(session.summary.id) ? null : session));
    await refreshSummaries();
  }, [refreshSummaries]);

  const saveSettings = useCallback(async (changes: Partial<Settings>) => {
    try {
      setSettings(await backend.SaveSettings({ ...settings, ...changes }));
      return true;
    } catch (error) {
      toast.error("Settings were not saved", { description: messageOf(error) });
      return false;
    }
  }, [settings]);

  const retryNetwork = useCallback(async () => {
    setNetwork(null);
    const found = await backend.RetryNetwork();
    setNetwork(found);
    announceNetwork(found);
  }, []);

  const connectServer = useCallback(async (server: string) => {
    if (await saveSettings({ server })) await retryNetwork();
  }, [saveSettings, retryNetwork]);

  const connectMailbox = useCallback(async (address: string, appPassword: string) => {
    try {
      setMailbox(await backend.ConnectMailbox(address, appPassword));
      toast.success("Mailbox connected", { description: "Nothing was sent." });
    } catch (error) {
      toast.error("The mailbox was not connected", { description: messageOf(error) });
    }
  }, []);

  const removeMailbox = useCallback(async () => {
    try {
      setMailbox(await backend.RemoveMailbox());
      toast.success("Mailbox removed", { description: "You can also delete the app password in your Google account." });
    } catch (error) {
      toast.error("The mailbox was not removed", { description: messageOf(error) });
    }
  }, []);

  const store = useMemo<Store>(() => ({
    info, settings, network, mailbox, summaries, page, draft, entries, isEditing, isStarting, live, opened, run,
    goTo, setDraft, setEditing, check, continueCheck, recheck, confirmByEmail, open, remove, saveSettings, retryNetwork, connectServer,
    connectMailbox, removeMailbox,
    startNewList: () => {
      setDraft("");
      setEditing(true);
      goTo("checker");
    },
    close: () => setOpened(null),
  }), [info, settings, network, mailbox, summaries, page, draft, entries, isEditing, isStarting, live, opened, run,
    check, continueCheck, recheck, confirmByEmail, open, remove, saveSettings, retryNetwork, connectServer, connectMailbox, removeMailbox]);

  return <StoreContext value={store}>{children}</StoreContext>;
}
