import { fileURLToPath } from "node:url";
import { defineConfig } from "vitest/config";
import { svelte } from "@sveltejs/vite-plugin-svelte";
import wails from "@wailsio/runtime/plugins/vite";

const at = (path: string) => fileURLToPath(new URL(path, import.meta.url));

export default defineConfig({
  server: {
    host: "127.0.0.1",
    port: Number(process.env.WAILS_VITE_PORT) || 9245,
    strictPort: true,
  },
  resolve: {
    alias: { $lib: at("./src/lib"), $features: at("./src/features") },
  },
  build: {
    // 창이 둘이라 진입 문서도 둘이다: 본 창(index.html), 빠른 입력 창(quick.html).
    rolldownOptions: {
      input: { main: at("./index.html"), quick: at("./quick.html") },
    },
  },
  plugins: [svelte(), wails("./bindings")],
  test: {
    include: ["src/**/*.test.ts"],
  },
});
