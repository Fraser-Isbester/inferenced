import { site } from "labs/theme";
import { defineConfig } from "astro/config";

export default defineConfig(
  site("inferenced", {
    sidebar: [
      { label: "Use it", items: ["start", "clients", "limits", "dashboard", "otel"] },
      { label: "Understand it", items: ["how", "cost", "records"] },
      { label: "Look it up", items: ["configuration", "cli"] },
    ],
  }),
);
