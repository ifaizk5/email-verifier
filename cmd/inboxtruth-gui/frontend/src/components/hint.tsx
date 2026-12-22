import { CircleQuestionMark } from "lucide-react";
import type { ComponentProps, ReactNode } from "react";
import { Button } from "@/components/ui/button";
import { Tooltip, TooltipContent, TooltipTrigger } from "@/components/ui/tooltip";

type Side = ComponentProps<typeof TooltipContent>["side"];

/** Shows a short explanation when its child is hovered or focused. */
export function Hint({ text, side, children }: { text: string; side?: Side; children: ReactNode }) {
  return (
    <Tooltip>
      <TooltipTrigger asChild>{children}</TooltipTrigger>
      <TooltipContent side={side} className="text-pretty leading-relaxed">{text}</TooltipContent>
    </Tooltip>
  );
}

/** A small question mark that explains the word next to it. */
export function HelpTip({ about, text }: { about: string; text: string }) {
  return (
    <Hint text={text}>
      <button
        type="button"
        aria-label={`What is ${about}?`}
        className="inline-flex rounded-full text-muted-foreground outline-none hover:text-foreground focus-visible:ring-3 focus-visible:ring-ring/50"
      >
        <CircleQuestionMark className="size-3.5" />
      </button>
    </Hint>
  );
}

/** An icon-only button that always has a name and a tooltip. */
export function IconButton({ label, hint = label, children, ...props }: { label: string; hint?: string } & ComponentProps<typeof Button>) {
  return (
    <Hint text={hint}>
      <Button variant="ghost" size="icon-sm" aria-label={label} {...props}>{children}</Button>
    </Hint>
  );
}
