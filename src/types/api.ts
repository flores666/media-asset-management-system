import type { AssetStatusState } from './asset';

export interface InitUploadRequest {
  fileName: string;
  fileSize: number;
  contentType: string;
  chunkSize: number;
}

export interface InitUploadResponse {
  uploadId: string;
  assetId: string;
  chunkSize: number;
  totalParts: number;
  uploadedParts: number[];
}

export interface GetUploadSessionResponse {
  uploadId: string;
  assetId: string;
  fileName: string;
  fileSize: number;
  chunkSize: number;
  totalParts: number;
  uploadedParts: number[];
  status: string;
}

export interface UploadPartResponse {
  uploadId: string;
  partNumber: number;
  etag: string;
  uploaded: boolean;
}

export interface CompleteUploadRequest {
  parts: Array<{ partNumber: number; etag: string }>;
}

export interface CompleteUploadResponse {
  uploadId: string;
  assetId: string;
  status: string;
}

export type GetAssetStatusResponse = AssetStatusState;
