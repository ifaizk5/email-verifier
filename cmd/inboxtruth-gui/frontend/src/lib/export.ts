import { toast } from "sonner";
import { backend, messageOf, type ExportFormat } from "./backend";
import { addresses } from "./format";

export async function exportAddresses(sessionId: string, emails: string[], format: ExportFormat) {
  try {
    const { path, hasLostColumns } = await backend.Export(sessionId, emails, format);
    if (path) toast.success(`${addresses(emails.length)} exported`, { description: path });
    if (hasLostColumns) toast.warning("The other columns of your list were left out", { description: "Its rows could not be matched safely. The results are complete." });
  } catch (error) {
    toast.error("The export was not saved", { description: messageOf(error) });
  }
}

export async function exportSession(sessionId: string, format: ExportFormat) {
  try {
    const { results } = await backend.OpenSession(sessionId);
    await exportAddresses(sessionId, results.map((result) => result.email), format);
  } catch (error) {
    toast.error("This check could not be opened", { description: messageOf(error) });
  }
}
