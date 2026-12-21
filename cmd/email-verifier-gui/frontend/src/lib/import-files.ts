import { toast } from "sonner";
import { countOf } from "./format";

const READABLE = /\.(csv|txt)$/i;

/** Reads CSV and TXT files as text. Other files are refused with a clear message. */
export async function readFiles(files: File[]): Promise<string> {
  const readable = files.filter((file) => READABLE.test(file.name));
  if (readable.length < files.length) {
    toast.error("Only CSV and TXT files can be opened", { description: "From Excel, use Save As and choose CSV." });
  }
  const texts = await Promise.all(readable.map((file) => file.text()));
  if (texts.length > 0) toast.success(`${countOf(texts.length, "file", "files")} added`);
  return texts.join("\n");
}
