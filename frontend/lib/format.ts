import { format, formatDistanceToNow } from 'date-fns';

export function timeAgo(d: string | Date | undefined | null): string {
  if (!d) return '—';
  try { return formatDistanceToNow(new Date(d), { addSuffix: true }); } catch { return '—'; }
}

export function formatTime(d: string | Date | undefined | null): string {
  if (!d) return '—';
  try { return format(new Date(d), 'MMM d, HH:mm:ss'); } catch { return '—'; }
}

export function difficultyClass(d: string): string {
  return {
    beginner:     'badge-beginner',
    intermediate: 'badge-intermediate',
    advanced:     'badge-advanced',
  }[d] ?? 'badge-locked';
}

export function statusClass(s: string): string {
  return {
    solved:      'badge-solved',
    in_progress: 'badge-progress',
    not_started: 'badge-locked',
  }[s] ?? 'badge-locked';
}

export function statusLabel(s: string): string {
  return {
    solved:      'SOLVED',
    in_progress: 'IN PROGRESS',
    not_started: 'NOT STARTED',
  }[s] ?? s.toUpperCase();
}
