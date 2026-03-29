import type { UploadSessionState } from '../types/upload';

interface SessionInfoProps {
  session: UploadSessionState | null;
}

export function SessionInfo({ session }: SessionInfoProps) {
  return (
    <section className="card">
      <h2>4) Upload session</h2>
      {session ? (
        <ul>
          <li>uploadId: {session.uploadId}</li>
          <li>assetId: {session.assetId}</li>
          <li>uploadStatus: {session.uploadStatus}</li>
        </ul>
      ) : (
        <p>Session ещё не создана.</p>
      )}
    </section>
  );
}
