import { readFileSync } from "node:fs";
import { fileURLToPath } from "node:url";
import { defineConfig } from "vitest/config";
import { svelte } from "@sveltejs/vite-plugin-svelte";
import wails from "@wailsio/runtime/plugins/vite";

const at = (path: string) => fileURLToPath(new URL(path, import.meta.url));
// 설정 화면에 보이는 버전은 exe 속성의 버전(build/windows/info.json)과 같은 값 하나만 기준으로 삼는다
const version: string = JSON.parse(readFileSync(at("../build/windows/info.json"), "utf8")).fixed.product_version;

export default defineConfig({
  define: { __APP_VERSION__: JSON.stringify(version) },
  server: {
    host: "127.0.0.1",
    port: Number(process.env.WAILS_VITE_PORT) || 9245,
    strictPort: true,
    // 제목 줄 로고는 앱 아이콘 원본(build/appicon.svg)을 그대로 쓴다. 개발 서버가 frontend 밖에서 내주는 파일은 이것 하나다.
    fs: { allow: [at("."), at("../build/appicon.svg")] },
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
