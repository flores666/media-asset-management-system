interface UploadControlsProps {
  canStart: boolean;
  canPause: boolean;
  canResume: boolean;
  onStart: () => void;
  onPause: () => void;
  onResume: () => void;
  onReset: () => void;
}

export function UploadControls({
  canStart,
  canPause,
  canResume,
  onStart,
  onPause,
  onResume,
  onReset,
}: UploadControlsProps) {
  return (
    <section className="card">
      <h2>2) Управление</h2>
      <div className="row">
        <button disabled={!canStart} onClick={onStart} type="button">
          Start upload
        </button>
        <button disabled={!canPause} onClick={onPause} type="button">
          Pause upload
        </button>
        <button disabled={!canResume} onClick={onResume} type="button">
          Resume upload
        </button>
        <button onClick={onReset} type="button">
          Reset
        </button>
      </div>
    </section>
  );
}
