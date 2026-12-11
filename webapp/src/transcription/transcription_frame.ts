import { getSiteBasePath } from "../api/site_base_path";
import manifest from "../plugin/manifest";
import type { LocalTranscriptionOptions } from "./frame_protocol";
import {
  parseTranscriptionFrameResponse,
  transcriptionFrameHandshake,
} from "./frame_protocol";

export class TranscriptionFrameUnavailableError extends Error {
  constructor() {
    super(
      "Could not start the local transcription frame. Check that the plugin frame can load under the site's frame and embedder policies.",
    );
    this.name = "TranscriptionFrameUnavailableError";
  }
}

function frameUrl(): string {
  const version = encodeURIComponent(String(manifest.version));
  return `${getSiteBasePath()}/static/plugins/${manifest.id}/transcription-frame.html?v=${version}`;
}

function createFrame(): HTMLIFrameElement {
  if (!document.body) {
    throw new Error(
      "Cannot start local transcription before the document body exists",
    );
  }

  const frame = document.createElement("iframe");
  frame.src = frameUrl();
  frame.hidden = true;
  frame.title = "Local transcription runtime";
  frame.setAttribute("aria-hidden", "true");
  return frame;
}

export async function transcribeVoiceMessageBlobInFrame(
  blob: Blob,
  mimeType: string,
  options: LocalTranscriptionOptions,
): Promise<string> {
  const { signal } = options;
  signal?.throwIfAborted();

  const frame = createFrame();
  const { port1: port, port2: framePort } = new MessageChannel();
  const startupError = () => new TranscriptionFrameUnavailableError();
  let started = false;
  let timer: ReturnType<typeof setTimeout> | undefined;
  let abort: (() => void) | undefined;
  try {
    return await new Promise<string>((resolve, reject) => {
      timer = setTimeout(() => reject(startupError()), 15_000);
      abort = () => reject(signal?.reason);
      const frameFailed = () =>
        reject(
          started
            ? new Error("Local transcription frame disconnected")
            : startupError(),
        );
      port.onmessageerror = () =>
        reject(new Error("Could not read the local transcription response"));
      port.onmessage = (event: MessageEvent<unknown>) => {
        if (signal?.aborted) return;
        const response = parseTranscriptionFrameResponse(event.data);
        // Decoder telemetry can be outside [0, 1], e.g. AAC priming timestamps.
        // Ignore invalid messages; a later valid result still owns completion.
        if (!response) return;
        switch (response.type) {
          case "ready":
            if (started) return;
            clearTimeout(timer);
            started = true;
            try {
              port.postMessage({
                type: "start",
                blob,
                mimeType,
                options: {
                  model: options.model,
                  quantization: options.quantization,
                  language: options.language,
                },
              });
            } catch (error) {
              reject(error);
            }
            return;
          case "progress":
            options.onProgress?.(response.progress);
            return;
          case "text":
            options.onText?.(response.text);
            return;
          case "result":
            resolve(response.text);
            return;
          case "error": {
            const error = new Error(response.message);
            error.name = response.name;
            reject(error);
            return;
          }
        }
      };
      frame.addEventListener(
        "load",
        () => {
          if (signal?.aborted) return;
          try {
            frame.contentWindow?.postMessage(transcriptionFrameHandshake, {
              targetOrigin: window.location.origin,
              transfer: [framePort],
            });
          } catch {
            reject(startupError());
          }
        },
        { once: true },
      );
      frame.addEventListener("error", frameFailed, { once: true });
      signal?.addEventListener("abort", abort, { once: true });
      document.body.append(frame);
    });
  } finally {
    clearTimeout(timer);
    if (abort) signal?.removeEventListener("abort", abort);
    if (started && signal?.aborted) port.postMessage({ type: "cancel" });
    port.close();
    framePort.close();
    frame.remove();
  }
}
