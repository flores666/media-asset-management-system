export const DEFAULT_CHUNK_SIZE = 64 * 1024 * 1024;

export type UploadStatus =
  | 'idle'
  | 'ready_to_start'
  | 'starting'
  | 'uploading'
  | 'paused'
  | 'completed'
  | 'error';

export interface UploadedPartEtag {
  partNumber: number;
  etag: string;
}

export interface UploadSessionState {
  uploadId: string;
  assetId: string;
  fileName: string;
  fileSize: number;
  chunkSize: number;
  totalParts: number;
  uploadedParts: number[];
  uploadedEtags: UploadedPartEtag[];
  uploadStatus: UploadStatus;
  processingCompleted: boolean;
}

export interface FileSummary {
  fileName: string;
  fileSize: number;
  chunkSize: number;
  totalParts: number;
}
