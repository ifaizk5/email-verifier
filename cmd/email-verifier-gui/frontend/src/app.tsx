import { useEffect } from "react";
import { Sidebar } from "@/components/sidebar";
import { TitleBar } from "@/components/title-bar";
import { Toaster } from "@/components/ui/sonner";
import { TooltipProvider } from "@/components/ui/tooltip";
import { useStore, type Page } from "@/lib/store";
import { useTheme } from "@/lib/theme";
import { AboutPage } from "@/pages/about";
import { CheckerPage } from "@/pages/checker";
import { DashboardPage } from "@/pages/dashboard";
import { HistoryPage } from "@/pages/history";
import { SettingsPage } from "@/pages/settings";

const TOOLTIP_DELAY_MS = 300;
const BELOW_TITLE_BAR_PX = 48;

const PAGES: Record<Page, () => React.ReactNode> = {
  dashboard: DashboardPage,
  checker: CheckerPage,
  history: HistoryPage,
  settings: SettingsPage,
  about: AboutPage,
};

export function App() {
  const { page, settings } = useStore();
  const theme = useTheme(settings.theme);
  const CurrentPage = PAGES[page];
  useIgnoredDrops();
  return (
    <TooltipProvider delayDuration={TOOLTIP_DELAY_MS}>
      <div className="flex h-full flex-col">
        <TitleBar />
        <div className="flex min-h-0 flex-1">
          <Sidebar />
          <main className="min-w-0 flex-1"><CurrentPage /></main>
        </div>
      </div>
      <Toaster theme={theme} position="top-center" offset={BELOW_TITLE_BAR_PX} />
    </TooltipProvider>
  );
}

/** Without this, a file dropped outside the list box would replace the whole app. */
function useIgnoredDrops() {
  useEffect(() => {
    const ignore = (event: Event) => event.preventDefault();
    window.addEventListener("dragover", ignore);
    window.addEventListener("drop", ignore);
    return () => {
      window.removeEventListener("dragover", ignore);
      window.removeEventListener("drop", ignore);
    };
  }, []);
}
