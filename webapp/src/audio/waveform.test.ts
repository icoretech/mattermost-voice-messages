import { afterEach, describe, expect, it, vi } from "vitest";
import {
  extractWaveformPeaksFromBlob,
  getRenderableWaveformPeaks,
  normalizeWaveformPeaks,
  peakToBarHeightPercent,
  waveformBarCount,
} from "./waveform";

class FakeAudioContext {
  public async decodeAudioData() {
    return {
      length: 4,
      numberOfChannels: 1,
      getChannelData: () => new Float32Array([0, 0.25, 0.5, 1]),
    };
  }

  public async close() {
    return undefined;
  }
}

describe("waveform helpers", () => {
  afterEach(() => vi.unstubAllGlobals());

  it("keeps the original recording usable when waveform decoding cannot start", async () => {
    vi.stubGlobal(
      "AudioContext",
      class {
        constructor() {
          throw new DOMException(
            "Audio context unavailable",
            "NotSupportedError",
          );
        }
      },
    );
    const blob = new Blob(["recorded audio"]);
    await expect(extractWaveformPeaksFromBlob(blob)).resolves.toBeUndefined();
    await expect(blob.text()).resolves.toBe("recorded audio");
  });

  it("treats a failed Blob read as unavailable waveform data", async () => {
    vi.stubGlobal("AudioContext", FakeAudioContext);
    const blob = new Blob(["audio"]);
    vi.spyOn(blob, "arrayBuffer").mockRejectedValue(
      new DOMException("Read failed", "NotReadableError"),
    );
    await expect(extractWaveformPeaksFromBlob(blob)).resolves.toBeUndefined();
  });

  it("ignores malformed peak entries without coercing objects", () => {
    expect(normalizeWaveformPeaks([{ toString: null }, 0.5], 1)).toEqual([0.5]);
  });

  it("normalizes supplied peaks to the player bar count", () => {
    expect(normalizeWaveformPeaks([0, 0.5, 2], 3)).toEqual([0, 0.5, 1]);
    expect(normalizeWaveformPeaks([0.1, 0.9], 4)).toEqual([0.1, 0.1, 0.9, 0.9]);
    expect(getRenderableWaveformPeaks(undefined)).toHaveLength(
      waveformBarCount,
    );
  });

  it("keeps silent bars visible", () => {
    expect(peakToBarHeightPercent(0)).toBe(12);
  });

  it("extracts peaks from decoded audio samples", async () => {
    vi.stubGlobal("AudioContext", FakeAudioContext);

    const peaks = await extractWaveformPeaksFromBlob(new Blob(["audio"]), 4);

    expect(peaks).toEqual([0, 0.25, 0.5, 1]);
  });
});
