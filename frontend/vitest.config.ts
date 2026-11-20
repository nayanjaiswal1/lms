import { defineConfig } from "vite-plus";
import { fileURLToPath } from "node:url";

export default defineConfig({
  resolve: { alias: { "@": fileURLToPath(new URL(".", import.meta.url)) } },
  test: {
    include: ["lib/**/*.test.ts"],
    // slim-tree.test.ts and sanitize.test.ts use node:test and run under `node --test`.
    exclude: ["lib/courses/slim-tree.test.ts", "lib/courses/sanitize.test.ts", "node_modules/**"],
  },
});
