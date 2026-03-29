import type { AssetStatusState } from '../types/asset';
import type { UploadSessionState } from '../types/upload';

const STORAGE_KEY = 'mam.upload.session.v1';

export interface PersistedUploadState {
  session: UploadSessionState;
  assetStatus?: AssetStatusState;
}

export function savePersistedUploadState(payload: PersistedUploadState): void {
  localStorage.setItem(STORAGE_KEY, JSON.stringify(payload));
}

export function loadPersistedUploadState(): PersistedUploadState | null {
  const raw = localStorage.getItem(STORAGE_KEY);
  if (!raw) {
    return null;
  }

  try {
    return JSON.parse(raw) as PersistedUploadState;
  } catch {
    return null;
  }
}

export function clearPersistedUploadState(): void {
  localStorage.removeItem(STORAGE_KEY);
}
