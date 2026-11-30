import React, { useState } from 'react';
import { History, Plus, RotateCcw, Trash2, ShieldCheck } from 'lucide-react';
import type { Snapshot } from '../../bindings/windows11-debre/internal/models';

interface SnapshotsViewProps {
  snapshots: Snapshot[];
  busy: boolean;
  onCreateSnapshot: (label: string) => void;
  onRollback: (id: string) => void;
  onDelete: (id: string) => void;
}

export const SnapshotsView: React.FC<SnapshotsViewProps> = ({
  snapshots,
  busy,
  onCreateSnapshot,
  onRollback,
  onDelete,
}) => {
  const [label, setLabel] = useState('');

  const handleCreate = (e: React.FormEvent) => {
    e.preventDefault();
    onCreateSnapshot(label.trim() || 'Manual Safety Snapshot');
    setLabel('');
  };

  return (
    <div className="space-y-5">
      <div className="flex flex-wrap items-center justify-between gap-3">
        <div>
          <h1 className="text-xl font-semibold text-white">Snapshots & Full Rollback</h1>
          <p className="text-xs text-slate-400 mt-1">
            Restores exact pre-change registry keys, service Start types, Recall DISM state, and cleanly unregisters{' '}
            <code className="text-emerald-300">Windows11-debre-PolicyGuard</code> if it was inactive at snapshot time.
          </p>
        </div>

        <form onSubmit={handleCreate} className="flex items-center gap-2">
          <input
            type="text"
            value={label}
            onChange={(e) => setLabel(e.target.value)}
            placeholder="Snapshot label..."
            className="px-3 py-2 rounded-lg text-xs bg-[#111622] border border-slate-800 text-slate-200 placeholder-slate-500 focus:outline-none focus:border-sky-500/50 w-52"
          />
          <button
            type="submit"
            disabled={busy}
            className="inline-flex items-center gap-1.5 px-3.5 py-2 rounded-lg text-xs font-medium bg-sky-600 hover:bg-sky-500 text-white transition-colors disabled:opacity-50"
          >
            <Plus className="w-3.5 h-3.5" />
            Create Snapshot
          </button>
        </form>
      </div>

      {snapshots.length === 0 ? (
        <div className="p-10 rounded-xl bg-[#111622] border border-slate-800/80 text-center space-y-2">
          <History className="w-8 h-8 text-slate-600 mx-auto" />
          <div className="text-sm font-medium text-slate-300">No snapshots saved yet</div>
          <div className="text-xs text-slate-500">
            Safety snapshots are automatically created before applying tweaks, services, or presets.
          </div>
        </div>
      ) : (
        <div className="space-y-3">
          {snapshots.map((snap) => (
            <div
              key={snap.id}
              className="p-4 rounded-xl bg-[#111622] border border-slate-800/80 flex flex-wrap items-center justify-between gap-4"
            >
              <div className="space-y-1">
                <div className="flex items-center gap-2.5">
                  <span className="text-sm font-semibold text-white">{snap.label}</span>
                  <span className="font-mono text-[11px] text-slate-500">{snap.createdAt}</span>
                </div>
                <div className="flex flex-wrap items-center gap-3 text-[11px] text-slate-400 font-mono">
                  <span>{snap.registryBackups?.length ?? 0} registry keys</span>
                  <span>·</span>
                  <span>{snap.serviceBackups?.length ?? 0} services</span>
                  <span>·</span>
                  <span>Recall: {snap.recallFeatureState || 'N/A'}</span>
                  <span>·</span>
                  <span className="inline-flex items-center gap-1">
                    <ShieldCheck className="w-3 h-3 text-emerald-400" />
                    PolicyGuard: {snap.policyGuardEnabled ? 'Enabled' : 'Disabled'}
                  </span>
                </div>
              </div>

              <div className="flex items-center gap-2">
                <button
                  onClick={() => onRollback(snap.id)}
                  disabled={busy}
                  className="inline-flex items-center gap-1.5 px-3 py-1.5 rounded-lg text-xs font-medium bg-amber-600/20 hover:bg-amber-600/35 text-amber-200 border border-amber-500/30 transition-colors disabled:opacity-50"
                >
                  <RotateCcw className="w-3.5 h-3.5" />
                  Rollback
                </button>
                <button
                  onClick={() => onDelete(snap.id)}
                  disabled={busy}
                  className="p-1.5 rounded-lg text-slate-400 hover:text-rose-300 hover:bg-rose-500/10 transition-colors disabled:opacity-50"
                  title="Delete snapshot"
                >
                  <Trash2 className="w-4 h-4" />
                </button>
              </div>
            </div>
          ))}
        </div>
      )}
    </div>
  );
};
