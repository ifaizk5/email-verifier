import { History, Info, LayoutDashboard, MailCheck, PanelLeftClose, PanelLeftOpen, Settings, type LucideIcon } from "lucide-react";
import { Hint, IconButton } from "@/components/hint";
import { useStore, type Page } from "@/lib/store";
import { TIPS } from "@/lib/tips";
import { cn } from "@/lib/utils";

const LINKS: { page: Page; label: string; icon: LucideIcon }[] = [
  { page: "dashboard", label: "Dashboard", icon: LayoutDashboard },
  { page: "checker", label: "Email Checker", icon: MailCheck },
  { page: "history", label: "History", icon: History },
  { page: "settings", label: "Settings", icon: Settings },
  { page: "about", label: "About", icon: Info },
];

export function Sidebar() {
  const { settings, saveSettings } = useStore();
  const isCollapsed = settings.sidebarCollapsed;
  const ToggleIcon = isCollapsed ? PanelLeftOpen : PanelLeftClose;
  return (
    <aside className={cn("flex shrink-0 flex-col gap-4 border-r bg-sidebar p-3 transition-[width] duration-150", isCollapsed ? "w-14" : "w-52")}>
      <div className="flex h-8 items-center justify-between">
        {!isCollapsed && <span className="truncate pl-2 font-semibold tracking-tight">Email Verifier</span>}
        <IconButton
          label={isCollapsed ? "Expand menu" : "Collapse menu"}
          hint={isCollapsed ? TIPS.expand : TIPS.collapse}
          onClick={() => saveSettings({ sidebarCollapsed: !isCollapsed })}
        >
          <ToggleIcon />
        </IconButton>
      </div>
      <nav aria-label="Main" className="flex flex-col gap-0.5">
        {LINKS.map((link) => <NavLink key={link.page} {...link} isCollapsed={isCollapsed} />)}
      </nav>
    </aside>
  );
}

function NavLink({ page, label, icon: Icon, isCollapsed }: (typeof LINKS)[number] & { isCollapsed: boolean }) {
  const { page: active, goTo, run } = useStore();
  const isActive = page === active;
  const isBusy = page === "checker" && run !== null;
  return (
    <Hint side="right" text={isCollapsed ? `${label}: ${TIPS[page]}` : TIPS[page]}>
      <button
        type="button"
        aria-label={isBusy ? `${label}, check running` : label}
        aria-current={isActive ? "page" : undefined}
        onClick={() => goTo(page)}
        className={cn(
          "flex h-8 items-center gap-2.5 rounded-lg px-2 text-muted-foreground transition-colors outline-none hover:bg-sidebar-accent/60 hover:text-foreground focus-visible:ring-3 focus-visible:ring-ring/50",
          isActive && "bg-sidebar-accent font-medium text-foreground hover:bg-sidebar-accent",
        )}
      >
        <Icon className={cn("size-4 shrink-0", isActive && "text-primary")} aria-hidden />
        {!isCollapsed && <span className="truncate">{label}</span>}
        {isBusy && !isCollapsed && <span className="ml-auto size-1.5 animate-pulse rounded-full bg-primary" />}
      </button>
    </Hint>
  );
}
