import { toast } from "sonner";

const READABLE = /\.(csv|txt)$/i;

/** Reads dropped CSV and TXT files as text. Other files are refused with a clear message. */
export async function readFiles(files: File[]): Promise<string[]> {
  const readable = files.filter((file) => READABLE.test(file.name));
  if (readable.length < files.length) {
    toast.error("Only CSV and TXT files can be opened", { description: "From Excel, use Save As and choose CSV." });
  }
  return Promise.all(readable.map((file) => file.text()));
}
