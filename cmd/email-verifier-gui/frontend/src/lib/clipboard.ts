import { toast } from "sonner";
import { desktop } from "./backend";
import { addresses } from "./format";

export async function copyAddresses(emails: string[]) {
  const isCopied = await desktop.ClipboardSetText(emails.join("\n"));
  if (isCopied) toast.success(`${addresses(emails.length)} copied`);
  else toast.error("Nothing was copied", { description: "Another program may be using the clipboard. Try again." });
}
