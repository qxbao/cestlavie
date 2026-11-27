/// <reference types="vitest/config" />
import tailwindcss from "@tailwindcss/vite";
import react from "@vitejs/plugin-react";
import { defineConfig } from "vite";

// The Go server the dev proxy talks to (DEV_API=http://localhost:18080 to run a second copy).
const api = process.env.DEV_API ?? "http://localhost:8080";

export default defineConfig({
  plugins: [react(), tailwindcss()],
  server: {
    // Dev: proxy RPC to the Go server so CORS is not needed.
    proxy: {
      "/cestlavie.v1.LifeService": api,
      "/auth": api,
      "/dev/review": api, // dev-only content review API (server built with -tags dev)
    },
  },
  test: { environment: "jsdom", include: ["src/**/*.test.{ts,tsx}"] },
});
