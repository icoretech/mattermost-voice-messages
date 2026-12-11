// Build the plugin first. Example: CHROME_BIN=chromium node scripts/smoke-transcription.mjs sample.wav "morning train"
import assert from "node:assert/strict";
import { spawn } from "node:child_process";
import { randomUUID } from "node:crypto";
import { once } from "node:events";
import { mkdtemp, readFile, rm } from "node:fs/promises";
import http from "node:http";
import { tmpdir } from "node:os";
import { join } from "node:path";
import { fileURLToPath } from "node:url";
import { build } from "vite";

const [fixture, expected] = process.argv.slice(2);
if (!fixture || !expected?.trim() || !process.env.CHROME_BIN) {
  throw new Error(
    "Provide CHROME_BIN and a spoken WAV with an expected English phrase",
  );
}
const webapp = fileURLToPath(new URL("../", import.meta.url));
const { id, version } = JSON.parse(
  await readFile(join(webapp, "../plugin.json")),
);
const recording = await readFile(fixture);
const prefix = `/chat/static/plugins/${id}/`;
const assets = new Map([
  [
    `${prefix}transcription-frame.html?v=${encodeURIComponent(version)}`,
    [
      "text/html",
      await readFile(join(webapp, "dist/transcription-frame.html")),
    ],
  ],
  [
    `${prefix}transcription-frame.js?version=${encodeURIComponent(version)}`,
    [
      "text/javascript",
      await readFile(join(webapp, "dist/transcription-frame.js")),
    ],
  ],
]);
const bundles = await build({
  configFile: false,
  publicDir: false,
  logLevel: "error",
  root: webapp,
  build: {
    write: false,
    lib: {
      entry: join(webapp, "scripts/transcription-smoke-page.ts"),
      formats: ["iife"],
      name: "voiceSmoke",
    },
  },
});
const output = Array.isArray(bundles) ? bundles[0].output : bundles.output;
const script = output.find(
  (part) => part.type === "chunk" && part.isEntry,
)?.code;
assert.ok(script, "Vite did not emit the test entry point");
const profile = await mkdtemp(join(tmpdir(), "voice-transcription-chrome-"));
try {
  for (const isolated of [false, true]) await run(isolated);
} finally {
  await rm(profile, { recursive: true, force: true });
}

async function run(isolated) {
  const requestedAssets = new Set();
  const base = `/chat/${randomUUID()}/`;
  const report = Promise.withResolvers();
  const server = http.createServer(async (req, res) => {
    try {
      if (isolated) {
        res.setHeader("Cross-Origin-Opener-Policy", "same-origin");
        res.setHeader("Cross-Origin-Embedder-Policy", "require-corp");
      }
      if (req.url === base && req.method === "GET") {
        res.setHeader("Content-Security-Policy", "script-src 'self'");
        res.writeHead(200, { "Content-Type": "text/html" });
        res.end(
          '<!doctype html><title>Voice transcription smoke</title><script defer src="./entry.js"></script>',
        );
      } else if (req.method === "GET" && assets.has(req.url)) {
        const [type, body] = assets.get(req.url);
        requestedAssets.add(req.url);
        res.writeHead(200, { "Content-Type": type }).end(body);
      } else if (req.url === `${base}entry.js`) {
        res.writeHead(200, { "Content-Type": "text/javascript" }).end(script);
      } else if (req.url === `${base}fixture.wav`) {
        res.writeHead(200, { "Content-Type": "audio/wav" }).end(recording);
      } else if (req.url === `${base}result` && req.method === "POST") {
        const chunks = [];
        for await (const chunk of req) chunks.push(chunk);
        const data = JSON.parse(Buffer.concat(chunks).toString());
        res.writeHead(204).end();
        report.resolve(data);
      } else {
        res.writeHead(404).end();
      }
    } catch (error) {
      res.writeHead(500).end();
      report.reject(error);
    }
  });
  server.listen(0, "127.0.0.1");
  await once(server, "listening");
  const browser = spawn(
    process.env.CHROME_BIN,
    [
      "--headless",
      "--no-first-run",
      "--no-default-browser-check",
      `--user-data-dir=${profile}`,
      `http://127.0.0.1:${server.address().port}${base}`,
    ],
    { stdio: "ignore" },
  );
  const exited = once(browser, "close");
  const timeout = setTimeout(
    () => report.reject(new Error("Timed out waiting for browser inference")),
    180_000,
  );
  try {
    const data = await Promise.race([
      report.promise,
      exited.then(([code]) => {
        throw new Error(`Chrome exited before reporting (${code})`);
      }),
    ]);
    assert.ok(!data.error, data.error);
    assert.equal(data.isolated, isolated);
    assert.ok(
      data.text.toLowerCase().includes(expected.trim().toLowerCase()),
      JSON.stringify(data.text),
    );
    assert.equal(data.cancelled, true);
    assert.deepEqual(requestedAssets, new Set(assets.keys()));
    console.log(
      `PASS isolated=${isolated}, strict parent, transcript=${JSON.stringify(data.text)}, cancelled, frame removed`,
    );
  } finally {
    clearTimeout(timeout);
    browser.kill();
    await exited.catch(() => {});
    server.closeAllConnections();
    await new Promise((resolve) => server.close(resolve));
  }
}
