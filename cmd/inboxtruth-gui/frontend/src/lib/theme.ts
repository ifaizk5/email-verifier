import { useEffect, useState } from "react";
import { desktop, type Theme } from "./backend";

const systemDark = window.matchMedia("(prefers-color-scheme: dark)");

/** Applies the theme to the page and the window frame, and returns the one in effect. */
export function useTheme(theme: Theme) {
  const [isSystemDark, setSystemDark] = useState(systemDark.matches);
  const isDark = theme === "dark" || (theme === "system" && isSystemDark);

  useEffect(() => {
    const update = () => setSystemDark(systemDark.matches);
    systemDark.addEventListener("change", update);
    return () => systemDark.removeEventListener("change", update);
  }, []);

  useEffect(() => {
    document.documentElement.classList.toggle("dark", isDark);
    document.documentElement.style.colorScheme = isDark ? "dark" : "light";
    if (theme === "system") desktop.WindowSetSystemDefaultTheme();
    else if (isDark) desktop.WindowSetDarkTheme();
    else desktop.WindowSetLightTheme();
  }, [theme, isDark]);

  return isDark ? "dark" : "light";
}
