import type { FileSummary } from '../types/upload';
import { formatBytes } from '../utils/formatBytes';

interface FilePickerProps {
  fileSummary: FileSummary | null;
  requiresFileReselection: boolean;
  onFileSelect: (file: File | null) => void;
}

export function FilePicker({
  fileSummary,
  requiresFileReselection,
  onFileSelect,
}: FilePickerProps) {
  return (
    <section className="card">
      <h2>1) Выбор файла</h2>
      <input
        type="file"
        accept="video/*"
        onChange={(event) => onFileSelect(event.target.files?.[0] ?? null)}
      />
      {requiresFileReselection && (
        <p className="warning">
          Для продолжения после reload выберите тот же файл (имя и размер должны совпасть).
        </p>
      )}

      <h3>Информация по файлу</h3>
      {fileSummary ? (
        <ul>
          <li>Имя: {fileSummary.fileName}</li>
          <li>Размер: {formatBytes(fileSummary.fileSize)}</li>
          <li>Chunk size: {formatBytes(fileSummary.chunkSize)}</li>
          <li>Total chunks: {fileSummary.totalParts}</li>
        </ul>
      ) : (
        <p>Файл пока не выбран.</p>
      )}
    </section>
  );
}
