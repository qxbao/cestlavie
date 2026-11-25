/// <reference types="vitest/config" />
import tailwindcss from "@tailwindcss/vite";
import react from "@vitejs/plugin-react";
import { defineConfig } from "vite";

export default defineConfig({
  plugins: [react(), tailwindcss()],
  server: {
    // Dev: proxy RPC to the Go server so CORS is not needed.
    proxy: {
      "/cestlavie.v1.LifeService": "http://localhost:8080",
      "/dev/review": "http://localhost:8080", // dev-only content review API (server built with -tags dev)
    },
  },
  test: { environment: "jsdom", include: ["src/**/*.test.{ts,tsx}"] },
});
