import { useCallback, useEffect, useRef, useState } from 'react';
import { getAssetStatus } from '../api/assetApi';
import type { AssetStatusState } from '../types/asset';

interface UseAssetStatusPollingParams {
  assetId: string | null;
  initialStatus?: AssetStatusState | null;
  onStatusChange?: (status: AssetStatusState, completed: boolean) => void;
}

export function useAssetStatusPolling({
  assetId,
  initialStatus,
  onStatusChange,
}: UseAssetStatusPollingParams) {
  const [assetStatus, setAssetStatus] = useState<AssetStatusState | null>(
    initialStatus ?? null,
  );
  const [error, setError] = useState<string | null>(null);
  const intervalRef = useRef<number | null>(null);

  const stopPolling = useCallback(() => {
    if (intervalRef.current !== null) {
      window.clearInterval(intervalRef.current);
      intervalRef.current = null;
    }
  }, []);

  const fetchStatus = useCallback(async () => {
    if (!assetId) {
      return;
    }

    try {
      const response = await getAssetStatus(assetId);
      setAssetStatus(response);
      setError(null);
      const completed = response.status === 'ready' || response.status === 'failed';
      onStatusChange?.(response, completed);
      if (completed) {
        stopPolling();
      }
    } catch (fetchError) {
      setError(
        fetchError instanceof Error
          ? fetchError.message
          : 'Failed to fetch asset processing status',
      );
    }
  }, [assetId, onStatusChange, stopPolling]);

  useEffect(() => {
    if (!assetId) {
      stopPolling();
      setAssetStatus(null);
      return;
    }

    void fetchStatus();
    intervalRef.current = window.setInterval(() => {
      void fetchStatus();
    }, 5000);

    return () => {
      stopPolling();
    };
  }, [assetId, fetchStatus, stopPolling]);

  return {
    assetStatus,
    pollingError: error,
    stopPolling,
  };
}
