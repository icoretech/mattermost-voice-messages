import type { LocalTranscriptionOptions } from "./frame_protocol";
import {
  TranscriptionFrameUnavailableError,
  transcribeVoiceMessageBlobInFrame,
} from "./transcription_frame";
import { transcribeVoiceMessageBlobDirect } from "./transcription_runtime";

export type {
  LocalTranscriptionOptions,
  LocalTranscriptionProgress,
} from "./frame_protocol";

export async function transcribeVoiceMessageBlob(
  blob: Blob,
  mimeType: string,
  options: LocalTranscriptionOptions,
): Promise<string> {
  try {
    return await transcribeVoiceMessageBlobInFrame(blob, mimeType, options);
  } catch (error) {
    // Older isolated deployments can allow direct workers while forbidding frames.
    // Retry only before handing any recording to the frame.
    if (
      !(error instanceof TranscriptionFrameUnavailableError) ||
      !globalThis.crossOriginIsolated
    )
      throw error;
    return transcribeVoiceMessageBlobDirect(blob, mimeType, options);
  }
}
