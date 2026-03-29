import { useMemo } from 'react';
import { AssetStatusCard } from './components/AssetStatusCard';
import { FilePicker } from './components/FilePicker';
import { SessionInfo } from './components/SessionInfo';
import { UploadControls } from './components/UploadControls';
import { UploadProgress } from './components/UploadProgress';
import { useAssetStatusPolling } from './hooks/useAssetStatusPolling';
import { useUploadSession } from './hooks/useUploadSession';
import { loadPersistedUploadState } from './utils/localStorage';

function App() {
  const persisted = useMemo(() => loadPersistedUploadState(), []);

  const {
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
  } = useUploadSession();

  const shouldPoll = Boolean(
    session?.assetId && (session.uploadStatus === 'completed' || session.processingCompleted === false),
  );

  const { assetStatus, pollingError } = useAssetStatusPolling({
    assetId: shouldPoll && session ? session.assetId : null,
    initialStatus: persisted?.assetStatus ?? null,
    onStatusChange: setAssetStatusSnapshot,
  });

  const canStart =
    Boolean(selectedFile) &&
    (!session || session.uploadStatus === 'idle' || session.uploadStatus === 'error');
  const canPause = isUploading;
  const canResume =
    Boolean(session) &&
    !isUploading &&
    session?.uploadStatus !== 'completed' &&
    session?.uploadedParts.length !== session?.totalParts;

  return (
    <main className="container">
      <h1>MAM Upload + Processing Monitor</h1>
      <p className="hint">
        Frontend общается только с API Gateway/BFF по HTTP и не знает о Kafka.
      </p>

      {error && <section className="card error">Error: {error}</section>}
      {warning && <section className="card warning">Warning: {warning}</section>}

      <FilePicker
        fileSummary={fileSummary}
        requiresFileReselection={requiresFileReselection}
        onFileSelect={onSelectFile}
      />

      <UploadControls
        canStart={canStart}
        canPause={canPause}
        canResume={canResume}
        onStart={() => {
          void startUpload();
        }}
        onPause={pauseUpload}
        onResume={() => {
          void resumeUpload();
        }}
        onReset={resetAll}
      />

      <UploadProgress
        session={session}
        uploadStatus={uploadStatus}
        uploadPercent={uploadPercent}
        currentPart={currentPart}
      />

      <SessionInfo session={session} />

      <AssetStatusCard assetStatus={assetStatus} pollingError={pollingError} />
    </main>
  );
}

export default App;
