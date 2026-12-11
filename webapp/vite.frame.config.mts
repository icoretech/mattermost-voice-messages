import { readFile } from "node:fs/promises";
import { dirname, resolve } from "node:path";
import { fileURLToPath } from "node:url";
import { defineConfig } from "vite";

const configDir = dirname(fileURLToPath(import.meta.url));

export default defineConfig({
  publicDir: false,
  plugins: [
    {
      name: "voice-transcription-frame-html",
      async buildStart() {
        const template = resolve(configDir, "public/transcription-frame.html");
        const manifestFile = resolve(configDir, "../plugin.json");
        this.addWatchFile(template);
        this.addWatchFile(manifestFile);
        const manifest = JSON.parse(await readFile(manifestFile, "utf8"));
        const html = await readFile(template, "utf8");
        this.emitFile({
          type: "asset",
          fileName: "transcription-frame.html",
          source: html.replace(
            "__TRANSCRIPTION_FRAME_VERSION__",
            encodeURIComponent(manifest.version),
          ),
        });
      },
    },
  ],
  build: {
    lib: {
      entry: resolve(
        configDir,
        "src/transcription/transcription_frame_entry.ts",
      ),
      formats: ["iife"],
      name: "voiceTranscriptionFrame",
      fileName: () => "transcription-frame.js",
    },
    outDir: "dist",
    emptyOutDir: false,
    sourcemap: false,
    minify: true,
  },
  define: {
    "process.env.NODE_ENV": JSON.stringify("production"),
  },
});
