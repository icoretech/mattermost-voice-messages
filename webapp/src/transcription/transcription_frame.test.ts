import { isTranscriptionFrameHandshake } from "./frame_protocol";
import {
  TranscriptionFrameUnavailableError,
  transcribeVoiceMessageBlobInFrame,
} from "./transcription_frame";

const options = {
  model: "whisper-tiny",
  quantization: "hybrid",
  language: "en",
} as const;
function activeFrame() {
  const iframe = document.querySelector("iframe");
  if (!iframe?.contentWindow) throw new Error("Missing frame");
  return { iframe, child: iframe.contentWindow };
}

afterEach(() => {
  vi.useRealTimers();
  vi.unstubAllGlobals();
});

it("resolves through the child port, under the site subpath, and removes the frame", async () => {
  vi.stubGlobal("basename", "/team-chat/");
  const recording = new Blob(["synthetic audio"]);
  const onText = vi.fn();
  const result = transcribeVoiceMessageBlobInFrame(recording, "audio/webm", {
    ...options,
    onText,
  });
  const { iframe, child } = activeFrame();
  expect(new URL(iframe.src).pathname).toBe(
    "/team-chat/static/plugins/ch.icorete.mattermost-voice-messages/transcription-frame.html",
  );
  const ready = Promise.withResolvers<MessagePort>();
  vi.spyOn(child, "postMessage").mockImplementation(
    (message: unknown, target?: WindowPostMessageOptions) => {
      if (
        target?.targetOrigin !== window.location.origin ||
        !isTranscriptionFrameHandshake(message)
      )
        return;
      const port = target.transfer?.[0];
      if (port instanceof MessagePort) ready.resolve(port);
    },
  );
  iframe.dispatchEvent(new Event("load"));
  const childPort = await ready.promise;
  const received = Promise.withResolvers<unknown>();
  childPort.onmessage = (event: MessageEvent<unknown>) =>
    received.resolve(event.data);
  childPort.postMessage({ type: "ready" });
  expect(await received.promise).toMatchObject({
    type: "start",
    options,
    mimeType: "audio/webm",
  });
  childPort.postMessage({
    type: "progress",
    progress: { stage: "decoding", progress: -0.008 },
  });
  childPort.postMessage({ type: "text", text: "hello" });
  childPort.postMessage({ type: "result", text: "hello there" });
  await expect(result).resolves.toBe("hello there");
  expect(onText).toHaveBeenLastCalledWith("hello");
  expect(iframe.isConnected).toBe(false);
  childPort.close();
});

it("releases the frame immediately when a user cancels before the handshake", async () => {
  const controller = new AbortController();
  const result = transcribeVoiceMessageBlobInFrame(new Blob(), "audio/wav", {
    ...options,
    signal: controller.signal,
  });
  const { iframe } = activeFrame();
  controller.abort();
  await expect(result).rejects.toMatchObject({ name: "AbortError" });
  expect(iframe.isConnected).toBe(false);
});

it("reports an unavailable frame and releases it when startup never completes", async () => {
  vi.useFakeTimers();
  const result = transcribeVoiceMessageBlobInFrame(
    new Blob(),
    "audio/wav",
    options,
  );
  const { iframe } = activeFrame();
  const timedOut = expect(result).rejects.toBeInstanceOf(
    TranscriptionFrameUnavailableError,
  );
  await vi.runAllTimersAsync();
  await timedOut;
  expect(iframe.isConnected).toBe(false);
});
