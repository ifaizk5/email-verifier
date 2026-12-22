import { toast } from "sonner";

const READABLE = /\.(csv|txt)$/i;

/** Reads dropped CSV and TXT files as text. Other files are refused with a clear message. */
export async function readFiles(files: File[]): Promise<string[]> {
  const readable = files.filter((file) => READABLE.test(file.name));
  if (readable.length < files.length) {
    toast.error("Only CSV and TXT files can be opened", { description: "From Excel, use Save As and choose CSV." });
  }
  return Promise.all(readable.map(async (file) => decode(await file.arrayBuffer())));
}

/** Follows decode in files.go: UTF-8, Excel's "Unicode text", then its older Western encoding. */
function decode(content: ArrayBuffer) {
  const [first, second] = new Uint8Array(content);
  if (first === 0xff && second === 0xfe) return new TextDecoder("utf-16le").decode(content);
  try {
    return new TextDecoder("utf-8", { fatal: true }).decode(content);
  } catch {
    return new TextDecoder("windows-1252").decode(content);
  }
}
