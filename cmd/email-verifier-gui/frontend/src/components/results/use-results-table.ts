import {
  columnFilteringFeature, createColumnHelper, createFilteredRowModel, createSortedRowModel, filterFn_equalsString,
  filterFn_includesString, rowSelectionFeature, rowSortingFeature, sortFn_text, tableFeatures, useTable,
  type ReactTable, type Row,
} from "@tanstack/react-table";
import { useMemo } from "react";
import type { Info, Result } from "@/lib/backend";

const features = tableFeatures({
  columnFilteringFeature,
  rowSortingFeature,
  rowSelectionFeature,
  filteredRowModel: createFilteredRowModel(),
  sortedRowModel: createSortedRowModel(),
  filterFns: { includesString: filterFn_includesString, equalsString: filterFn_equalsString },
  sortFns: { text: sortFn_text },
});

const helper = createColumnHelper<typeof features, Result>();

export type ResultsTable = ReactTable<typeof features, Result>;
export type ResultRow = Row<typeof features, Result>;

export function useResultsTable(results: Result[], reasons: Info["reasons"]): ResultsTable {
  const columns = useMemo(() => helper.columns([
    helper.accessor("email", { header: "Email", filterFn: "includesString", sortFn: "text" }),
    helper.accessor("status", { header: "Status", filterFn: "equalsString", sortFn: "text" }),
    helper.accessor((result) => result.provider ?? "", { id: "provider", header: "Provider", filterFn: "equalsString", sortFn: "text" }),
    helper.accessor((result) => reasons[result.reason]?.title ?? result.reason, { id: "reason", header: "Reason", sortFn: "text" }),
  ]), [reasons]);
  return useTable({ features, columns, data: results, getRowId: (result) => result.email });
}
