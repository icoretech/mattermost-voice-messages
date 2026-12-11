import { transcribeVoiceMessageBlob } from "../src/transcription/client_transcription";

window.basename = "/chat";
const options = {
  model: "whisper-tiny",
  quantization: "hybrid",
  language: "en",
} as const;

async function check() {
  const response = await fetch("./fixture.wav");
  if (!response.ok) throw new Error(`Fixture HTTP ${response.status}`);
  const recording = await response.blob();
  const text = await transcribeVoiceMessageBlob(
    recording,
    "audio/wav",
    options,
  );
  if (document.querySelector("iframe"))
    throw new Error("Frame remained after completion");

  const controller = new AbortController();
  const pending = transcribeVoiceMessageBlob(recording, "audio/wav", {
    ...options,
    signal: controller.signal,
    onProgress: () => controller.abort(),
  });
  try {
    await pending;
    throw new Error("Aborted transcription returned a result");
  } catch (error) {
    if (!(error instanceof Error) || error.name !== "AbortError") throw error;
  }
  if (document.querySelector("iframe"))
    throw new Error("Frame remained after cancellation");
  return { text, isolated: window.crossOriginIsolated, cancelled: true };
}

void check()
  .catch((error: unknown) => ({
    error: error instanceof Error ? error.message : String(error),
  }))
  .then((report) =>
    fetch("./result", {
      method: "POST",
      headers: { "Content-Type": "application/json" },
      body: JSON.stringify(report),
    }),
  );
