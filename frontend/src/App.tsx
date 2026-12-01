import { useCallback, useEffect, useState } from 'react';
import { Events } from '@wailsio/runtime';
import { RefreshCw, ShieldCheck, ShieldAlert, CheckCircle2, AlertCircle } from 'lucide-react';
import {
  SystemService,
  TweakService,
  ServiceManagerService,
  AppXService,
  UpdateBlockerService,
  OfflineWimService,
  SnapshotService,
} from '../bindings/windows11-debre/internal/services';
import type {
  SystemInfo,
  TweakState,
  ServiceState,
  AppState,
  UpdatePolicyConfig,
  PolicyGuardStatus,
  WimSession,
  Snapshot,
  LogEntry,
  ActionResult,
  WimActionRequest,
} from '../bindings/windows11-debre/internal/models';
import { Sidebar, type NavTab } from './components/Sidebar';
import { ActivityConsole } from './components/ActivityConsole';
import { DashboardView } from './views/DashboardView';
import { TweaksView } from './views/TweaksView';
import { ServicesView } from './views/ServicesView';
import { AppsView } from './views/AppsView';
import { UpdatesView } from './views/UpdatesView';
import { OfflineWimView } from './views/OfflineWimView';
import { SnapshotsView } from './views/SnapshotsView';

