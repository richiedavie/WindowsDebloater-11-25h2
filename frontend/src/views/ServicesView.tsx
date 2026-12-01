import React, { useMemo, useState } from 'react';
import {
  ShieldCheck,
  Cpu,
  Search,
  AlertTriangle,
  CheckSquare,
  Square,
  RotateCcw,
} from 'lucide-react';
import type { ServiceState } from '../../bindings/windows11-debre/internal/models';
import { RiskBadge } from '../components/RiskBadge';

interface ServicesViewProps {
  services: ServiceState[];
  busy: boolean;
  onApplyServicesWithOverrides: (names: string[], overrides: Record<string, string>) => void;
  onRestoreServices: (names: string[]) => void;
  onSetStartType: (name: string, startType: number) => void;
}

function formatShortStartup(startupType: string): string {
  switch (startupType) {
    case 'Automatic':
      return 'Auto';
    case 'Automatic (Delayed)':
      return 'Auto (Delayed)';
    default:
      return startupType || 'NotFound';
  }
}

export const ServicesView: React.FC<ServicesViewProps> = ({
  services,
  busy,
  onApplyServicesWithOverrides,
  onRestoreServices,
  onSetStartType,
}) => {
  const [category, setCategory] = useState<string>('All');
  const [query, setQuery] = useState<string>('');
  const [selected, setSelected] = useState<Record<string, boolean>>({});
  const [overrides, setOverrides] = useState<Record<string, string>>({});

  const categories = [
    'All',
    'AI & Copilot',
    'Telemetry',
    'Xbox & Gaming',
    'Unused Features',
    'Mobile Sync',
    'Unused Hardware',
    'Performance',
  ];

  const wsai = services.find((s) => s.name === 'WSAIFabricSvc');

  const filtered = useMemo(() => {
    return services.filter((s) => {
      if (category !== 'All' && s.category !== category) return false;
      if (query.trim() !== '') {
        const q = query.toLowerCase();
        return (
          s.name.toLowerCase().includes(q) ||
          s.displayName.toLowerCase().includes(q) ||
          s.description.toLowerCase().includes(q) ||
          s.category.toLowerCase().includes(q)
        );
      }
      return true;
    });
  }, [services, category, query]);

  const selectedNames = Object.keys(selected).filter((name) => selected[name]);
  const allNames = services.map((s) => s.name);

  const selectSafeDefaults = () => {
    const nextSelected: Record<string, boolean> = {};
    const nextOverrides: Record<string, string> = { ...overrides };
    for (const s of services) {
      if (s.risk === 'Safe') {
        nextSelected[s.name] = true;
        nextOverrides[s.name] = s.recommendedAction || 'Manual';
      }
    }
    setSelected(nextSelected);
    setOverrides(nextOverrides);
  };

  const toggleAllVisible = () => {
    const allChecked = filtered.length > 0 && filtered.every((s) => selected[s.name]);
    const next = { ...selected };
    for (const s of filtered) {
      next[s.name] = !allChecked;
    }
    setSelected(next);
  };

  const handleApplySelected = () => {
    if (selectedNames.length === 0) return;
    const activeOverrides: Record<string, string> = {};
    for (const name of selectedNames) {
      const svc = services.find((s) => s.name === name);
      activeOverrides[name] = overrides[name] || svc?.recommendedAction || 'Manual';
    }
    onApplyServicesWithOverrides(selectedNames, activeOverrides);
  };

  return (
    <div className="space-y-5">
      <div className="flex flex-wrap items-center justify-between gap-3">
        <div>
          <h1 className="text-xl font-semibold text-white">
            Windows 11 25H2 Background Services
          </h1>
          <p className="text-xs text-slate-400 mt-1">
            Browse, filter, and selectively set unused services to Manual or Disabled with full snapshot rollback.
          </p>
        </div>

        <div className="flex flex-wrap items-center gap-2">
          <button
            onClick={selectSafeDefaults}
            disabled={busy}
            className="px-3 py-2 rounded-lg text-xs font-medium bg-emerald-600/20 hover:bg-emerald-600/30 text-emerald-200 border border-emerald-500/30 transition-colors disabled:opacity-50"
          >
            Select Safe Defaults
          </button>
          <button
            onClick={handleApplySelected}
            disabled={busy || selectedNames.length === 0}
            className="px-3.5 py-2 rounded-lg text-xs font-medium bg-sky-600 hover:bg-sky-500 text-white transition-colors disabled:opacity-40"
          >
            Apply Selected ({selectedNames.length})
          </button>
          <button
            onClick={() =>
              onRestoreServices(selectedNames.length > 0 ? selectedNames : allNames)
            }
            disabled={busy}
            className="inline-flex items-center gap-1.5 px-3 py-2 rounded-lg text-xs font-medium bg-slate-800 hover:bg-slate-700 text-slate-200 border border-slate-700 transition-colors disabled:opacity-50"
          >
            <RotateCcw className="w-3.5 h-3.5" />
            {selectedNames.length > 0 ? 'Restore Selected' : 'Restore All'}
          </button>
        </div>
      </div>

      {/* ProtectedServices & Safe Policy Banner */}
      <div className="p-3.5 rounded-xl bg-emerald-500/10 border border-emerald-500/25 flex items-start gap-3 text-xs text-emerald-200">
        <ShieldCheck className="w-4 h-4 text-emerald-400 shrink-0 mt-0.5" />
        <div>
          <strong>Critical OS Protection Active:</strong> Core Windows services (
          <code className="font-mono">RpcSs</code>, <code className="font-mono">DcomLaunch</code>,{' '}
          <code className="font-mono">WinDefend</code>, <code className="font-mono">BFE</code>,{' '}
          <code className="font-mono">Dhcp</code>, <code className="font-mono">Dnscache</code>, etc.) are locked by a hardcoded keep-list. Pre-change startup types are backed up to{' '}
          <code className="font-mono text-sky-300">backups/&lt;Timestamp&gt;/services.json</code>.
        </div>
      </div>

      {/* Highlighted WSAIFabricSvc Card */}
      {wsai && (
        <div className="p-4 rounded-xl bg-purple-950/20 border border-purple-500/30 flex flex-wrap items-center justify-between gap-4">
          <div className="flex items-start gap-3 max-w-2xl">
            <div className="p-2 rounded-lg bg-purple-500/15 text-purple-300 mt-0.5">
              <Cpu className="w-5 h-5" />
            </div>
            <div>
              <div className="flex flex-wrap items-center gap-2">
                <span className="text-sm font-semibold text-white">
                  WSAIFabricSvc — Windows AI Fabric Service (24H2 / 25H2)
                </span>
                <span className="px-2 py-0.5 rounded-full text-[11px] font-mono bg-slate-900 text-slate-200 border border-slate-700">
                  {wsai.runningState} • {formatShortStartup(wsai.startupType)}
                </span>
              </div>
              <p className="text-xs text-slate-400 mt-1">{wsai.description}</p>
            </div>
          </div>

          <div className="flex items-center gap-2">
            {wsai.currentStart !== 3 ? (
              <button
                onClick={() => onSetStartType('WSAIFabricSvc', 3)}
                disabled={busy}
                className="px-3.5 py-2 rounded-lg text-xs font-medium bg-purple-600 hover:bg-purple-500 text-white transition-colors disabled:opacity-50"
              >
                Set to Manual (3)
              </button>
            ) : (
              <button
                onClick={() => onSetStartType('WSAIFabricSvc', 2)}
                disabled={busy}
                className="px-3.5 py-2 rounded-lg text-xs font-medium bg-slate-800 hover:bg-slate-700 text-slate-200 border border-slate-700 transition-colors disabled:opacity-50"
              >
                Restore Auto (2)
              </button>
            )}
          </div>
        </div>
      )}

      {/* Category Filter Pills & Search */}
      <div className="flex flex-wrap items-center justify-between gap-3">
        <div className="flex flex-wrap items-center gap-1.5">
          {categories.map((cat) => (
            <button
              key={cat}
              onClick={() => setCategory(cat)}
              className={`px-3 py-1.5 rounded-lg text-xs font-medium transition-colors ${
                category === cat
                  ? 'bg-sky-500/20 text-sky-300 border border-sky-500/30'
                  : 'bg-[#111622] text-slate-400 hover:text-slate-200 border border-slate-800'
              }`}
            >
              {cat}
            </button>
          ))}
        </div>

        <div className="flex items-center gap-2">
          <button
            onClick={toggleAllVisible}
            className="px-2.5 py-1.5 rounded-lg text-xs bg-[#111622] hover:bg-slate-800 text-slate-300 border border-slate-800"
          >
            Toggle Visible
          </button>
          <div className="relative">
            <Search className="w-3.5 h-3.5 text-slate-500 absolute left-3 top-1/2 -translate-y-1/2" />
            <input
              type="text"
              value={query}
              onChange={(e) => setQuery(e.target.value)}
              placeholder="Search services..."
              className="pl-8 pr-3 py-1.5 rounded-lg text-xs bg-[#111622] border border-slate-800 text-slate-200 placeholder-slate-500 focus:outline-none focus:border-sky-500/50 w-56"
            />
          </div>
        </div>
      </div>

      {/* Services Table */}
      <div className="rounded-xl bg-[#111622] border border-slate-800/80 overflow-hidden">
        <table className="w-full text-left border-collapse">
          <thead>
            <tr className="border-b border-slate-800 text-[11px] uppercase tracking-wider text-slate-400 bg-[#0d111a]">
              <th className="py-2.5 px-4 w-10"></th>
              <th className="py-2.5 px-3">Service</th>
              <th className="py-2.5 px-3">Live Status</th>
              <th className="py-2.5 px-3">Risk</th>
              <th className="py-2.5 px-4 text-right">Target Action</th>
            </tr>
          </thead>
          <tbody className="divide-y divide-slate-800/60 text-xs">
            {filtered.map((svc) => {
              const isChecked = !!selected[svc.name];
              const targetAction =
                overrides[svc.name] || svc.recommendedAction || 'Manual';
              const shortStart = formatShortStartup(svc.startupType);
              const isRunning = svc.runningState === 'Running';

              return (
                <tr key={svc.name} className="hover:bg-slate-800/25 align-top">
                  <td className="py-3 px-4">
                    <button
                      onClick={() =>
                        setSelected({ ...selected, [svc.name]: !isChecked })
                      }
                      className="mt-0.5 text-slate-400 hover:text-sky-400"
                      aria-label={`Select ${svc.name}`}
                    >
                      {isChecked ? (
                        <CheckSquare className="w-4 h-4 text-sky-400" />
                      ) : (
                        <Square className="w-4 h-4" />
                      )}
                    </button>
                  </td>

                  <td className="py-3 px-3">
                    <div className="flex flex-wrap items-center gap-2">
                      <span className="font-medium text-white">{svc.displayName}</span>
                      <code className="px-1.5 py-0.5 rounded bg-slate-800/80 font-mono text-[11px] text-sky-300">
                        {svc.name}
                      </code>
                      <span className="text-[10px] px-1.5 py-0.5 rounded bg-slate-800/60 text-slate-400">
                        {svc.category}
                      </span>
                    </div>
                    <div className="text-[11px] text-slate-400 mt-1">
                      {svc.description}
                    </div>
                    {svc.warningNote && (
                      <div className="mt-1.5 inline-flex items-center gap-1.5 px-2 py-1 rounded-md bg-amber-500/10 border border-amber-500/30 text-[11px] text-amber-300">
                        <AlertTriangle className="w-3.5 h-3.5 shrink-0 text-amber-400" />
                        <span>{svc.warningNote}</span>
                      </div>
                    )}
                  </td>

                  <td className="py-3 px-3 whitespace-nowrap">
                    <span
                      className={`inline-flex items-center gap-1.5 px-2.5 py-1 rounded-full text-[11px] font-mono border ${
                        svc.currentStart < 0
                          ? 'bg-slate-800/60 text-slate-500 border-slate-800'
                          : isRunning
                          ? 'bg-emerald-500/15 text-emerald-300 border-emerald-500/30'
                          : svc.currentStart === 4
                          ? 'bg-rose-500/15 text-rose-300 border-rose-500/30'
                          : 'bg-sky-500/15 text-sky-300 border-sky-500/30'
                      }`}
                    >
                      <span
                        className={`w-1.5 h-1.5 rounded-full ${
                          svc.currentStart < 0
                            ? 'bg-slate-600'
                            : isRunning
                            ? 'bg-emerald-400'
                            : 'bg-slate-400'
                        }`}
                      />
                      {svc.currentStart < 0
                        ? 'NotFound'
                        : `${svc.runningState} • ${shortStart}`}
                    </span>
                  </td>

                  <td className="py-3 px-3 whitespace-nowrap">
                    <RiskBadge risk={svc.risk} />
                  </td>

                  <td className="py-3 px-4 text-right whitespace-nowrap">
                    <select
                      value={targetAction}
                      onChange={(e) => {
                        const val = e.target.value;
                        setOverrides({ ...overrides, [svc.name]: val });
                        setSelected({ ...selected, [svc.name]: true });
                      }}
                      disabled={busy}
                      className="px-2.5 py-1.5 rounded-lg text-xs bg-[#0b0e14] border border-slate-700 text-slate-200 focus:outline-none focus:border-sky-500"
                    >
                      <option value="Manual">
                        {svc.recommendedAction === 'Manual'
                          ? 'Manual (Recommended)'
                          : 'Manual'}
                      </option>
                      <option value="Disabled">
                        {svc.recommendedAction === 'Disabled'
                          ? 'Disabled (Recommended)'
                          : 'Disabled'}
                      </option>
                    </select>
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
