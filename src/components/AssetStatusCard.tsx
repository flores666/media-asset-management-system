import type { AssetStatusState } from '../types/asset';

interface AssetStatusCardProps {
  assetStatus: AssetStatusState | null;
  pollingError: string | null;
}

export function AssetStatusCard({
  assetStatus,
  pollingError,
}: AssetStatusCardProps) {
  return (
    <section className="card">
      <h2>5) Статус обработки ассета</h2>
      {pollingError && <p className="error">Polling error: {pollingError}</p>}
      {assetStatus ? (
        <ul>
          <li>assetId: {assetStatus.assetId}</li>
          <li>status: {assetStatus.status}</li>
          <li>stage: {assetStatus.stage}</li>
          <li>progress: {assetStatus.progress}%</li>
          <li>error: {assetStatus.error ?? '-'}</li>
        </ul>
      ) : (
        <p>Пока нет данных по обработке.</p>
      )}
    </section>
  );
}
