import { Copy, Minus, PanelLeftClose, PanelLeftOpen, Square, X } from "lucide-react";
import { useEffect, useState, type ComponentProps, type CSSProperties } from "react";
import { Hint, IconButton } from "@/components/hint";
import { Logo } from "@/components/logo";
import { desktop } from "@/lib/backend";
import { useStore } from "@/lib/store";
import { TIPS } from "@/lib/tips";
import { cn } from "@/lib/utils";

// Wails moves the window when an element with this property is dragged.
const DRAGGABLE = { "--wails-draggable": "drag" } as CSSProperties;
const NOT_DRAGGABLE = { "--wails-draggable": "no-drag" } as CSSProperties;

/**
 * Replaces the Windows title bar, because Windows 10 does not let an app choose its color.
 * It stays above open dialogs, so the window can always be moved and closed.
 */
export function TitleBar() {
  return (
    <header
      style={DRAGGABLE}
      onDoubleClick={() => desktop.WindowToggleMaximise()}
      className="pointer-events-auto relative z-[60] flex h-9 shrink-0 items-center gap-1.5 border-b bg-sidebar pl-3"
    >
      <MenuToggle />
      <Logo size={16} />
      <span className="text-xs font-medium">Email Verifier</span>
      <WindowButtons />
    </header>
  );
}

function MenuToggle() {
  const { settings, saveSettings } = useStore();
  const isCollapsed = settings.sidebarCollapsed;
  return (
    <div style={NOT_DRAGGABLE} onDoubleClick={(event) => event.stopPropagation()}>
      <IconButton
        label={isCollapsed ? "Expand menu" : "Collapse menu"}
        hint={isCollapsed ? TIPS.expand : TIPS.collapse}
        onClick={() => saveSettings({ sidebarCollapsed: !isCollapsed })}
      >
        {isCollapsed ? <PanelLeftOpen /> : <PanelLeftClose />}
      </IconButton>
    </div>
  );
}

function WindowButtons() {
  const isMaximized = useMaximized();
  return (
    <div style={NOT_DRAGGABLE} onDoubleClick={(event) => event.stopPropagation()} className="ml-auto flex h-full">
      <WindowButton label="Minimize" onClick={() => desktop.WindowMinimise()}><Minus className="size-4" /></WindowButton>
      <WindowButton label={isMaximized ? "Restore" : "Maximize"} onClick={() => desktop.WindowToggleMaximise()}>
        {isMaximized ? <Copy className="size-3.5 -scale-x-100" /> : <Square className="size-3" />}
      </WindowButton>
      <WindowButton label="Close" className="hover:bg-red-600 hover:text-white" onClick={() => desktop.Quit()}><X className="size-4" /></WindowButton>
    </div>
  );
}

function WindowButton({ label, className, ...props }: { label: string } & ComponentProps<"button">) {
  return (
    <Hint text={label}>
      <button
        type="button"
        aria-label={label}
        className={cn("flex h-full w-11 items-center justify-center text-muted-foreground transition-colors outline-none hover:bg-sidebar-accent hover:text-foreground focus-visible:ring-3 focus-visible:ring-ring/50 focus-visible:ring-inset", className)}
        {...props}
      />
    </Hint>
  );
}

function useMaximized() {
  const [isMaximized, setMaximized] = useState(false);
  useEffect(() => {
    const update = async () => setMaximized(await desktop.WindowIsMaximised());
    update();
    window.addEventListener("resize", update);
    return () => window.removeEventListener("resize", update);
  }, []);
  return isMaximized;
}
