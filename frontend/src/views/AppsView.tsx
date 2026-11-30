import React, { useMemo, useState } from 'react';
import { Search, CheckSquare, Square, Trash2 } from 'lucide-react';
import type { AppState } from '../../bindings/windows11-debre/internal/models';
import { RiskBadge } from '../components/RiskBadge';

interface AppsViewProps {
  apps: AppState[];
  busy: boolean;
  onRemoveApps: (ids: string[]) => void;
}

export const AppsView: React.FC<AppsViewProps> = ({ apps, busy, onRemoveApps }) => {
  const [category, setCategory] = useState<string>('all');
  const [query, setQuery] = useState<string>('');
  const [selected, setSelected] = useState<Record<string, boolean>>({});

  const categories = [
    { id: 'all', label: 'All' },
    { id: 'ai', label: 'AI' },
    { id: 'bing', label: 'Bing' },
    { id: 'gaming', label: 'Gaming' },
    { id: 'media', label: 'Media' },
    { id: 'productivity', label: 'Productivity' },
    { id: 'system', label: 'System' },
  ];

  const filtered = useMemo(() => {
    return apps.filter((a) => {
      if (category !== 'all' && a.category !== category) return false;
      if (query.trim() !== '') {
        const q = query.toLowerCase();
        return (
          a.name.toLowerCase().includes(q) ||
          a.packagePattern.toLowerCase().includes(q) ||
          a.description.toLowerCase().includes(q)
        );
      }
      return true;
    });
  }, [apps, category, query]);

  const selectedIds = Object.keys(selected).filter((id) => selected[id]);

  const selectSafeBloat = () => {
    const next: Record<string, boolean> = {};
    for (const a of apps) {
      if (a.installed && a.risk === 'Safe') {
        next[a.id] = true;
      }
    }
    setSelected(next);
  };

  return (
    <div className="space-y-5">
      <div className="flex flex-wrap items-center justify-between gap-3">
        <div>
          <h1 className="text-xl font-semibold text-white">AppX / UWP Bloatware Debloater</h1>
          <p className="text-xs text-slate-400 mt-1">
            Removes pre-installed UWP packages from all users and system provisioning lists (preserving Edge & Store).
          </p>
        </div>

        <div className="flex items-center gap-2">
          <button
            onClick={selectSafeBloat}
            disabled={busy}
            className="px-3 py-2 rounded-lg text-xs font-medium bg-slate-800 hover:bg-slate-700 text-slate-200 border border-slate-700 transition-colors"
          >
            Select Safe Bloatware
          </button>
          <button
            onClick={() => {
              onRemoveApps(selectedIds);
              setSelected({});
            }}
            disabled={busy || selectedIds.length === 0}
            className="inline-flex items-center gap-1.5 px-3.5 py-2 rounded-lg text-xs font-medium bg-rose-600 hover:bg-rose-500 text-white transition-colors disabled:opacity-40"
          >
            <Trash2 className="w-3.5 h-3.5" />
            Remove Selected ({selectedIds.length})
          </button>
        </div>
      </div>

      <div className="flex flex-wrap items-center justify-between gap-3">
        <div className="flex flex-wrap items-center gap-1.5">
          {categories.map((cat) => (
            <button
              key={cat.id}
              onClick={() => setCategory(cat.id)}
              className={`px-3 py-1.5 rounded-lg text-xs font-medium transition-colors ${
                category === cat.id
                  ? 'bg-sky-500/20 text-sky-300 border border-sky-500/30'
                  : 'bg-[#111622] text-slate-400 hover:text-slate-200 border border-slate-800'
              }`}
            >
              {cat.label}
            </button>
          ))}
        </div>

        <div className="relative">
          <Search className="w-3.5 h-3.5 text-slate-500 absolute left-3 top-1/2 -translate-y-1/2" />
          <input
            type="text"
            value={query}
            onChange={(e) => setQuery(e.target.value)}
            placeholder="Search packages..."
            className="pl-8 pr-3 py-1.5 rounded-lg text-xs bg-[#111622] border border-slate-800 text-slate-200 placeholder-slate-500 focus:outline-none focus:border-sky-500/50 w-56"
          />
        </div>
      </div>

      <div className="rounded-xl bg-[#111622] border border-slate-800/80 overflow-hidden">
        <table className="w-full text-left border-collapse">
          <thead>
            <tr className="border-b border-slate-800 text-[11px] uppercase tracking-wider text-slate-400 bg-[#0d111a]">
              <th className="py-2.5 px-4 w-10"></th>
              <th className="py-2.5 px-3">Application</th>
              <th className="py-2.5 px-3">Package Pattern</th>
              <th className="py-2.5 px-3">Risk</th>
              <th className="py-2.5 px-4 text-right">Status</th>
            </tr>
          </thead>
          <tbody className="divide-y divide-slate-800/60 text-xs">
            {filtered.map((app) => {
              const checked = !!selected[app.id];
              return (
                <tr key={app.id} className="hover:bg-slate-800/25">
                  <td className="py-3 px-4">
                    <button
                      onClick={() => setSelected({ ...selected, [app.id]: !checked })}
                      disabled={!app.installed}
                      className="text-slate-400 hover:text-sky-400 disabled:opacity-25"
                    >
                      {checked ? (
                        <CheckSquare className="w-4 h-4 text-sky-400" />
                      ) : (
                        <Square className="w-4 h-4" />
                      )}
                    </button>
                  </td>
                  <td className="py-3 px-3">
                    <div className="font-medium text-white">{app.name}</div>
                    <div className="text-[11px] text-slate-400">{app.description}</div>
                  </td>
                  <td className="py-3 px-3 font-mono text-[11px] text-slate-300">
                    {app.packagePattern}
                  </td>
                  <td className="py-3 px-3">
                    <RiskBadge risk={app.risk} />
                  </td>
                  <td className="py-3 px-4 text-right">
                    {app.installed ? (
                      <span className="px-2 py-0.5 rounded text-[11px] bg-amber-500/15 text-amber-300 border border-amber-500/30">
                        Installed
                      </span>
                    ) : (
                      <span className="px-2 py-0.5 rounded text-[11px] bg-emerald-500/15 text-emerald-300 border border-emerald-500/30">
                        Removed
                      </span>
                    )}
                  </td>
                </tr>
              );
            })}
          </tbody>
        </table>
      </div>
    </div>
  );
};
