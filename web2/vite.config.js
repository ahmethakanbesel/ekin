import path from "node:path";
import { svelte } from "@sveltejs/vite-plugin-svelte";
import tailwindcss from "@tailwindcss/vite";
import { defineConfig } from "vite";

const backend = process.env.EKIN_BACKEND_URL ?? "http://127.0.0.1:8080";

export default defineConfig({
  plugins: [svelte(), tailwindcss()],
  resolve: { alias: { "@": path.resolve(import.meta.dirname, "src") } },
  build: { target: "esnext", cssTarget: "esnext", chunkSizeWarningLimit: 1200 },
  server: {
    port: 5174,
    strictPort: true,
    proxy: { "/api": { target: backend, changeOrigin: true }, "/healthz": { target: backend, changeOrigin: true } },
  },
});
