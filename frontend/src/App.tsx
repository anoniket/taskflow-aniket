import { useEffect, useState } from 'react';

type Status = 'checking' | 'ok' | 'error';

// Phase 2 placeholder pings /health directly. Phase 4 will route all API
// calls through a proper api.ts wrapper that uses VITE_API_URL.
const HEALTH_URL = 'http://localhost:8080/health';

function App() {
  const [status, setStatus] = useState<Status>('checking');

  useEffect(() => {
    let cancelled = false;
    fetch(HEALTH_URL)
      .then((res) => res.json())
      .then((data: { status?: string }) => {
        if (cancelled) return;
        setStatus(data.status === 'ok' ? 'ok' : 'error');
      })
      .catch(() => {
        if (!cancelled) setStatus('error');
      });
    return () => {
      cancelled = true;
    };
  }, []);

  const statusClass =
    status === 'ok'
      ? 'text-green-600 dark:text-green-400'
      : status === 'error'
        ? 'text-red-600 dark:text-red-400'
        : 'text-gray-500 dark:text-gray-400';

  return (
    <div className="flex min-h-screen items-center justify-center bg-white dark:bg-neutral-950">
      <div className="space-y-4 px-6 text-center">
        <h1 className="text-5xl font-semibold tracking-tight text-neutral-900 dark:text-neutral-50">
          TaskFlow
        </h1>
        <p className="text-sm uppercase tracking-widest text-neutral-500 dark:text-neutral-400">
          Phase 2 — Foundation scaffold
        </p>
        <div className="pt-4">
          <span className="text-sm text-neutral-600 dark:text-neutral-400">
            API status:{' '}
          </span>
          <span className={`font-mono text-sm ${statusClass}`}>{status}</span>
        </div>
      </div>
    </div>
  );
}

export default App;
