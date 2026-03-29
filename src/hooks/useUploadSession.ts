import { useCallback, useEffect, useMemo, useRef, useState } from 'react';
import { completeUpload, getUploadSession, initUpload, uploadPart } from '../api/uploadApi';
import type { AssetStatusState } from '../types/asset';
import type { CompleteUploadResponse } from '../types/api';
import {
  DEFAULT_CHUNK_SIZE,
  type FileSummary,
  type UploadSessionState,
  type UploadStatus,
} from '../types/upload';
import { getChunkByPartNumber, getTotalParts } from '../utils/chunkFile';
import {
  clearPersistedUploadState,
  loadPersistedUploadState,
  savePersistedUploadState,
} from '../utils/localStorage';

interface UseUploadSessionResult {
  selectedFile: File | null;
  fileSummary: FileSummary | null;
  session: UploadSessionState | null;
  uploadStatus: UploadStatus;
  currentPart: number | null;
  error: string | null;
  warning: string | null;
  requiresFileReselection: boolean;
  isUploading: boolean;
  uploadPercent: number;
  onSelectFile: (file: File | null) => void;
  startUpload: () => Promise<void>;
  pauseUpload: () => void;
  resumeUpload: () => Promise<void>;
  resetAll: () => void;
  setAssetStatusSnapshot: (assetStatus: AssetStatusState, completed: boolean) => void;
}

function calculateUploadPercent(session: UploadSessionState | null): number {
  if (!session || session.totalParts === 0) {
    return 0;
  }

  return Math.floor((session.uploadedParts.length / session.totalParts) * 100);
}

