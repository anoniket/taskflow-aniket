// Stub for Phase 4C. Real implementation lands in Phase 4H.
import { useParams } from 'react-router-dom';

export function ProjectDetailPage() {
  const { id } = useParams<{ id: string }>();
  return (
    <div>
      <h1 className="text-2xl font-semibold tracking-tight">Project {id}</h1>
      <p className="mt-2 text-sm text-muted-foreground">
        Project detail arrives in Phase 4H.
      </p>
    </div>
  );
}
