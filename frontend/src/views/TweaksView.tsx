import React, { useMemo, useState } from 'react';
import { Search, CheckSquare, Square, ChevronDown, ChevronRight, BotOff, Shield } from 'lucide-react';
import type { TweakState } from '../../bindings/windows11-debre/internal/models';
import { RiskBadge } from '../components/RiskBadge';

interface TweaksViewProps {
  tweaks: TweakState[];
  recallFeatureState: string;
  busy: boolean;
  onApply: (ids: string[]) => void;
  onRevert: (ids: string[]) => void;
  onDisableRecall: () => void;
  onEnableRecall: () => void;
}

export const TweaksView: React.FC<TweaksViewProps> = ({
  tweaks,
  recallFeatureState,
  busy,
  onApply,
  onRevert,
  onDisableRecall,
  onEnableRecall,
}) => {
  const [category, setCategory] = useState<string>('all');
  const [query, setQuery] = useState<string>('');
  const [selected, setSelected] = useState<Record<string, boolean>>({});
  const [expanded, setExpanded] = useState<Record<string, boolean>>({});

  const categories = [
    { id: 'all', label: 'All' },
    { id: 'ai', label: 'AI Subsystems' },
    { id: 'privacy', label: 'Privacy & Telemetry' },
    { id: 'ui', label: 'Search & UI' },
    { id: 'performance', label: 'Performance' },
  ];

  const filtered = useMemo(() => {
    return tweaks.filter((t) => {
      if (category !== 'all' && t.category !== category) return false;
      if (query.trim() !== '') {
        const q = query.toLowerCase();
        return (
          t.name.toLowerCase().includes(q) ||
          t.description.toLowerCase().includes(q) ||
          t.id.toLowerCase().includes(q)
        );
      }
      return true;
    });
  }, [tweaks, category, query]);

  const selectedIds = Object.keys(selected).filter((id) => selected[id]);

  const toggleAllVisible = () => {
    const allChecked = filtered.length > 0 && filtered.every((t) => selected[t.id]);
    const next = { ...selected };
    for (const t of filtered) {
      next[t.id] = !allChecked;
    }
    setSelected(next);
  };

  return (
    <div className="space-y-5">
      <div className="flex flex-wrap items-center justify-between gap-3">
        <div>
          <h1 className="text-xl font-semibold text-white">AI Subsystems, Privacy & UI Tweaks</h1>
          <p className="text-xs text-slate-400 mt-1">
            Writes primarily to <code className="text-sky-300">HKLM\SOFTWARE\Policies</code> &{' '}
            <code className="text-sky-300">HKCU\Software\Policies</code> for Windows Update resilience.
          </p>
        </div>

        <div className="flex items-center gap-2">
          <button
            onClick={() => onApply(selectedIds)}
            disabled={busy || selectedIds.length === 0}
            className="px-3.5 py-2 rounded-lg text-xs font-medium bg-sky-600 hover:bg-sky-500 text-white transition-colors disabled:opacity-40"
          >
            Apply Selected ({selectedIds.length})
          </button>
          <button
            onClick={() => onRevert(selectedIds)}
            disabled={busy || selectedIds.length === 0}
            className="px-3.5 py-2 rounded-lg text-xs font-medium bg-slate-800 hover:bg-slate-700 text-slate-200 border border-slate-700 transition-colors disabled:opacity-40"
          >
            Revert Selected
          </button>
        </div>
      </div>

      {/* Dedicated 24H2 / 25H2 Windows Recall & Click to Do DISM Callout */}
      <div className="p-4 rounded-xl bg-purple-950/20 border border-purple-500/30 flex flex-wrap items-center justify-between gap-4">
        <div className="flex items-start gap-3">
          <div className="p-2 rounded-lg bg-purple-500/15 text-purple-300 mt-0.5">
            <BotOff className="w-5 h-5" />
          </div>
          <div>
            <div className="flex items-center gap-2">
              <h2 className="text-sm font-semibold text-white">
                Windows 11 24H2 / 25H2 Recall Optional Feature (DISM)
              </h2>
              <span
                className={`px-2 py-0.5 rounded-full text-[11px] font-mono border ${
                  recallFeatureState === 'Disabled' || recallFeatureState === 'NotPresent'
                    ? 'bg-emerald-500/15 text-emerald-300 border-emerald-500/30'
                    : 'bg-amber-500/15 text-amber-300 border-amber-500/30'
                }`}
              >
                {recallFeatureState}
              </span>
            </div>
            <p className="text-xs text-slate-400 mt-1">
              Executes <code className="text-purple-300">DISM /Online /Disable-Feature /FeatureName:Recall /NoRestart</code> alongside{' '}
              <code className="text-purple-300">DisableAIDataAnalysis=1</code> &{' '}
              <code className="text-purple-300">AllowRecallEnablement=0</code> policy locks.
            </p>
          </div>
        </div>

        <div className="flex items-center gap-2">
          {recallFeatureState !== 'Disabled' ? (
            <button
              onClick={onDisableRecall}
              disabled={busy}
              className="px-3.5 py-2 rounded-lg text-xs font-medium bg-purple-600 hover:bg-purple-500 text-white transition-colors disabled:opacity-50"
            >
              Remove Recall Feature
            </button>
          ) : (
            <button
              onClick={onEnableRecall}
              disabled={busy}
              className="px-3.5 py-2 rounded-lg text-xs font-medium bg-slate-800 hover:bg-slate-700 text-slate-200 border border-slate-700 transition-colors disabled:opacity-50"
            >
              Re-Enable Recall Feature
            </button>
          )}
        </div>
      </div>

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

        <div className="flex items-center gap-2">
          <button
            onClick={toggleAllVisible}
            className="px-2.5 py-1.5 rounded-lg text-xs bg-[#111622] hover:bg-slate-800 text-slate-300 border border-slate-800"
          >
            Toggle All
          </button>
          <div className="relative">
            <Search className="w-3.5 h-3.5 text-slate-500 absolute left-3 top-1/2 -translate-y-1/2" />
            <input
              type="text"
              value={query}
              onChange={(e) => setQuery(e.target.value)}
              placeholder="Filter tweaks..."
              className="pl-8 pr-3 py-1.5 rounded-lg text-xs bg-[#111622] border border-slate-800 text-slate-200 placeholder-slate-500 focus:outline-none focus:border-sky-500/50 w-56"
            />
          </div>
        </div>
      </div>

      {/* Tweaks List */}
      <div className="space-y-2.5">
        {filtered.map((tweak) => {
          const isSelected = !!selected[tweak.id];
          const isExpanded = !!expanded[tweak.id];
          return (
            <div
              key={tweak.id}
              className="rounded-xl bg-[#111622] border border-slate-800/80 overflow-hidden"
            >
              <div className="p-3.5 flex items-start justify-between gap-4">
                <div className="flex items-start gap-3">
                  <button
                    onClick={() => setSelected({ ...selected, [tweak.id]: !isSelected })}
                    className="mt-0.5 text-slate-400 hover:text-sky-400"
                    aria-label={`Select ${tweak.name}`}
                  >
                    {isSelected ? (
                      <CheckSquare className="w-4 h-4 text-sky-400" />
                    ) : (
                      <Square className="w-4 h-4" />
                    )}
                  </button>

                  <div className="space-y-1">
                    <div className="flex flex-wrap items-center gap-2">
                      <span className="text-sm font-medium text-white">{tweak.name}</span>
                      <RiskBadge risk={tweak.risk} />
                      {tweak.policyGuardEligible && (
                        <span className="inline-flex items-center gap-1 px-1.5 py-0.5 rounded text-[10px] bg-sky-500/10 text-sky-300 border border-sky-500/20">
                          <Shield className="w-2.5 h-2.5" />
                          PolicyGuard
                        </span>
                      )}
                      {tweak.applied ? (
                        <span className="px-2 py-0.5 rounded text-[10px] font-medium bg-emerald-500/15 text-emerald-300 border border-emerald-500/30">
                          Applied
                        </span>
                      ) : (
                        <span className="px-2 py-0.5 rounded text-[10px] font-medium bg-slate-800 text-slate-400">
                          Default
                        </span>
                      )}
                    </div>
                    <p className="text-xs text-slate-400">{tweak.description}</p>
                    <div className="text-[11px] font-mono text-slate-500">{tweak.statusDetail}</div>
                  </div>
                </div>

                <div className="flex items-center gap-2 shrink-0">
                  {tweak.operations && tweak.operations.length > 0 && (
                    <button
                      onClick={() => setExpanded({ ...expanded, [tweak.id]: !isExpanded })}
                      className="p-1.5 rounded-lg text-slate-400 hover:text-slate-200 hover:bg-slate-800"
                      title="Inspect registry keys"
                    >
                      {isExpanded ? (
                        <ChevronDown className="w-4 h-4" />
                      ) : (
                        <ChevronRight className="w-4 h-4" />
                      )}
                    </button>
                  )}
                  {tweak.applied ? (
                    <button
                      onClick={() => onRevert([tweak.id])}
                      disabled={busy}
                      className="px-2.5 py-1.5 rounded-lg text-xs font-medium bg-slate-800 hover:bg-slate-700 text-slate-200 border border-slate-700 disabled:opacity-50"
                    >
                      Revert
                    </button>
                  ) : (
                    <button
                      onClick={() => onApply([tweak.id])}
                      disabled={busy}
                      className="px-2.5 py-1.5 rounded-lg text-xs font-medium bg-sky-600/20 hover:bg-sky-600/35 text-sky-300 border border-sky-500/30 disabled:opacity-50"
                    >
                      Apply
                    </button>
                  )}
                </div>
              </div>

              {isExpanded && tweak.operations && tweak.operations.length > 0 && (
                <div className="px-10 pb-3 pt-2 border-t border-slate-800/60 bg-[#0c1018] space-y-1">
                  {tweak.operations.map((op, i) => (
                    <div key={i} className="text-[11px] font-mono text-slate-400">
                      <span className="text-sky-400">{op.hive}</span>\{op.path}\
                      <span className="text-slate-200">{op.name}</span> ={' '}
                      <span className="text-emerald-300">{op.value}</span> ({op.type})
                    </div>
                  ))}
                </div>
              )}
            </div>
          );
        })}
      </div>
    </div>
  );
};
