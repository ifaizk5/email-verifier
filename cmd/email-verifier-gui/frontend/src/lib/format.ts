import type { ExportFormat, Mode, Result, Status } from "./backend";

export const STATUSES: Status[] = ["valid", "invalid", "risky", "unknown"];

export const EXPORT_FORMATS: ExportFormat[] = ["csv", "txt", "json"];

export const STATUS_LABELS: Record<Status, string> = {
  valid: "Valid",
  invalid: "Invalid",
  risky: "Risky",
  unknown: "Unknown",
};

/** An email can only settle an unknown address whose domain accepts mail. */
export const canConfirm = ({ status, provider }: Result) => status === "unknown" && Boolean(provider);

export const MODE_LABELS: Record<Mode, string> = { full: "Full check", fast: "Quick check" };

const numbers = new Intl.NumberFormat();
const dates = new Intl.DateTimeFormat(undefined, { dateStyle: "medium", timeStyle: "short" });

export const formatNumber = (value: number) => numbers.format(value);
export const formatDate = (iso: string) => dates.format(new Date(iso));

export function countOf(count: number, one: string, many: string) {
  return `${formatNumber(count)} ${count === 1 ? one : many}`;
}

export const addresses = (count: number) => countOf(count, "address", "addresses");
