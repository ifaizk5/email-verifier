import { useVirtualizer } from "@tanstack/react-virtual";
import { ArrowDown, ArrowUp, ArrowUpDown, SearchX } from "lucide-react";
import { useRef, useState } from "react";
import { HelpTip, Hint } from "@/components/hint";
import { EmptyState } from "@/components/layout";
import { Checkbox } from "@/components/ui/checkbox";
import { useStore } from "@/lib/store";
import { TIPS } from "@/lib/tips";
import { cn } from "@/lib/utils";
import { ResultRowView, ROW_GRID, WIDE_ONLY } from "./result-row";
import type { ResultsTable } from "./use-results-table";

const ROW_HEIGHT = 40;
const ARIA_SORT = { asc: "ascending", desc: "descending" } as const;
const SORT_ICONS = { asc: ArrowUp, desc: ArrowDown };

type Props = { table: ResultsTable; isRunning: boolean; onRecheck?(email: string): void };

/** Draws only the rows on screen, so long lists stay fast. */
export function ResultsTableView({ table, isRunning, onRecheck }: Props) {
  const scroller = useRef<HTMLDivElement>(null);
  const [openEmail, setOpenEmail] = useState<string>();
  const rows = table.getRowModel().rows;
  const virtualizer = useVirtualizer({
    count: rows.length,
    getScrollElement: () => scroller.current,
    estimateSize: () => ROW_HEIGHT,
    getItemKey: (index) => rows[index].id,
    overscan: 10,
  });
  return (
    <div ref={scroller} role="table" aria-label="Results" aria-rowcount={rows.length + 1} className="min-h-0 flex-1 overflow-y-auto rounded-xl border bg-card shadow-xs">
      <HeaderRow table={table} />
      {rows.length === 0 && !isRunning && (
        <EmptyState icon={SearchX} title="Nothing to show" description="No address matches. Clear the search or choose another filter." />
      )}
      <div role="rowgroup" className="relative" style={{ height: virtualizer.getTotalSize() }}>
        {virtualizer.getVirtualItems().map((item) => {
          const row = rows[item.index];
          const isOpen = openEmail === row.id;
          return (
            <div
              key={item.key}
              ref={virtualizer.measureElement}
              data-index={item.index}
              role="row"
              aria-rowindex={item.index + 2}
              className="absolute inset-x-0 border-b"
              style={{ transform: `translateY(${item.start}px)` }}
            >
              <ResultRowView row={row} isOpen={isOpen} onToggle={() => setOpenEmail(isOpen ? undefined : row.id)} onRecheck={onRecheck} />
            </div>
          );
        })}
      </div>
    </div>
  );
}

function HeaderRow({ table }: { table: ResultsTable }) {
  return (
    <div role="row" className={`${ROW_GRID} sticky top-0 z-10 h-9 border-b bg-card text-xs text-muted-foreground`}>
      <span role="columnheader" className="flex"><SelectAll table={table} /></span>
      {table.getHeaderGroups()[0].headers.map((header) => <HeaderCell key={header.id} table={table} header={header} />)}
      <span role="columnheader" className="text-right font-medium">Actions</span>
    </div>
  );
}

function SelectAll({ table }: { table: ResultsTable }) {
  const rows = table.getRowModel().rows;
  const selected = rows.filter((row) => row.getIsSelected()).length;
  const isAll = rows.length > 0 && selected === rows.length;
  const toggle = () => table.setRowSelection(isAll ? {} : Object.fromEntries(rows.map((row) => [row.id, true])));
  return (
    <Hint text={TIPS.selectAll}>
      <Checkbox aria-label="Select all shown" checked={selected > 0 && !isAll ? "indeterminate" : isAll} onCheckedChange={toggle} />
    </Hint>
  );
}

type Header = ReturnType<ResultsTable["getHeaderGroups"]>[number]["headers"][number];

function HeaderCell({ table, header }: { table: ResultsTable; header: Header }) {
  const { info } = useStore();
  const sorted = header.column.getIsSorted();
  const SortIcon = sorted ? SORT_ICONS[sorted] : ArrowUpDown;
  return (
    <span role="columnheader" aria-sort={sorted ? ARIA_SORT[sorted] : "none"} className={cn("flex items-center gap-1.5", header.id === "provider" && WIDE_ONLY)}>
      <button
        type="button"
        onClick={header.column.getToggleSortingHandler()}
        className="flex items-center gap-1 rounded font-medium outline-none hover:text-foreground focus-visible:ring-3 focus-visible:ring-ring/50"
      >
        <table.FlexRender header={header} />
        <SortIcon className="size-3" aria-hidden />
      </button>
      {header.id === "provider" && <HelpTip about="a provider" text={info.terms.provider} />}
    </span>
  );
}