function App() {
  const [activeTab, setActiveTab] = useState<NavTab>('dashboard');
  const [busy, setBusy] = useState(false);

  const [sysInfo, setSysInfo] = useState<SystemInfo | null>(null);
  const [tweaks, setTweaks] = useState<TweakState[]>([]);
  const [services, setServices] = useState<ServiceState[]>([]);
  const [apps, setApps] = useState<AppState[]>([]);
  const [updateCfg, setUpdateCfg] = useState<UpdatePolicyConfig | null>(null);
  const [guardStatus, setGuardStatus] = useState<PolicyGuardStatus | null>(null);
  const [wimSession, setWimSession] = useState<WimSession | null>(null);
  const [snapshots, setSnapshots] = useState<Snapshot[]>([]);
  const [logs, setLogs] = useState<LogEntry[]>([]);
  const [toast, setToast] = useState<{ ok: boolean; text: string } | null>(null);

  const showToast = useCallback((res: ActionResult) => {
    setToast({ ok: res.success, text: res.message });
    setTimeout(() => setToast(null), 4000);
  }, []);

  const refreshAll = useCallback(async () => {
    try {
      const [info, tw, sv, ap, uCfg, gStat, wim, snaps, initialLogs] = await Promise.all([
        SystemService.GetSystemInfo(),
        TweakService.ListTweaks(),
        ServiceManagerService.GetServicesStatus(),
        AppXService.ListApps(),
        UpdateBlockerService.GetUpdateConfig(),
        UpdateBlockerService.GetPolicyGuardStatus(),
        OfflineWimService.GetWimSession(),
        SnapshotService.ListSnapshots(),
        SystemService.GetLogs(),
      ]);
      setSysInfo(info);
      setTweaks(tw ?? []);
      setServices(sv ?? []);
      setApps(ap ?? []);
      setUpdateCfg(uCfg);
      setGuardStatus(gStat);
      setWimSession(wim);
      setSnapshots(snaps ?? []);
      setLogs(initialLogs ?? []);
    } catch (err) {
      console.error('Failed refreshing state:', err);
    }
  }, []);

  useEffect(() => {
    refreshAll();
    const unsubLog = Events.On('debre:log', (ev: { data: LogEntry }) => {
      if (ev?.data) {
        setLogs((prev) => [...prev.slice(-499), ev.data]);
      }
    });
    const unsubState = Events.On('debre:state-changed', () => {
      refreshAll();
    });
    return () => {
      unsubLog();
      unsubState();
    };
  }, [refreshAll]);

  const runAction = async (fn: () => Promise<ActionResult>) => {
    setBusy(true);
    try {
      const res = await fn();
      showToast(res);
      await refreshAll();
    } catch (err: unknown) {
      const msg = err instanceof Error ? err.message : String(err);
      setToast({ ok: false, text: msg });
      setTimeout(() => setToast(null), 5000);
    } finally {
      setBusy(false);
    }
  };

  return (
    <div className="h-screen w-screen flex bg-[#0b0e14] text-slate-100 overflow-hidden">
      <Sidebar
        activeTab={activeTab}
        onSelect={setActiveTab}
        counts={{
          tweaksApplied: tweaks.filter((t) => t.applied).length,
          tweaksTotal: tweaks.length,
          servicesOptimized: services.filter((s) => s.optimized).length,
          servicesTotal: services.length,
          appsInstalled: apps.filter((a) => a.installed).length,
          snapshots: snapshots.length,
          policyGuardActive: !!guardStatus?.registered,
        }}
      />

      <div className="flex-1 flex flex-col min-w-0">
        {/* Top Context Bar */}
        <header className="h-12 px-5 border-b border-slate-800/80 bg-[#0e121a] flex items-center justify-between shrink-0">
          <div className="flex items-center gap-3 text-xs">
            <span className="font-mono text-slate-300">
              {sysInfo ? `${sysInfo.hostname} · Build ${sysInfo.buildNumber}` : 'Detecting host...'}
            </span>
            {sysInfo?.isAdmin ? (
              <span className="inline-flex items-center gap-1 px-2 py-0.5 rounded-full text-[11px] bg-emerald-500/15 text-emerald-300 border border-emerald-500/30">
                <ShieldCheck className="w-3 h-3" />
                Elevated
              </span>
            ) : (
              <span className="inline-flex items-center gap-1 px-2 py-0.5 rounded-full text-[11px] bg-amber-500/15 text-amber-300 border border-amber-500/30">
                <ShieldAlert className="w-3 h-3" />
                Standard User
              </span>
            )}
            {sysInfo?.isSimulated && (
              <span className="px-2 py-0.5 rounded-full text-[11px] bg-sky-500/15 text-sky-300 border border-sky-500/30">
                Linux Simulator
              </span>
            )}
          </div>

          <div className="flex items-center gap-3">
            {guardStatus?.registered && (
              <span className="px-2.5 py-0.5 rounded-full text-[11px] bg-emerald-500/15 text-emerald-300 border border-emerald-500/30">
                PolicyGuard Active
              </span>
            )}
            <button
              onClick={refreshAll}
              disabled={busy}
              className="inline-flex items-center gap-1.5 px-2.5 py-1.5 rounded-lg text-xs text-slate-300 hover:text-white hover:bg-slate-800 transition-colors"
            >
              <RefreshCw className={`w-3.5 h-3.5 ${busy ? 'animate-spin' : ''}`} />
              Refresh
            </button>
          </div>
        </header>

        {/* Main Scrollable View */}
        <main className="flex-1 overflow-y-auto p-6">
          <div className="max-w-6xl mx-auto">
            {activeTab === 'dashboard' && (
              <DashboardView
                sysInfo={sysInfo}
                tweaks={tweaks}
                services={services}
                apps={apps}
                snapshots={snapshots}
                busy={busy}
                onApplyPreset={(id) => runAction(() => SystemService.ApplyPreset(id))}
                onNavigate={setActiveTab}
                onCreateRestorePoint={() =>
                  runAction(() => SystemService.CreateRestorePoint('Windows11-debre Restore Point'))
                }
              />
            )}

            {activeTab === 'tweaks' && (
              <TweaksView
                tweaks={tweaks}
                recallFeatureState={sysInfo?.recallFeatureState ?? 'Unknown'}
                busy={busy}
                onApply={(ids) => runAction(() => TweakService.ApplyTweaks(ids))}
                onRevert={(ids) => runAction(() => TweakService.RevertTweaks(ids))}
                onDisableRecall={() => runAction(() => TweakService.DisableRecallFeature())}
                onEnableRecall={() => runAction(() => TweakService.EnableRecallFeature())}
              />
            )}

            {activeTab === 'services' && (
              <ServicesView
                services={services}
                busy={busy}
                onApplyServicesWithOverrides={(names, overrides) =>
                  runAction(() =>
                    ServiceManagerService.ApplyServicesWithOverrides(names, overrides)
                  )
                }
                onRestoreServices={(names) => runAction(() => ServiceManagerService.RestoreServices(names))}
                onSetStartType={(name, startType) =>
                  runAction(() => ServiceManagerService.SetServiceStartType(name, startType))
                }
              />
            )}

            {activeTab === 'apps' && (
              <AppsView
                apps={apps}
                busy={busy}
                onRemoveApps={(ids) => runAction(() => AppXService.RemoveApps(ids))}
              />
            )}

            {activeTab === 'updates' && (
              <UpdatesView
                config={updateCfg}
                guardStatus={guardStatus}
                busy={busy}
                onApplyConfig={(cfg) => runAction(() => UpdateBlockerService.ApplyUpdateConfig(cfg))}
                onTogglePolicyGuard={(en) => runAction(() => UpdateBlockerService.SetPolicyGuard(en))}
                onTriggerPolicyGuardNow={() => runAction(() => UpdateBlockerService.TriggerPolicyGuardNow())}
                onResetAll={() => runAction(() => UpdateBlockerService.ResetUpdatePolicies())}
              />
            )}

            {activeTab === 'wim' && (
              <OfflineWimView
                session={wimSession}
                apps={apps}
                busy={busy}
                onInspect={(p) => {
                  setBusy(true);
                  OfflineWimService.InspectWim(p)
                    .then(() => refreshAll())
                    .finally(() => setBusy(false));
                }}
                onMount={(p, idx, dir) => runAction(() => OfflineWimService.MountWim(p, idx, dir))}
                onApplyPreset={(req: WimActionRequest) =>
                  runAction(() => OfflineWimService.ApplyOfflinePreset(req))
                }
                onUnmount={(commit) => runAction(() => OfflineWimService.UnmountWim(commit))}
              />
            )}

            {activeTab === 'snapshots' && (
              <SnapshotsView
                snapshots={snapshots}
                busy={busy}
                onCreateSnapshot={(lbl) => {
                  setBusy(true);
                  SnapshotService.CreateSnapshot(lbl)
                    .then(() => {
                      setToast({ ok: true, text: `Created snapshot: ${lbl}` });
                      setTimeout(() => setToast(null), 3500);
                      return refreshAll();
                    })
                    .finally(() => setBusy(false));
                }}
                onRollback={(id) => runAction(() => SnapshotService.RollbackSnapshot(id))}
                onDelete={(id) => {
                  setBusy(true);
                  SnapshotService.DeleteSnapshot(id)
                    .then(() => refreshAll())
                    .finally(() => setBusy(false));
                }}
              />
            )}
          </div>
        </main>

        <ActivityConsole
          logs={logs}
          onClear={() => {
            SystemService.ClearLogs();
            setLogs([]);
          }}
        />
      </div>

      {/* Toast Banner */}
      {toast && (
        <div
          className={`fixed bottom-12 right-5 z-50 flex items-center gap-2.5 px-4 py-2.5 rounded-xl border shadow-xl text-xs font-medium ${
            toast.ok
              ? 'bg-emerald-950/95 border-emerald-500/40 text-emerald-200'
              : 'bg-rose-950/95 border-rose-500/40 text-rose-200'
          }`}
        >
          {toast.ok ? (
            <CheckCircle2 className="w-4 h-4 text-emerald-400 shrink-0" />
          ) : (
            <AlertCircle className="w-4 h-4 text-rose-400 shrink-0" />
          )}
          <span>{toast.text}</span>
        </div>
      )}
    </div>
  );
}

export default App;
