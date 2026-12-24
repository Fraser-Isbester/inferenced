import { site } from "labs/theme";
import { defineConfig } from "astro/config";

export default defineConfig(
  site("inferenced", {
    sidebar: [
      { label: "Guides", items: ["start", "clients", "limits", "dashboard", "otel"] },
      { label: "Concepts", items: ["how", "cost", "records"] },
      { label: "Reference", items: ["configuration", "cli"] },
    ],
  }),
);