export function useUploadSession(): UseUploadSessionResult {
  const [selectedFile, setSelectedFile] = useState<File | null>(null);
  const [fileSummary, setFileSummary] = useState<FileSummary | null>(null);
  const [session, setSession] = useState<UploadSessionState | null>(null);
  const [uploadStatus, setUploadStatus] = useState<UploadStatus>('idle');
  const [currentPart, setCurrentPart] = useState<number | null>(null);
  const [error, setError] = useState<string | null>(null);
  const [warning, setWarning] = useState<string | null>(null);
  const [requiresFileReselection, setRequiresFileReselection] = useState(false);

  const abortControllerRef = useRef<AbortController | null>(null);
  const runningRef = useRef(false);
  const assetSnapshotRef = useRef<AssetStatusState | undefined>(undefined);

  useEffect(() => {
    const persisted = loadPersistedUploadState();
    if (!persisted) {
      return;
    }

    setSession(persisted.session);
    setUploadStatus(persisted.session.uploadStatus);
    assetSnapshotRef.current = persisted.assetStatus;

    if (persisted.session.uploadStatus === 'uploading' || persisted.session.uploadStatus === 'paused') {
      setRequiresFileReselection(true);
      setWarning(
        'Страница перезагружена. Для продолжения загрузки выберите тот же файл (имя и размер должны совпасть).',
      );
    }
  }, []);

  const persistState = useCallback((nextSession: UploadSessionState) => {
    savePersistedUploadState({
      session: nextSession,
      assetStatus: assetSnapshotRef.current,
    });
  }, []);

  const onSelectFile = useCallback(
    (file: File | null) => {
      setSelectedFile(file);
      setError(null);

      if (!file) {
        setFileSummary(null);
        return;
      }

      if (file.size === 0) {
        setError('Невозможно загрузить пустой файл.');
        setFileSummary(null);
        return;
      }

      const summary: FileSummary = {
        fileName: file.name,
        fileSize: file.size,
        chunkSize: DEFAULT_CHUNK_SIZE,
        totalParts: getTotalParts(file.size, DEFAULT_CHUNK_SIZE),
      };

      setFileSummary(summary);

      if (session && (uploadStatus === 'paused' || uploadStatus === 'uploading')) {
        const isSameFile =
          session.fileName === file.name && session.fileSize === file.size;

        if (!isSameFile) {
          setError(
            `Выбран другой файл. Ожидается ${session.fileName} (${session.fileSize} bytes).`,
          );
          setRequiresFileReselection(true);
          return;
        }

        setRequiresFileReselection(false);
        setWarning(null);
      }
    },
    [session, uploadStatus],
  );

  const runUploadLoop = useCallback(
    async (activeFile: File, baseSession: UploadSessionState): Promise<CompleteUploadResponse | null> => {
      runningRef.current = true;
      setUploadStatus('uploading');
      let workingSession = { ...baseSession };

      try {
        for (let partNumber = 1; partNumber <= workingSession.totalParts; partNumber += 1) {
          if (!runningRef.current) {
            return null;
          }

          if (workingSession.uploadedParts.includes(partNumber)) {
            continue;
          }

          setCurrentPart(partNumber);
          abortControllerRef.current = new AbortController();
          const chunk = getChunkByPartNumber(activeFile, workingSession.chunkSize, partNumber);
          const response = await uploadPart(
            workingSession.uploadId,
            partNumber,
            chunk,
            abortControllerRef.current.signal,
          );

          if (!response.uploaded) {
            throw new Error(`Backend rejected part ${partNumber}`);
          }

          workingSession = {
            ...workingSession,
            uploadedParts: [...workingSession.uploadedParts, partNumber].sort((a, b) => a - b),
            uploadedEtags: [
              ...workingSession.uploadedEtags.filter((it) => it.partNumber !== partNumber),
              { partNumber, etag: response.etag },
            ].sort((a, b) => a.partNumber - b.partNumber),
            uploadStatus: 'uploading',
          };

          setSession(workingSession);
          persistState(workingSession);
        }

        const completionPayload = {
          parts: workingSession.uploadedEtags.map((it) => ({
            partNumber: it.partNumber,
            etag: it.etag,
          })),
        };

        const completed = await completeUpload(workingSession.uploadId, completionPayload);
        const completedSession: UploadSessionState = {
          ...workingSession,
          assetId: completed.assetId,
          uploadStatus: 'completed',
        };
        setSession(completedSession);
        setUploadStatus('completed');
        persistState(completedSession);
        return completed;
      } catch (loopError) {
        if (loopError instanceof DOMException && loopError.name === 'AbortError') {
          const pausedSession: UploadSessionState = {
            ...workingSession,
            uploadStatus: 'paused',
          };
          setSession(pausedSession);
          setUploadStatus('paused');
          persistState(pausedSession);
          return null;
        }

        const failedSession: UploadSessionState = {
          ...workingSession,
          uploadStatus: 'error',
        };
        setSession(failedSession);
        setUploadStatus('error');
        persistState(failedSession);
        throw loopError;
      } finally {
        runningRef.current = false;
        abortControllerRef.current = null;
        setCurrentPart(null);
      }
    },
    [persistState],
  );

  const startUpload = useCallback(async () => {
    if (!selectedFile) {
      setError('Сначала выберите файл.');
      return;
    }

    if (selectedFile.size === 0) {
      setError('Невозможно загрузить пустой файл.');
      return;
    }

    setError(null);
    setWarning(null);
    setUploadStatus('starting');

    try {
      const initResponse = await initUpload({
        fileName: selectedFile.name,
        fileSize: selectedFile.size,
        contentType: selectedFile.type || 'application/octet-stream',
        chunkSize: DEFAULT_CHUNK_SIZE,
      });

      const initialized: UploadSessionState = {
        uploadId: initResponse.uploadId,
        assetId: initResponse.assetId,
        fileName: selectedFile.name,
        fileSize: selectedFile.size,
        chunkSize: initResponse.chunkSize,
        totalParts: initResponse.totalParts,
        uploadedParts: [...initResponse.uploadedParts].sort((a, b) => a - b),
        uploadedEtags: [],
        uploadStatus: 'uploading',
        processingCompleted: false,
      };

      setSession(initialized);
      persistState(initialized);

      await runUploadLoop(selectedFile, initialized);
    } catch (startError) {
      setUploadStatus('error');
      setError(startError instanceof Error ? startError.message : 'Failed to start upload');
    }
  }, [persistState, runUploadLoop, selectedFile]);

  const pauseUpload = useCallback(() => {
    runningRef.current = false;
    abortControllerRef.current?.abort();
  }, []);

  const resumeUpload = useCallback(async () => {
    if (!session) {
      setError('Нет upload session для продолжения.');
      return;
    }

    if (!selectedFile) {
      setRequiresFileReselection(true);
      setError('Для Resume выберите тот же файл повторно.');
      return;
    }

    if (selectedFile.name !== session.fileName || selectedFile.size !== session.fileSize) {
      setError('Выбран файл с другим именем или размером. Нужен исходный файл.');
      setRequiresFileReselection(true);
      return;
    }

    setError(null);
    setWarning(null);

    try {
      // Нужен GET состояния upload с backend, чтобы синхронизировать реально загруженные части перед resume.
      const backendSession = await getUploadSession(session.uploadId);
      const merged: UploadSessionState = {
        ...session,
        assetId: backendSession.assetId,
        chunkSize: backendSession.chunkSize,
        totalParts: backendSession.totalParts,
        uploadedParts: [...backendSession.uploadedParts].sort((a, b) => a - b),
        uploadStatus: 'uploading',
      };

      setSession(merged);
      persistState(merged);

      await runUploadLoop(selectedFile, merged);
    } catch (resumeError) {
      setUploadStatus('error');
      setError(
        resumeError instanceof Error ? resumeError.message : 'Failed to resume upload',
      );
    }
  }, [persistState, runUploadLoop, selectedFile, session]);

  const setAssetStatusSnapshot = useCallback(
    (assetStatus: AssetStatusState, completed: boolean) => {
      assetSnapshotRef.current = assetStatus;

      if (session) {
        const nextSession: UploadSessionState = {
          ...session,
          processingCompleted: completed,
        };
        setSession(nextSession);
        persistState(nextSession);
      }
    },
    [persistState, session],
  );

  const resetAll = useCallback(() => {
    runningRef.current = false;
    abortControllerRef.current?.abort();
    abortControllerRef.current = null;

    setSelectedFile(null);
    setFileSummary(null);
    setSession(null);
    setUploadStatus('idle');
    setCurrentPart(null);
    setError(null);
    setWarning(null);
    setRequiresFileReselection(false);
    assetSnapshotRef.current = undefined;
    clearPersistedUploadState();
  }, []);

  const isUploading = uploadStatus === 'uploading' || uploadStatus === 'starting';
  const uploadPercent = useMemo(() => calculateUploadPercent(session), [session]);

  return {
    selectedFile,
    fileSummary,
    session,
    uploadStatus,
    currentPart,
    error,
    warning,
    requiresFileReselection,
    isUploading,
    uploadPercent,
    onSelectFile,
    startUpload,
    pauseUpload,
    resumeUpload,
    resetAll,
    setAssetStatusSnapshot,
  };
}
