import type { LucideIcon } from "lucide-react";
import type { ReactNode } from "react";

type PageHeaderProps = { icon?: ReactNode; title: ReactNode; description: ReactNode; children?: ReactNode };

export function PageHeader({ icon, title, description, children }: PageHeaderProps) {
  return (
    <header className="flex items-start justify-between gap-4">
      <div className="flex items-center gap-4">
        {icon}
        <div className="space-y-1">
          <h1 className="text-xl font-semibold tracking-tight">{title}</h1>
          <p className="text-muted-foreground">{description}</p>
        </div>
      </div>
      {children && <div className="flex shrink-0 items-center gap-2">{children}</div>}
    </header>
  );
}

/** A scrolling page with a readable width. */
export function Page({ children }: { children: ReactNode }) {
  return (
    <div className="h-full overflow-y-auto">
      <div className="mx-auto max-w-4xl space-y-6 px-8 py-7">{children}</div>
    </div>
  );
}

export function Card({ title, children }: { title?: ReactNode; children: ReactNode }) {
  return (
    <section className="rounded-xl border bg-card shadow-xs">
      {title && <h2 className="border-b px-5 py-3 font-medium">{title}</h2>}
      {children}
    </section>
  );
}

type EmptyStateProps = { icon: LucideIcon; title: string; description: string; children?: ReactNode };

export function EmptyState({ icon: Icon, title, description, children }: EmptyStateProps) {
  return (
    <div className="flex flex-col items-center gap-3 px-6 py-12 text-center">
      <Icon className="size-8 text-muted-foreground/60" strokeWidth={1.5} aria-hidden />
      <div className="space-y-1">
        <p className="font-medium">{title}</p>
        <p className="max-w-sm text-pretty text-muted-foreground">{description}</p>
      </div>
      {children}
    </div>
  );
}
