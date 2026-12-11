import { BrowserWhisper } from "browser-whisper";
import { clientTranscriptionModels } from "../plugin/manifest";
import { transcribeVoiceMessageBlob } from "./client_transcription";
import { TranscriptionFrameUnavailableError } from "./transcription_frame";
import { transcribeVoiceMessageBlobDirect } from "./transcription_runtime";

const cancel = vi.fn();
const dispose = vi.fn();
const transcribe = vi.fn();
const transcribePCM = vi.fn();
const { transcribeInFrame } = vi.hoisted(() => ({
  transcribeInFrame: vi.fn(),
}));

vi.mock("browser-whisper", async (importOriginal) => ({
  ...(await importOriginal<typeof import("browser-whisper")>()),
  BrowserWhisper: vi.fn(function BrowserWhisperMock(this: {
    transcribe: typeof transcribe;
    transcribePCM: typeof transcribePCM;
    dispose: typeof dispose;
  }) {
    this.transcribe = transcribe;
    this.transcribePCM = transcribePCM;
    this.dispose = dispose;
  }),
}));

vi.mock("./transcription_frame", async (importOriginal) => ({
  ...(await importOriginal<typeof import("./transcription_frame")>()),
  transcribeVoiceMessageBlobInFrame: transcribeInFrame,
}));

