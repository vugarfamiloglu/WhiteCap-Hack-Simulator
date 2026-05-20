'use client';

import { LogOut, ShieldCheck } from 'lucide-react';
import Modal from './Modal';

interface Props {
  open: boolean;
  onCancel: () => void;
  onConfirm: () => void;
}

export default function LogoutModal({ open, onCancel, onConfirm }: Props) {
  return (
    <Modal open={open} onClose={onCancel} size="sm">
      <div className="text-center">
        <div className="mx-auto mb-4 flex h-14 w-14 items-center justify-center rounded-full bg-red-500/10 ring-1 ring-red-500/40">
          <LogOut className="h-7 w-7 text-red-400" />
        </div>
        <h2 className="text-lg font-semibold">Sign out of WhiteCap?</h2>
        <p className="mt-2 text-sm text-slate-400">
          Your progress is safely stored on the server. You can sign back in any time to pick up where you left off.
        </p>
        <div className="mt-6 flex justify-center gap-3">
          <button onClick={onCancel} className="btn-secondary">
            <ShieldCheck className="h-4 w-4" /> Stay signed in
          </button>
          <button onClick={onConfirm} className="btn-danger">
            <LogOut className="h-4 w-4" /> Sign out
          </button>
        </div>
      </div>
    </Modal>
  );
}
