import { CalendarDays } from 'lucide-react';
import { Link } from 'react-router-dom';

import { Card, CardContent, CardHeader, CardTitle } from '@/components/ui/card';
import type { Project } from '@/types/api';

const dateFormatter = new Intl.DateTimeFormat('en-US', {
  year: 'numeric',
  month: 'short',
  day: 'numeric',
});

export function ProjectCard({ project }: { project: Project }) {
  return (
    <Link
      to={`/projects/${project.id}`}
      className="group block rounded-lg focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring focus-visible:ring-offset-2"
    >
      <Card className="h-full transition-colors group-hover:border-foreground/20">
        <CardHeader className="pb-3">
          <CardTitle className="line-clamp-1 text-lg">{project.name}</CardTitle>
        </CardHeader>
        <CardContent className="space-y-4">
          {project.description ? (
            <p className="line-clamp-2 text-sm text-muted-foreground">{project.description}</p>
          ) : (
            <p className="text-sm italic text-muted-foreground/60">No description</p>
          )}
          <div className="flex items-center gap-2 text-xs text-muted-foreground">
            <CalendarDays className="h-3.5 w-3.5" />
            <span>Created {dateFormatter.format(new Date(project.created_at))}</span>
          </div>
        </CardContent>
      </Card>
    </Link>
  );
}
