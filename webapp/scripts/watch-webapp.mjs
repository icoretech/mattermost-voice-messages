import { build } from "vite";

// Both entries are installed together. Keep each watcher from clearing the
// other's files on startup or rebuild.
const options = {
  watch: {},
  emptyOutDir: false,
  ...(process.argv.includes("--debug-build") && {
    minify: false,
    sourcemap: true,
  }),
};
await Promise.all(
  ["vite.config.mts", "vite.frame.config.mts"].map((configFile) =>
    build({ configFile, build: options }),
  ),
);
