import { FolderOpen, Upload } from "lucide-react";
import { useState, type DragEvent } from "react";
import { HelpTip, Hint } from "@/components/hint";
import { Button } from "@/components/ui/button";
import { Textarea } from "@/components/ui/textarea";
import { backend, messageOf } from "@/lib/backend";
import { addresses, countOf } from "@/lib/format";
import { readFiles } from "@/lib/import-files";
import { useStore } from "@/lib/store";
import { TIPS } from "@/lib/tips";
import { cn } from "@/lib/utils";
import { toast } from "sonner";

const PLACEHOLDER = "ann@example.com\nBen Lee <ben@example.com>\ncara@example.com, dan@example.com";

export function ListInput() {
  const { draft, setDraft } = useStore();
  const [isDragging, setDragging] = useState(false);

  const add = async (reading: Promise<string[]>) => {
    try {
      const texts = await reading;
      if (texts.length === 0) return;
      setDraft([draft.trimEnd(), ...texts].filter(Boolean).join("\n"));
      toast.success(`${countOf(texts.length, "file", "files")} added`);
    } catch (error) {
      toast.error("The file could not be read", { description: messageOf(error) });
    }
  };
  const drop = (event: DragEvent) => {
    event.preventDefault();
    setDragging(false);
    if (event.dataTransfer.files.length > 0) add(readFiles([...event.dataTransfer.files]));
  };

  return (
    <div
      onDragOver={(event) => { event.preventDefault(); setDragging(true); }}
      onDragLeave={() => setDragging(false)}
      onDrop={drop}
      className={cn("flex min-h-0 flex-1 flex-col rounded-xl border bg-card shadow-xs transition-colors", isDragging && "border-primary bg-primary/5")}
    >
      <Textarea
        aria-label="Email addresses"
        placeholder={PLACEHOLDER}
        spellCheck={false}
        value={draft}
        onChange={(event) => setDraft(event.target.value)}
        className="field-sizing-fixed min-h-0 flex-1 resize-none rounded-b-none border-0 bg-transparent p-4 font-mono leading-relaxed dark:bg-transparent"
      />
      <div className="flex items-center justify-between gap-3 border-t px-4 py-2.5">
        <span className="flex items-center gap-2 text-muted-foreground"><Upload className="size-4" aria-hidden /> Or drop a CSV or TXT file here</span>
        <Hint text={TIPS.openFile}>
          <Button variant="outline" onClick={() => add(backend.ChooseFiles())}><FolderOpen /> Choose file</Button>
        </Hint>
      </div>
    </div>
  );
}

const SAMPLE_SIZE = 5;

/** What was found in the list, before anything is checked. */
export function ListSummary() {
  const { entries } = useStore();
  const { addresses: found, duplicates, unreadable } = entries;
  if (found.length === 0) return <p className="text-muted-foreground">Nothing is sent to these addresses, and the list stays on this computer.</p>;
  const sample = unreadable.slice(0, SAMPLE_SIZE).join(", ");
  return (
    <div className="flex min-w-0 flex-wrap items-center gap-x-4 gap-y-1" aria-live="polite">
      <span className="font-medium">{addresses(found.length)} to check</span>
      {duplicates > 0 && (
        <span className="flex items-center gap-1.5 text-muted-foreground">
          {countOf(duplicates, "duplicate", "duplicates")} skipped <HelpTip about="a duplicate" text={TIPS.duplicates} />
        </span>
      )}
      {unreadable.length > 0 && (
        <span className="flex min-w-0 items-center gap-1.5 text-risky">
          {unreadable.length} not readable
          <HelpTip about="an unreadable entry" text={`${TIPS.unreadable} ${unreadable.length > SAMPLE_SIZE ? "For example" : "Found"}: ${sample}`} />
        </span>
      )}
    </div>
  );
}
