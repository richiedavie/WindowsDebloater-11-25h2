import React from 'react';
import {
  Cpu,
  ShieldCheck,
  Sparkles,
  BotOff,
  ServerCog,
  PackageMinus,
  History,
  ArrowRight,
  CheckCircle2,
  AlertTriangle,
} from 'lucide-react';
import type {
  SystemInfo,
  TweakState,
  ServiceState,
  AppState,
  Snapshot,
} from '../../bindings/windows11-debre/internal/models';
import type { NavTab } from '../components/Sidebar';

interface DashboardViewProps {
  sysInfo: SystemInfo | null;
  tweaks: TweakState[];
  services: ServiceState[];
  apps: AppState[];
  snapshots: Snapshot[];
  busy: boolean;
  onApplyPreset: (presetId: string) => void;
  onNavigate: (tab: NavTab) => void;
  onCreateRestorePoint: () => void;
}

export const DashboardView: React.FC<DashboardViewProps> = ({
  sysInfo,
  tweaks,
  services,
  apps,
  snapshots,
  busy,
  onApplyPreset,
  onNavigate,
  onCreateRestorePoint,
}) => {
  const tweaksApplied = tweaks.filter((t) => t.applied).length;
  const servicesOpt = services.filter((s) => s.optimized).length;
  const appsInstalled = apps.filter((a) => a.installed).length;
  const wsai = services.find((s) => s.name === 'WSAIFabricSvc');
  const recallPolicy = tweaks.find((t) => t.id === 'ai-recall-policy');

  return (
    <div className="space-y-6">
      <div className="flex flex-wrap items-center justify-between gap-4">
        <div>
          <h1 className="text-xl font-semibold text-white tracking-tight">
            System Optimization Overview
          </h1>
          <p className="text-xs text-slate-400 mt-1">
            Reversible, policy-first Windows 11 hardening compiled directly in Go + Wails v3.
          </p>
        </div>
        <button
          onClick={onCreateRestorePoint}
          disabled={busy}
          className="px-3.5 py-2 rounded-lg text-xs font-medium bg-slate-800 hover:bg-slate-700 text-slate-200 border border-slate-700 transition-colors disabled:opacity-50"
        >
          Create Windows Restore Point
        </button>
      </div>

      {/* Telemetry Summary Cards */}
      <div className="grid grid-cols-1 sm:grid-cols-2 lg:grid-cols-4 gap-4">
        <div className="p-4 rounded-xl bg-[#111622] border border-slate-800/80 space-y-2">
          <div className="flex items-center justify-between text-xs text-slate-400">
            <span>Host Environment</span>
            <Cpu className="w-4 h-4 text-sky-400" />
          </div>
          <div className="text-sm font-semibold text-white truncate">
            {sysInfo ? sysInfo.osName : 'Loading...'}
          </div>
          <div className="text-[11px] text-slate-400 font-mono">
            Build {sysInfo?.buildNumber ?? '—'} · {sysInfo?.architecture ?? 'x64'}
          </div>
        </div>

        <div className="p-4 rounded-xl bg-[#111622] border border-slate-800/80 space-y-2">
          <div className="flex items-center justify-between text-xs text-slate-400">
            <span>24H2/25H2 Recall & AI</span>
            <BotOff className="w-4 h-4 text-purple-400" />
          </div>
          <div className="flex items-center gap-2">
            {recallPolicy?.applied ? (
              <span className="text-sm font-semibold text-emerald-400">Policy Locked</span>
            ) : (
              <span className="text-sm font-semibold text-amber-300">Unprotected</span>
            )}
          </div>
          <div className="text-[11px] text-slate-400">
            DISM Recall: <span className="font-mono text-slate-200">{sysInfo?.recallFeatureState ?? 'Unknown'}</span> · WSAIFabricSvc:{' '}
            <span className="font-mono text-slate-200">
              {wsai?.currentStart === 3 ? 'Manual (3)' : wsai?.currentStart === 2 ? 'Auto (2)' : 'N/A'}
            </span>
          </div>
        </div>

        <div className="p-4 rounded-xl bg-[#111622] border border-slate-800/80 space-y-2">
          <div className="flex items-center justify-between text-xs text-slate-400">
            <span>PolicyGuard Task</span>
            <ShieldCheck className="w-4 h-4 text-emerald-400" />
          </div>
          <div className="text-sm font-semibold text-white">
            {sysInfo?.policyGuardActive ? (
              <span className="text-emerald-400">Active & Guarded</span>
            ) : (
              <span className="text-slate-400">Not Registered</span>
            )}
          </div>
          <div className="text-[11px] text-slate-400">
            Post-update HKLM policy re-enforcement
          </div>
        </div>

        <div className="p-4 rounded-xl bg-[#111622] border border-slate-800/80 space-y-2">
          <div className="flex items-center justify-between text-xs text-slate-400">
            <span>Safety Snapshots</span>
            <History className="w-4 h-4 text-sky-400" />
          </div>
          <div className="text-sm font-semibold text-white">
            {snapshots.length} Saved Point{snapshots.length === 1 ? '' : 's'}
          </div>
          <div className="text-[11px] text-slate-400">
            Full registry, service & PolicyGuard rollback
          </div>
        </div>
      </div>

      {/* One-Click Reversible Presets */}
      <div className="space-y-3">
        <div className="flex items-center gap-2">
          <Sparkles className="w-4 h-4 text-sky-400" />
          <h2 className="text-sm font-semibold text-slate-200">One-Click Reversible Presets</h2>
        </div>

        <div className="grid grid-cols-1 lg:grid-cols-3 gap-4">
          <div className="p-4 rounded-xl bg-[#111622] border border-slate-800/80 flex flex-col justify-between gap-4">
            <div className="space-y-1.5">
              <div className="flex items-center justify-between">
                <span className="text-sm font-semibold text-white">Safe Essentials</span>
                <span className="px-2 py-0.5 rounded-full text-[10px] font-medium bg-emerald-500/15 text-emerald-300 border border-emerald-500/30">
                  Zero-Risk
                </span>
              </div>
              <p className="text-xs text-slate-400 leading-relaxed">
                Applies all Safe policy tweaks and shifts Safe background services (including{' '}
                <code className="text-sky-300">WSAIFabricSvc</code>) to Manual (3) while disabling{' '}
                <code className="text-rose-300">DiagTrack</code>.
              </p>
            </div>
            <button
              onClick={() => onApplyPreset('safe')}
              disabled={busy}
              className="w-full py-2 rounded-lg text-xs font-medium bg-emerald-600/20 hover:bg-emerald-600/30 text-emerald-200 border border-emerald-500/30 transition-colors disabled:opacity-50"
            >
              Apply Safe Essentials
            </button>
          </div>

          <div className="p-4 rounded-xl bg-[#111622] border border-purple-500/25 flex flex-col justify-between gap-4">
            <div className="space-y-1.5">
              <div className="flex items-center justify-between">
                <span className="text-sm font-semibold text-white">AI & Privacy Lock (24H2/25H2)</span>
                <span className="px-2 py-0.5 rounded-full text-[10px] font-medium bg-purple-500/15 text-purple-300 border border-purple-500/30">
                  Recommended
                </span>
              </div>
              <p className="text-xs text-slate-400 leading-relaxed">
                Locks Windows Recall & Click to Do policies, disables Copilot, removes DISM Recall feature, sets{' '}
                <code className="text-sky-300">WSAIFabricSvc</code> to Manual (3), and minimizes telemetry.
              </p>
            </div>
            <button
              onClick={() => onApplyPreset('ai-privacy')}
              disabled={busy}
              className="w-full py-2 rounded-lg text-xs font-medium bg-purple-600/25 hover:bg-purple-600/35 text-purple-200 border border-purple-500/30 transition-colors disabled:opacity-50"
            >
              Apply AI & Privacy Lock
            </button>
          </div>

          <div className="p-4 rounded-xl bg-[#111622] border border-slate-800/80 flex flex-col justify-between gap-4">
            <div className="space-y-1.5">
              <div className="flex items-center justify-between">
                <span className="text-sm font-semibold text-white">Full Reversible Debloat</span>
                <span className="px-2 py-0.5 rounded-full text-[10px] font-medium bg-amber-500/15 text-amber-300 border border-amber-500/30">
                  Comprehensive
                </span>
              </div>
              <p className="text-xs text-slate-400 leading-relaxed">
                Applies all policy tweaks, optimizes all non-update services to Safe Defaults, and uninstalls Safe pre-installed AppX bloatware.
              </p>
            </div>
            <button
              onClick={() => onApplyPreset('full-reversible')}
              disabled={busy}
              className="w-full py-2 rounded-lg text-xs font-medium bg-sky-600/25 hover:bg-sky-600/35 text-sky-200 border border-sky-500/30 transition-colors disabled:opacity-50"
            >
              Apply Full Reversible Debloat
            </button>
          </div>
        </div>
      </div>

      {/* Quick Status Breakdown */}
      <div className="grid grid-cols-1 md:grid-cols-3 gap-4">
        <button
          onClick={() => onNavigate('tweaks')}
          className="p-4 rounded-xl bg-[#111622] hover:bg-[#151c2c] border border-slate-800/80 text-left transition-colors group"
        >
          <div className="flex items-center justify-between">
            <span className="text-xs font-medium text-slate-300 flex items-center gap-2">
              <CheckCircle2 className="w-4 h-4 text-emerald-400" />
              Policy & UI Tweaks
            </span>
            <ArrowRight className="w-4 h-4 text-slate-500 group-hover:text-sky-400 transition-colors" />
          </div>
          <div className="mt-2 text-lg font-semibold text-white font-mono">
            {tweaksApplied} / {tweaks.length} Active
          </div>
        </button>

        <button
          onClick={() => onNavigate('services')}
          className="p-4 rounded-xl bg-[#111622] hover:bg-[#151c2c] border border-slate-800/80 text-left transition-colors group"
        >
          <div className="flex items-center justify-between">
            <span className="text-xs font-medium text-slate-300 flex items-center gap-2">
              <ServerCog className="w-4 h-4 text-sky-400" />
              Background Services
            </span>
            <ArrowRight className="w-4 h-4 text-slate-500 group-hover:text-sky-400 transition-colors" />
          </div>
          <div className="mt-2 text-lg font-semibold text-white font-mono">
            {servicesOpt} / {services.length} Optimized
          </div>
        </button>

        <button
          onClick={() => onNavigate('apps')}
          className="p-4 rounded-xl bg-[#111622] hover:bg-[#151c2c] border border-slate-800/80 text-left transition-colors group"
        >
          <div className="flex items-center justify-between">
            <span className="text-xs font-medium text-slate-300 flex items-center gap-2">
              <PackageMinus className="w-4 h-4 text-amber-400" />
              Removable AppX Packages
            </span>
            <ArrowRight className="w-4 h-4 text-slate-500 group-hover:text-sky-400 transition-colors" />
          </div>
          <div className="mt-2 text-lg font-semibold text-white font-mono">
            {appsInstalled} Installed
          </div>
        </button>
      </div>

      {sysInfo?.isSimulated && (
        <div className="p-3.5 rounded-xl bg-sky-500/10 border border-sky-500/25 flex items-center gap-3 text-xs text-sky-200">
          <AlertTriangle className="w-4 h-4 text-sky-400 shrink-0" />
          <span>
            Running in <strong>Linux Simulator Mode</strong> ({sysInfo.dataDir}). All registry, service, DISM, PolicyGuard, and WIM operations are persisted locally for testing; cross-compile with <code className="font-mono text-sky-300">GOOS=windows</code> for live Windows 11 execution.
          </span>
        </div>
      )}
    </div>
  );
};
