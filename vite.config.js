import { resolve } from "node:path";

import { defineConfig } from "vite";
import tailwindcss from "@tailwindcss/vite";

const configDir = import.meta.dirname;
const webDir = resolve(configDir, "web");

export default defineConfig({
  root: webDir,
  // 静态资源目录（相对于 root）
  publicDir: "public",
  plugins: [tailwindcss()],
  build: {
    // outDir 相对于 root；如果想输出到项目外层 dist
    outDir: resolve(configDir, "dist"),
    rollupOptions: {
      input: {
        index: resolve(webDir, "index.html"),
        quickGen: resolve(webDir, "quick-gen.html"),
      },
    },
  },
});
