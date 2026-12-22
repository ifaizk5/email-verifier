import { Copy, RefreshCw, Search, Send } from "lucide-react";
import { ExportButton } from "@/components/export-button";
import { Hint } from "@/components/hint";
import { Button } from "@/components/ui/button";
import { Input } from "@/components/ui/input";
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from "@/components/ui/select";
import { copyAddresses } from "@/lib/clipboard";
import { exportAddresses } from "@/lib/export";
import { canConfirm, formatNumber } from "@/lib/format";
import { TIPS } from "@/lib/tips";
import type { RowActions } from "./result-row";
import type { ResultsTable } from "./use-results-table";

const ANY_PROVIDER = "any";

type Props = { table: ResultsTable; sessionId: string; providers: string[]; actions?: RowActions };

/** Copy and recheck use the ticked rows, or every visible row when none is ticked. Emails go only to ticked rows. */
export function ResultsToolbar({ table, sessionId, providers, actions }: Props) {
  const rows = table.getRowModel().rows;
  const selected = rows.filter((row) => row.getIsSelected());
  const isSelecting = selected.length > 0;
  const chosen = isSelecting ? selected : rows;
  const unknown = chosen.filter((row) => row.original.status === "unknown").map((row) => row.id);
  const confirmable = selected.filter((row) => canConfirm(row.original)).map((row) => row.id);
  return (
    <div className="flex flex-wrap items-center gap-2">
      <SearchBox table={table} />
      <ProviderFilter table={table} providers={providers} />
      <div className="ml-auto flex items-center gap-2">
        {actions && confirmable.length > 0 && (
          <Hint text={TIPS.confirm}>
            <Button variant="outline" onClick={() => actions.onConfirm(confirmable)}><Send /> Confirm {formatNumber(confirmable.length)} by email</Button>
          </Hint>
        )}
        {actions && unknown.length > 0 && (
          <Hint text={TIPS.recheckUnknown}>
            <Button variant="outline" onClick={() => actions.onRecheck(unknown)}><RefreshCw /> Recheck {formatNumber(unknown.length)} unknown</Button>
          </Hint>
        )}
        <Hint text={isSelecting ? TIPS.copySelected : TIPS.copyVisible}>
          <Button variant="outline" disabled={rows.length === 0} onClick={() => copyAddresses(chosen.map((row) => row.id))}>
            <Copy /> {isSelecting ? `Copy ${formatNumber(selected.length)} selected` : "Copy filtered"}
          </Button>
        </Hint>
        <ExportButton
          hint={TIPS.exportVisible}
          isDisabled={rows.length === 0}
          onExport={(format) => exportAddresses(sessionId, rows.map((row) => row.id), format)}
        />
      </div>
    </div>
  );
}

function SearchBox({ table }: { table: ResultsTable }) {
  const column = table.getColumn("email");
  return (
    <Hint text={TIPS.search}>
      <div className="relative w-56">
        <Search className="pointer-events-none absolute top-2 left-2.5 size-4 text-muted-foreground" aria-hidden />
        <Input
          type="search"
          aria-label="Search addresses"
          placeholder="Search addresses"
          className="pl-8"
          value={(column?.getFilterValue() as string | undefined) ?? ""}
          onChange={(event) => column?.setFilterValue(event.target.value)}
        />
      </div>
    </Hint>
  );
}

function ProviderFilter({ table, providers }: { table: ResultsTable; providers: string[] }) {
  const column = table.getColumn("provider");
  return (
    <Select
      value={(column?.getFilterValue() as string | undefined) ?? ANY_PROVIDER}
      onValueChange={(provider) => column?.setFilterValue(provider === ANY_PROVIDER ? undefined : provider)}
    >
      <SelectTrigger aria-label="Filter by provider" className="max-w-44"><SelectValue /></SelectTrigger>
      <SelectContent position="popper">
        <SelectItem value={ANY_PROVIDER}>All providers</SelectItem>
        {providers.map((provider) => <SelectItem key={provider} value={provider}>{provider}</SelectItem>)}
      </SelectContent>
    </Select>
  );
}
