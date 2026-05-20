import AuthGate from '@/components/AuthGate';
import Sidebar from '@/components/Sidebar';

export default function LabsLayout({ children }: { children: React.ReactNode }) {
  return (
    <AuthGate>
      <div className="flex min-h-screen bg-slate-50 dark:bg-slate-950">
        <Sidebar />
        <div className="flex flex-1 flex-col">{children}</div>
      </div>
    </AuthGate>
  );
}
