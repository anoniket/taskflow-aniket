import { Outlet } from 'react-router-dom';

import { Navbar } from '@/components/layout/Navbar';

/**
 * Shell for all protected pages: Navbar at the top, centered main content
 * with responsive max-width and padding.
 */
export function AppLayout() {
  return (
    <div className="min-h-screen bg-background text-foreground">
      <Navbar />
      <main className="mx-auto max-w-6xl px-6 py-8 md:px-12 md:py-12">
        <Outlet />
      </main>
    </div>
  );
}
