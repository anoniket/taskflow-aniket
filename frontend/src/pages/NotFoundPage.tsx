import { Link } from 'react-router-dom';

import { Button } from '@/components/ui/button';

export function NotFoundPage() {
  return (
    <div className="flex min-h-screen flex-col items-center justify-center bg-background p-6 text-center">
      <h1 className="text-6xl font-bold tracking-tight text-muted-foreground">404</h1>
      <p className="mt-4 text-lg">This page doesn't exist.</p>
      <Button asChild variant="outline" className="mt-8">
        <Link to="/projects">Back to projects</Link>
      </Button>
    </div>
  );
}
