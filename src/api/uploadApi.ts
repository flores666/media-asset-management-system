import type {
  CompleteUploadRequest,
  CompleteUploadResponse,
  GetUploadSessionResponse,
  InitUploadRequest,
  InitUploadResponse,
  UploadPartResponse,
} from '../types/api';

const BASE_URL = '/api/v1';

async function parseJson<T>(response: Response): Promise<T> {
  if (!response.ok) {
    const text = await response.text();
    throw new Error(text || `HTTP ${response.status}`);
  }
  return (await response.json()) as T;
}

export async function initUpload(
  payload: InitUploadRequest,
): Promise<InitUploadResponse> {
  const response = await fetch(`${BASE_URL}/uploads/init`, {
    method: 'POST',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify(payload),
  });

  return parseJson<InitUploadResponse>(response);
}

export async function getUploadSession(
  uploadId: string,
): Promise<GetUploadSessionResponse> {
  const response = await fetch(`${BASE_URL}/uploads/${uploadId}`, {
    method: 'GET',
  });

  return parseJson<GetUploadSessionResponse>(response);
}

export async function uploadPart(
  uploadId: string,
  partNumber: number,
  chunk: Blob,
  signal: AbortSignal,
): Promise<UploadPartResponse> {
  const response = await fetch(
    `${BASE_URL}/uploads/${uploadId}/parts/${partNumber}`,
    {
      method: 'PUT',
      headers: { 'Content-Type': 'application/octet-stream' },
      body: chunk,
      signal,
    },
  );

  return parseJson<UploadPartResponse>(response);
}

export async function completeUpload(
  uploadId: string,
  payload: CompleteUploadRequest,
): Promise<CompleteUploadResponse> {
  const response = await fetch(`${BASE_URL}/uploads/${uploadId}/complete`, {
    method: 'POST',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify(payload),
  });

  return parseJson<CompleteUploadResponse>(response);
}
