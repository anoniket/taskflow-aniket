import { FolderOpen, Plus } from 'lucide-react';
import { useState } from 'react';

import { NewProjectDialog } from '@/components/projects/NewProjectDialog';
import { ProjectCard } from '@/components/projects/ProjectCard';
import { EmptyState } from '@/components/states/EmptyState';
import { ErrorState } from '@/components/states/ErrorState';
import { LoadingState } from '@/components/states/LoadingState';
import { Button } from '@/components/ui/button';
import { useProjects } from '@/hooks/useProjects';

export function ProjectsPage() {
  const [dialogOpen, setDialogOpen] = useState(false);
  const projects = useProjects({ page: 1, limit: 50 });

  return (
    <div>
      <div className="mb-8 flex items-start justify-between gap-4">
        <div>
          <h1 className="text-3xl font-semibold tracking-tight">Projects</h1>
          <p className="mt-1 text-sm text-muted-foreground">
            Organize your work into focused projects.
          </p>
        </div>
        <Button onClick={() => setDialogOpen(true)}>
          <Plus className="mr-2 h-4 w-4" />
          New project
        </Button>
      </div>

      {projects.isLoading && <LoadingState message="Loading projects…" />}

      {projects.isError && (
        <ErrorState
          message={projects.error?.message ?? 'Could not load projects.'}
          onRetry={() => projects.refetch()}
        />
      )}

      {projects.data && projects.data.projects.length === 0 && (
        <EmptyState
          icon={FolderOpen}
          title="No projects yet"
          description="Create your first project to start organizing tasks."
          action={{ label: 'New project', onClick: () => setDialogOpen(true) }}
        />
      )}

      {projects.data && projects.data.projects.length > 0 && (
        <div className="grid grid-cols-1 gap-6 md:grid-cols-2 xl:grid-cols-3">
          {projects.data.projects.map((project) => (
            <ProjectCard key={project.id} project={project} />
          ))}
        </div>
      )}

      <NewProjectDialog open={dialogOpen} onOpenChange={setDialogOpen} />
    </div>
  );
}
