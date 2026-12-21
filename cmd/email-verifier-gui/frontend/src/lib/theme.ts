import { useEffect, useState } from "react";
import { backend, type Theme } from "./backend";

const systemDark = window.matchMedia("(prefers-color-scheme: dark)");

/** Applies the theme to the page and the title bar, and returns the one in effect. */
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
    backend.ApplyTheme(theme);
  }, [theme, isDark]);

  return isDark ? "dark" : "light";
}
