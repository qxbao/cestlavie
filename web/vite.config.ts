/// <reference types="vitest/config" />
import tailwindcss from "@tailwindcss/vite";
import react from "@vitejs/plugin-react";
import { defineConfig } from "vite";
import { VitePWA } from "vite-plugin-pwa";

// The Go server the dev proxy talks to (DEV_API=http://localhost:18080 to run a second copy).
const api = process.env.DEV_API ?? "http://localhost:8080";
// Test timeouts stretch on the CD runner (see test below).
const timeoutScale = process.env.CI ? 3 : 1;

export default defineConfig({
  plugins: [
    react(),
    tailwindcss(),
    VitePWA({
      registerType: "autoUpdate",
      strategies: "generateSW",
      injectRegister: "script-defer", // build only; devOptions keeps the dev server worker-free
      devOptions: { enabled: false },
      includeManifestIcons: false, // the glob below already precaches public/icon-*.png
      manifest: {
        id: "/",
        name: "C'est la vie",
        short_name: "C'est la vie",
        description: "Trò chơi mô phỏng cuộc đời trên nền lịch sử có thật: sống một Kiếp, qua Phán xét và Hậu kiếp, rồi đầu thai sang Kiếp mới.",
        categories: ["games", "entertainment"],
        lang: "vi",
        start_url: "/",
        scope: "/",
        display: "standalone",
        background_color: "#171310",
        theme_color: "#171310",
        icons: [
          { src: "/icon-192.png", sizes: "192x192", type: "image/png" },
          { src: "/icon-512.png", sizes: "512x512", type: "image/png" },
        ],
      },
      workbox: {
        // Shell only: the game is online-only, so RPC, auth and dev routes always go to the network.
        // The plugin precaches manifest.webmanifest itself.
        // HTML is left out: a precached index.html kept pointing at the previous build's hashed CSS and JS until
        // a hard reload. Pages now always come from the server (served no-cache), and the hashed assets they name
        // are precached or fetched.
        globPatterns: ["**/*.{js,css,svg,png}"],
        navigateFallback: null,
        cleanupOutdatedCaches: true,
        // A new deploy must take over at the next load; a waiting worker would keep serving the old
        // shell against a newer server. (The plugin only sets these itself with injectRegister "auto".)
        skipWaiting: true,
        clientsClaim: true,
        navigateFallbackDenylist: [/^\/cestlavie\.v1\./, /^\/auth\//, /^\/dev\//],
      },
    }),
  ],
  build: {
    // The privacy and credits pages are their own entries so they load the game's self-hosted fonts.
    rolldownOptions: { input: { main: "index.html", privacy: "privacy.html", credits: "credits.html" } },
  },
  server: {
    // Dev: proxy RPC to the Go server so CORS is not needed.
    proxy: {
      "/cestlavie.v1.LifeService": api,
      "/auth": api,
      "/dev/review": api, // dev-only content review API (server built with -tags dev)
    },
  },
  test: {
    environment: "jsdom",
    include: ["src/**/*.test.{ts,tsx}"],
    pool: "threads",
    setupFiles: ["src/testSetup.ts"],
    // The CD runner (4 vCPU) runs the web tests beside the Go tests and both linters (make -j), and a 640×360 scene
    // costs several times what it does on the developer machine: there the timeouts stretch by CLV_TIMEOUT_SCALE and
    // fewer workers share the CPU, as the make check budget is stretched for it (cd.yml BUDGET_*).
    testTimeout: 30_000 * timeoutScale,
    maxWorkers: process.env.CI ? 2 : undefined,
    env: { CLV_TIMEOUT_SCALE: String(timeoutScale) },
  },
});
