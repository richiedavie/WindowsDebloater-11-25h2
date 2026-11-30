import React, { useMemo, useState } from 'react';
import { ShieldCheck, Cpu, Search } from 'lucide-react';
import type { ServiceState } from '../../bindings/windows11-debre/internal/models';
import { RiskBadge, StartTypeBadge } from '../components/RiskBadge';

interface ServicesViewProps {
  services: ServiceState[];
  busy: boolean;
  onApplyServices: (names: string[]) => void;
  onRestoreServices: (names: string[]) => void;
  onSetStartType: (name: string, startType: number) => void;
}

export const ServicesView: React.FC<ServicesViewProps> = ({
  services,
  busy,
  onApplyServices,
  onRestoreServices,
  onSetStartType,
}) => {
  const [category, setCategory] = useState<string>('all');
  const [query, setQuery] = useState<string>('');

  const categories = [
    { id: 'all', label: 'All' },
    { id: 'ai', label: 'AI Fabric' },
    { id: 'telemetry', label: 'Telemetry' },
    { id: 'performance', label: 'Performance' },
    { id: 'bloat', label: 'Consumer / Xbox' },
    { id: 'hardware', label: 'Hardware' },
    { id: 'updates', label: 'Updates' },
  ];

  const wsai = services.find((s) => s.name === 'WSAIFabricSvc');

  const filtered = useMemo(() => {
    return services.filter((s) => {
      if (category !== 'all' && s.category !== category) return false;
      if (query.trim() !== '') {
        const q = query.toLowerCase();
        return (
          s.name.toLowerCase().includes(q) ||
          s.displayName.toLowerCase().includes(q) ||
          s.description.toLowerCase().includes(q)
        );
      }
      return true;
    });
  }, [services, category, query]);

  const safeNonUpdateNames = services
    .filter((s) => !s.updateBlockerOnly)
    .map((s) => s.name);

  return (
    <div className="space-y-5">
      <div className="flex flex-wrap items-center justify-between gap-3">
        <div>
          <h1 className="text-xl font-semibold text-white">Background Service Optimizer</h1>
          <p className="text-xs text-slate-400 mt-1">
            Enforces Safe Service Defaults to preserve OS stability and Windows Update compatibility.
          </p>
        </div>

        <div className="flex items-center gap-2">
          <button
            onClick={() => onApplyServices(safeNonUpdateNames)}
            disabled={busy}
            className="px-3.5 py-2 rounded-lg text-xs font-medium bg-sky-600 hover:bg-sky-500 text-white transition-colors disabled:opacity-50"
          >
            Optimize All Safe Services
          </button>
          <button
            onClick={() => onRestoreServices(safeNonUpdateNames)}
            disabled={busy}
            className="px-3.5 py-2 rounded-lg text-xs font-medium bg-slate-800 hover:bg-slate-700 text-slate-200 border border-slate-700 transition-colors disabled:opacity-50"
          >
            Restore Defaults
          </button>
        </div>
      </div>

      {/* Safe Service Defaults Policy Banner */}
      <div className="p-3.5 rounded-xl bg-emerald-500/10 border border-emerald-500/25 flex items-start gap-3 text-xs text-emerald-200">
        <ShieldCheck className="w-4 h-4 text-emerald-400 shrink-0 mt-0.5" />
        <div>
          <strong>Safe Service Defaults Enforced:</strong> Non-critical background services are shifted to{' '}
          <code className="font-mono text-sky-300">Manual (Start = 3)</code> so they only load on demand.{' '}
          <code className="font-mono text-rose-300">Disabled (Start = 4)</code> is reserved strictly for telemetry (
          <code className="font-mono">DiagTrack</code>, <code className="font-mono">dmwappushservice</code>) and the dedicated Update Blocker module.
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
              <div className="flex items-center gap-2">
                <span className="text-sm font-semibold text-white">
                  WSAIFabricSvc — Windows AI Fabric Service (24H2 / 25H2)
                </span>
                <StartTypeBadge start={wsai.currentStart} />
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

      {/* Filters */}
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
            placeholder="Filter services..."
            className="pl-8 pr-3 py-1.5 rounded-lg text-xs bg-[#111622] border border-slate-800 text-slate-200 placeholder-slate-500 focus:outline-none focus:border-sky-500/50 w-56"
          />
        </div>
      </div>

      {/* Services Table */}
      <div className="rounded-xl bg-[#111622] border border-slate-800/80 overflow-hidden">
        <table className="w-full text-left border-collapse">
          <thead>
            <tr className="border-b border-slate-800 text-[11px] uppercase tracking-wider text-slate-400 bg-[#0d111a]">
              <th className="py-2.5 px-4">Service</th>
              <th className="py-2.5 px-3">Risk</th>
              <th className="py-2.5 px-3">Current</th>
              <th className="py-2.5 px-3">Recommended</th>
              <th className="py-2.5 px-4 text-right">Start Mode</th>
            </tr>
          </thead>
          <tbody className="divide-y divide-slate-800/60 text-xs">
            {filtered.map((svc) => (
              <tr key={svc.name} className="hover:bg-slate-800/25">
                <td className="py-3 px-4">
                  <div className="flex items-center gap-2">
                    <span className="font-medium text-white">{svc.displayName}</span>
                    <span className="font-mono text-[11px] text-slate-500">({svc.name})</span>
                    {svc.running && (
                      <span className="px-1.5 py-0.5 rounded text-[10px] bg-emerald-500/10 text-emerald-300 border border-emerald-500/20">
                        Running
                      </span>
                    )}
                  </div>
                  <div className="text-[11px] text-slate-400 mt-0.5">{svc.description}</div>
                </td>
                <td className="py-3 px-3">
                  <RiskBadge risk={svc.risk} />
                </td>
                <td className="py-3 px-3">
                  <StartTypeBadge start={svc.currentStart} />
                </td>
                <td className="py-3 px-3">
                  <StartTypeBadge start={svc.recommendedStart} />
                </td>
                <td className="py-3 px-4 text-right">
                  <div className="inline-flex rounded-lg border border-slate-800 overflow-hidden">
                    <button
                      onClick={() => onSetStartType(svc.name, 2)}
                      disabled={busy}
                      className={`px-2 py-1 text-[11px] font-mono transition-colors ${
                        svc.currentStart === 2
                          ? 'bg-slate-700 text-white'
                          : 'bg-[#0b0e14] text-slate-400 hover:text-slate-200'
                      }`}
                    >
                      Auto
                    </button>
                    <button
                      onClick={() => onSetStartType(svc.name, 3)}
                      disabled={busy}
                      className={`px-2 py-1 text-[11px] font-mono transition-colors border-l border-slate-800 ${
                        svc.currentStart === 3
                          ? 'bg-sky-600/30 text-sky-200'
                          : 'bg-[#0b0e14] text-slate-400 hover:text-slate-200'
                      }`}
                    >
                      Manual
                    </button>
                    <button
                      onClick={() => onSetStartType(svc.name, 4)}
                      disabled={busy || !svc.allowDisable}
                      title={
                        svc.allowDisable
                          ? 'Disable service (Start=4)'
                          : 'Protected by Safe Service Defaults — use Manual (3)'
                      }
                      className={`px-2 py-1 text-[11px] font-mono transition-colors border-l border-slate-800 ${
                        svc.currentStart === 4
                          ? 'bg-rose-600/30 text-rose-200'
                          : 'bg-[#0b0e14] text-slate-400 hover:text-slate-200'
                      } disabled:opacity-30 disabled:cursor-not-allowed`}
                    >
                      Disabled
                    </button>
                  </div>
                </td>
              </tr>
            ))}
          </tbody>
        </table>
      </div>
    </div>
  );
};
