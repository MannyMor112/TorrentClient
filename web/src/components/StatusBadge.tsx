interface StatusBadgeProps {
  status: string;
  hasError?: boolean;
}

export function StatusBadge({ status, hasError }: StatusBadgeProps) {
  if (hasError) {
    return (
      <span
        className="inline-flex items-center gap-1.5 rounded px-1.5 py-0.5 text-[11px] font-medium"
        style={{
          color: 'var(--red)',
          backgroundColor: 'var(--red-soft)',
          border: '1px solid rgba(239, 68, 68, 0.25)',
        }}
      >
        <span className="h-1.5 w-1.5 rounded-full" style={{ backgroundColor: 'var(--red)' }} />
        Error
      </span>
    );
  }

  let color = 'var(--text-secondary)';
  let bg = 'transparent';
  let border = 'var(--border-subtle)';
  let dot = 'var(--text-muted)';
  let label = status || 'Stopped';

  switch (status) {
    case 'Downloading':
      color = 'var(--accent)';
      bg = 'var(--accent-soft)';
      border = 'rgba(59, 130, 246, 0.25)';
      dot = 'var(--accent)';
      break;
    case 'Seeding':
      color = 'var(--emerald)';
      bg = 'var(--emerald-soft)';
      border = 'rgba(16, 185, 129, 0.25)';
      dot = 'var(--emerald)';
      break;
    case 'Downloading Metadata':
      label = 'Metadata';
      color = 'var(--amber)';
      bg = 'var(--amber-soft)';
      border = 'rgba(245, 158, 11, 0.25)';
      dot = 'var(--amber)';
      break;
    case 'Verifying':
    case 'Allocating':
      color = 'var(--amber)';
      bg = 'var(--amber-soft)';
      border = 'rgba(245, 158, 11, 0.25)';
      dot = 'var(--amber)';
      break;
    case 'Stopping':
      color = 'var(--text-secondary)';
      bg = 'var(--bg-surface-hover)';
      border = 'var(--border-strong)';
      dot = 'var(--text-secondary)';
      break;
    default:
      break;
  }

  return (
    <span
      className="inline-flex items-center gap-1.5 rounded px-1.5 py-0.5 text-[11px] font-medium whitespace-nowrap"
      style={{ color, backgroundColor: bg, border: `1px solid ${border}` }}
    >
      <span className="h-1.5 w-1.5 shrink-0 rounded-full" style={{ backgroundColor: dot }} />
      {label}
    </span>
  );
}