describe("client transcription", () => {
  beforeEach(() => {
    vi.mocked(BrowserWhisper).mockClear();
    cancel.mockReset();
    dispose.mockReset();
    transcribe.mockReset();
    transcribePCM
      .mockReset()
      .mockReturnValue({ collect: async () => [], cancel });
    transcribeInFrame
      .mockReset()
      .mockRejectedValue(new TranscriptionFrameUnavailableError());
    vi.stubGlobal(
      "AudioContext",
      class {
        decodeAudioData = async () => ({
          length: 1,
          numberOfChannels: 1,
          getChannelData: () => new Float32Array([0.5]),
        });
        close = async () => undefined;
      },
    );
    vi.spyOn(Blob.prototype, "arrayBuffer").mockResolvedValue(
      new ArrayBuffer(0),
    );
    vi.stubGlobal("crossOriginIsolated", true);
  });

  afterEach(() => {
    vi.restoreAllMocks();
    vi.unstubAllGlobals();
  });

  it("returns normalized text from segments with cross-origin isolation", async () => {
    vi.stubGlobal("crossOriginIsolated", true);
    transcribe.mockImplementation((_file: File, options) => {
      options.onSegment({ text: "hello" });
      options.onSegment({ text: " world" });
      return {
        collect: vi.fn(async () => []),
        cancel,
      };
    });
    const onText = vi.fn();

    await expect(
      transcribeVoiceMessageBlob(new Blob(["audio"]), "audio/webm", {
        model: "whisper-tiny",
        quantization: "hybrid",
        language: "",
        onText,
      }),
    ).resolves.toBe("hello world");
    expect(onText).toHaveBeenLastCalledWith("hello world");
    expect(dispose).toHaveBeenCalledTimes(1);
  });

  it.each([true, false])(
    "uses the CSP-compatible frame when crossOriginIsolated=%s",
    async (isolated) => {
      vi.stubGlobal("crossOriginIsolated", isolated);
      transcribeInFrame.mockImplementation(
        async (_blob: Blob, _mimeType: string, options) => {
          options.onText?.("hello world");
          return "hello world";
        },
      );
      const onText = vi.fn();

      await expect(
        transcribeVoiceMessageBlob(new Blob(["audio"]), "audio/webm", {
          model: "whisper-tiny",
          quantization: "hybrid",
          language: "",
          onText,
        }),
      ).resolves.toBe("hello world");
      expect(transcribeInFrame).toHaveBeenCalledOnce();
      expect(BrowserWhisper).not.toHaveBeenCalled();
      expect(onText).toHaveBeenLastCalledWith("hello world");
    },
  );

  it("does not rerun inference after a frame backend error on an isolated page", async () => {
    const failure = new Error("Model unavailable");
    transcribeInFrame.mockRejectedValue(failure);
    await expect(
      transcribeVoiceMessageBlob(new Blob(), "audio/wav", {
        model: "whisper-tiny",
        quantization: "hybrid",
        language: "",
      }),
    ).rejects.toBe(failure);
    expect(BrowserWhisper).not.toHaveBeenCalled();
  });

  it.each(clientTranscriptionModels)(
    "passes configured language only to a language-selectable model: %s",
    async (model) => {
      // Given an explicitly configured language and the real module metadata.
      transcribe.mockReturnValue({ collect: async () => [], cancel });

      // When a recording is transcribed using each offered model.
      await transcribeVoiceMessageBlob(new Blob(["audio"]), "audio/webm", {
        model,
        quantization: "hybrid",
        language: "it",
      });

      // Then only multilingual Whisper models receive the language option.
      const expectedOptions = {
        model,
        quantization: "hybrid",
        ...(model.startsWith("whisper-") || model.startsWith("lite-whisper-")
          ? { language: "it" }
          : {}),
      };
      expect(BrowserWhisper).toHaveBeenCalledExactlyOnceWith(expectedOptions);
      expect(dispose).toHaveBeenCalledExactlyOnceWith();
    },
  );

  it("omits the language option when automatic detection is configured", async () => {
    // Given no explicit language.
    transcribe.mockReturnValue({ collect: async () => [], cancel });

    // When a language-selectable Whisper model transcribes the recording.
    await transcribeVoiceMessageBlob(new Blob(["audio"]), "audio/webm", {
      model: "whisper-tiny",
      quantization: "hybrid",
      language: "",
    });

    // Then the library uses its automatic detection default.
    expect(BrowserWhisper).toHaveBeenCalledExactlyOnceWith({
      model: "whisper-tiny",
      quantization: "hybrid",
    });
  });

  it("disposes the model when inference rejects", async () => {
    // Given an inference failure after model creation.
    transcribe.mockReturnValue({
      collect: async () => {
        throw new Error("inference failed");
      },
      cancel,
    });

    // When collection fails, the original error reaches the caller.
    await expect(
      transcribeVoiceMessageBlob(new Blob(["audio"]), "audio/webm", {
        model: "whisper-tiny",
        quantization: "hybrid",
        language: "",
      }),
    ).rejects.toThrow("inference failed");

    // Then the model is still disposed.
    expect(dispose).toHaveBeenCalledExactlyOnceWith();
  });

  it("does not start inference if cancellation occurs while loading the runtime", async () => {
    const controller = new AbortController();
    const run = transcribeVoiceMessageBlobDirect(new Blob(), "audio/wav", {
      model: "whisper-tiny",
      quantization: "hybrid",
      language: "",
      signal: controller.signal,
    });
    controller.abort();
    await expect(run).rejects.toMatchObject({ name: "AbortError" });
    expect(BrowserWhisper).not.toHaveBeenCalled();
  });
  it("cancels stream and disposes on abort", async () => {
    const abortController = new AbortController();
    transcribe.mockReturnValue({
      collect: vi.fn(() => new Promise(() => undefined)),
      cancel,
    });

    const promise = transcribeVoiceMessageBlob(
      new Blob(["audio"]),
      "audio/webm",
      {
        model: "whisper-tiny",
        quantization: "hybrid",
        language: "",
        signal: abortController.signal,
      },
    );
    await vi.waitFor(() => expect(transcribe).toHaveBeenCalledOnce());
    abortController.abort();

    await expect(promise).rejects.toMatchObject({ name: "AbortError" });
    expect(cancel).toHaveBeenCalledTimes(1);
    expect(dispose).toHaveBeenCalledTimes(1);
  });
});
