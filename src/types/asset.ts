export type AssetProcessingStatus =
  | 'queued'
  | 'processing'
  | 'transcoding'
  | 'ready'
  | 'failed';

export interface AssetStatusState {
  assetId: string;
  status: AssetProcessingStatus;
  stage: string;
  progress: number;
  error?: string;
}
