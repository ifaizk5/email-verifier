import { StrictMode } from "react";
import { createRoot } from "react-dom/client";
import { App } from "@/app";
import { backend } from "@/lib/backend";
import { StoreProvider } from "@/lib/store";
import "@/index.css";

const [info, settings] = await Promise.all([backend.Info(), backend.Settings()]);

createRoot(document.getElementById("root") as HTMLElement).render(
  <StrictMode>
    <StoreProvider info={info} initialSettings={settings}>
      <App />
    </StoreProvider>
  </StrictMode>,
);
