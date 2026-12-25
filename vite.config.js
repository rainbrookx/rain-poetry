import { resolve } from "node:path";

import { defineConfig } from "vite";
import tailwindcss from "@tailwindcss/vite";

export default defineConfig({
  root: resolve(import.meta.dirname, "web"),
  plugins: [tailwindcss()],
  build: {
    // outDir 相对于 root；如果想输出到项目外层 dist
    outDir: resolve(import.meta.dirname, "dist"),
  },
});
