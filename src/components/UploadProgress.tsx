import type { UploadSessionState, UploadStatus } from '../types/upload';

interface UploadProgressProps {
  session: UploadSessionState | null;
  uploadStatus: UploadStatus;
  uploadPercent: number;
  currentPart: number | null;
}

export function UploadProgress({
  session,
  uploadStatus,
  uploadPercent,
  currentPart,
}: UploadProgressProps) {
  return (
    <section className="card">
      <h2>3) Прогресс загрузки</h2>
      <ul>
        <li>Status: {uploadStatus}</li>
        <li>Общий прогресс: {uploadPercent}%</li>
        <li>Текущий chunk: {currentPart ?? '-'}</li>
        <li>
          Успешно загружено чанков: {session?.uploadedParts.length ?? 0}
          {session ? ` / ${session.totalParts}` : ''}
        </li>
      </ul>
      {session && session.uploadedParts.length > 0 && (
        <p className="mono">Uploaded part numbers: {session.uploadedParts.join(', ')}</p>
      )}
    </section>
  );
}
