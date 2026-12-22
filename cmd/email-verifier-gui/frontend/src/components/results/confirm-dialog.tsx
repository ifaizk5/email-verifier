import {
  AlertDialog, AlertDialogAction, AlertDialogCancel, AlertDialogContent, AlertDialogDescription, AlertDialogFooter,
  AlertDialogHeader, AlertDialogTitle,
} from "@/components/ui/alert-dialog";
import type { Mailbox } from "@/lib/backend";
import { addresses } from "@/lib/format";
import { useStore } from "@/lib/store";

type Props = { emails: string[]; onClose(): void; onSend(emails: string[]): void };

/** Says exactly what will be sent, before anything is. */
export function ConfirmDialog({ emails, onClose, onSend }: Props) {
  const { mailbox } = useStore();
  return (
    <AlertDialog open={emails.length > 0} onOpenChange={(isOpen) => !isOpen && onClose()}>
      <AlertDialogContent className="sm:max-w-lg!">
        {mailbox?.address ? <SendQuestion mailbox={mailbox} emails={emails} onSend={onSend} /> : <ConnectFirst />}
      </AlertDialogContent>
    </AlertDialog>
  );
}

function ConnectFirst() {
  const { goTo } = useStore();
  return (
    <>
      <AlertDialogHeader>
        <AlertDialogTitle>Connect a mailbox first</AlertDialogTitle>
        <AlertDialogDescription>
          Confirming sends a real email from your own Gmail address, then watches for a bounce. Connect the mailbox once in Settings. Nothing has been sent.
        </AlertDialogDescription>
      </AlertDialogHeader>
      <AlertDialogFooter>
        <AlertDialogCancel>Cancel</AlertDialogCancel>
        <AlertDialogAction onClick={() => goTo("settings")}>Open Settings</AlertDialogAction>
      </AlertDialogFooter>
    </>
  );
}

function SendQuestion({ mailbox, emails, onSend }: { mailbox: Mailbox; emails: string[]; onSend(emails: string[]): void }) {
  const target = emails.length === 1 ? emails[0] : addresses(emails.length);
  const isOverLimit = emails.length > mailbox.left;
  return (
    <>
      <AlertDialogHeader>
        <AlertDialogTitle>Send a real email?</AlertDialogTitle>
        <AlertDialogDescription className="break-words">
          An email from {mailbox.address} goes to a made-up address at the same domain first. If that one bounces, {target} will get the message below.
        </AlertDialogDescription>
      </AlertDialogHeader>
      <div data-selectable className="rounded-lg border bg-muted/40 px-3 py-2.5 text-xs">
        <p className="font-medium">{mailbox.subject}</p>
        <p className="mt-1.5 whitespace-pre-line text-muted-foreground">{mailbox.body}</p>
      </div>
      <p className="text-pretty text-xs text-muted-foreground">
        This takes at least 3 minutes, and can take up to 30. Keep the app open. Only email people you have a good reason to contact.
      </p>
      <p role={isOverLimit ? "alert" : undefined} className={isOverLimit ? "text-xs text-invalid" : "text-xs text-muted-foreground"}>
        {isOverLimit && `You chose ${addresses(emails.length)}. `}You can confirm {mailbox.left} more now. The limit is {mailbox.limit} in 24 hours, to protect your mailbox.
      </p>
      <AlertDialogFooter>
        <AlertDialogCancel>Cancel</AlertDialogCancel>
        <AlertDialogAction disabled={isOverLimit} onClick={() => onSend(emails)}>Send email</AlertDialogAction>
      </AlertDialogFooter>
    </>
  );
}
