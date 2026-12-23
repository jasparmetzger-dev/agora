import { defineConfig } from "vitest/config";

export default defineConfig({
  server: {
    // Same /api prefix that nginx.conf serves in production.
    proxy: {
      "/api": {
        target: process.env.API_TARGET ?? "http://localhost:8080",
        rewrite: (path) => path.replace(/^\/api/, ""),
      },
    },
  },
  test: { environment: "jsdom" },
});
