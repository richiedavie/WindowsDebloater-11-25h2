import React, { useEffect, useState } from 'react';
import { ShieldCheck, ShieldAlert, Play, RotateCcw, Clock } from 'lucide-react';
import type {
  UpdatePolicyConfig,
  PolicyGuardStatus,
} from '../../bindings/windows11-debre/internal/models';

interface UpdatesViewProps {
  config: UpdatePolicyConfig | null;
  guardStatus: PolicyGuardStatus | null;
  busy: boolean;
  onApplyConfig: (cfg: UpdatePolicyConfig) => void;
  onTogglePolicyGuard: (enabled: boolean) => void;
  onTriggerPolicyGuardNow: () => void;
  onResetAll: () => void;
}

export const UpdatesView: React.FC<UpdatesViewProps> = ({
  config,
  guardStatus,
  busy,
  onApplyConfig,
  onTogglePolicyGuard,
  onTriggerPolicyGuardNow,
  onResetAll,
}) => {
  const [draft, setDraft] = useState<UpdatePolicyConfig>({
    lockTargetRelease: false,
    targetReleaseVersion: '24H2',
    securityOnlyNoReboot: false,
    excludeDriverUpdates: false,
    disableDeliveryOpt: false,
    disableUpdateServices: false,
    policyGuardEnabled: false,
    policyGuardLastRun: '',
  });

  useEffect(() => {
    if (config) {
      setDraft(config);
    }
  }, [config]);

  return (
    <div className="space-y-6">
      <div className="flex flex-wrap items-center justify-between gap-3">
        <div>
          <h1 className="text-xl font-semibold text-white">
            Updates, Feature Blocker & Post-Update PolicyGuard
          </h1>
          <p className="text-xs text-slate-400 mt-1">
            Control Windows 11 feature upgrades and guard{' '}
            <code className="text-sky-300">HKLM\SOFTWARE\Policies</code> keys against cumulative update resets.
          </p>
        </div>

        <div className="flex items-center gap-2">
          <button
            onClick={onResetAll}
            disabled={busy}
            className="inline-flex items-center gap-1.5 px-3 py-2 rounded-lg text-xs font-medium bg-slate-800 hover:bg-slate-700 text-slate-200 border border-slate-700 transition-colors disabled:opacity-50"
          >
            <RotateCcw className="w-3.5 h-3.5" />
            Reset Defaults
          </button>
          <button
            onClick={() => onApplyConfig(draft)}
            disabled={busy}
            className="px-4 py-2 rounded-lg text-xs font-medium bg-sky-600 hover:bg-sky-500 text-white transition-colors disabled:opacity-50"
          >
            Apply Update Policies
          </button>
        </div>
      </div>

      {/* Dedicated Post-Update PolicyGuard Card */}
      <div className="p-5 rounded-xl bg-emerald-950/20 border border-emerald-500/30 space-y-4">
        <div className="flex flex-wrap items-start justify-between gap-4">
          <div className="flex items-start gap-3 max-w-2xl">
            <div className="p-2.5 rounded-lg bg-emerald-500/15 text-emerald-300 mt-0.5">
              <ShieldCheck className="w-5 h-5" />
            </div>
            <div className="space-y-1">
              <div className="flex items-center gap-2">
                <h2 className="text-sm font-semibold text-white">
                  Post-Update Policy Re-Apply Task (Windows11-debre-PolicyGuard)
                </h2>
                <span
                  className={`px-2 py-0.5 rounded-full text-[10px] font-medium border ${
                    guardStatus?.registered
                      ? 'bg-emerald-500/15 text-emerald-300 border-emerald-500/30'
                      : 'bg-slate-800 text-slate-400 border-slate-700'
                  }`}
                >
                  {guardStatus?.registered ? 'Registered' : 'Inactive'}
                </span>
              </div>
              <p className="text-xs text-slate-300 leading-relaxed">
                Registers a lightweight Scheduled Task (<code className="text-emerald-300">Windows11-debre-PolicyGuard</code>) running{' '}
                <code className="text-emerald-300">--apply-policy-guard</code> headlessly at system startup and post-Windows Update (EventID 19) to re-enforce{' '}
                <code className="text-emerald-300">HKLM\SOFTWARE\Policies</code> keys if a cumulative update resets them. Cleanly unregistered during snapshot rollback.
              </p>
            </div>
          </div>

          <div className="flex items-center gap-2">
            <button
              onClick={() => onTogglePolicyGuard(!guardStatus?.registered)}
              disabled={busy}
              className={`px-3.5 py-2 rounded-lg text-xs font-medium transition-colors disabled:opacity-50 ${
                guardStatus?.registered
                  ? 'bg-rose-600/20 hover:bg-rose-600/30 text-rose-200 border border-rose-500/30'
                  : 'bg-emerald-600 hover:bg-emerald-500 text-white'
              }`}
            >
              {guardStatus?.registered ? 'Disable & Unregister Task' : 'Enable PolicyGuard Task'}
            </button>
            {guardStatus?.registered && (
              <button
                onClick={onTriggerPolicyGuardNow}
                disabled={busy}
                className="inline-flex items-center gap-1.5 px-3 py-2 rounded-lg text-xs font-medium bg-slate-800 hover:bg-slate-700 text-slate-200 border border-slate-700 disabled:opacity-50"
              >
                <Play className="w-3.5 h-3.5 text-emerald-400" />
                Enforce Now
              </button>
            )}
          </div>
        </div>

        <div className="grid grid-cols-1 sm:grid-cols-3 gap-3 pt-2 border-t border-emerald-500/15 text-xs">
          <div className="p-2.5 rounded-lg bg-[#0c111a] border border-slate-800/80">
            <div className="text-[11px] text-slate-400">Guarded HKLM Policy Keys</div>
            <div className="font-mono text-white font-semibold mt-0.5">
              {guardStatus?.enforcedKeyCount ?? 0} keys
            </div>
          </div>
          <div className="p-2.5 rounded-lg bg-[#0c111a] border border-slate-800/80">
            <div className="text-[11px] text-slate-400">Triggers</div>
            <div className="text-slate-200 mt-0.5 truncate">
              {guardStatus?.nextTriggerDesc || 'Startup + Update EventID 19'}
            </div>
          </div>
          <div className="p-2.5 rounded-lg bg-[#0c111a] border border-slate-800/80">
            <div className="text-[11px] text-slate-400 flex items-center gap-1">
              <Clock className="w-3 h-3" /> Last Enforcement Run
            </div>
            <div className="font-mono text-slate-200 mt-0.5">
              {guardStatus?.lastRun || 'Never'}
            </div>
          </div>
        </div>
      </div>

      {/* Windows Update Policies */}
      <div className="grid grid-cols-1 lg:grid-cols-2 gap-4">
        <div className="p-4 rounded-xl bg-[#111622] border border-slate-800/80 space-y-4">
          <h3 className="text-sm font-semibold text-white">Feature & Quality Update Policies</h3>

          <label className="flex items-start justify-between gap-4 cursor-pointer">
            <div>
              <div className="text-xs font-medium text-slate-200">
                Lock Target Release Version
              </div>
              <div className="text-[11px] text-slate-400">
                Prevents automatic feature upgrades (e.g. keeps system on 24H2 or 25H2 while receiving security patches).
              </div>
            </div>
            <input
              type="checkbox"
              checked={draft.lockTargetRelease}
              onChange={(e) => setDraft({ ...draft, lockTargetRelease: e.target.checked })}
              className="mt-1 accent-sky-500 w-4 h-4"
            />
          </label>

          {draft.lockTargetRelease && (
            <div className="flex items-center gap-3 pl-2">
              <span className="text-xs text-slate-400">Target Release:</span>
              <select
                value={draft.targetReleaseVersion}
                onChange={(e) => setDraft({ ...draft, targetReleaseVersion: e.target.value })}
                className="px-2.5 py-1 rounded-lg text-xs bg-[#0b0e14] border border-slate-700 text-slate-200"
              >
                <option value="23H2">23H2</option>
                <option value="24H2">24H2</option>
                <option value="25H2">25H2</option>
              </select>
            </div>
          )}

          <label className="flex items-start justify-between gap-4 cursor-pointer">
            <div>
              <div className="text-xs font-medium text-slate-200">
                Notify Before Download & No Auto-Reboot
              </div>
              <div className="text-[11px] text-slate-400">
                Sets <code className="text-sky-300">AUOptions=2</code> and{' '}
                <code className="text-sky-300">NoAutoRebootWithLoggedOnUsers=1</code>.
              </div>
            </div>
            <input
              type="checkbox"
              checked={draft.securityOnlyNoReboot}
              onChange={(e) => setDraft({ ...draft, securityOnlyNoReboot: e.target.checked })}
              className="mt-1 accent-sky-500 w-4 h-4"
            />
          </label>

          <label className="flex items-start justify-between gap-4 cursor-pointer">
            <div>
              <div className="text-xs font-medium text-slate-200">
                Exclude Driver Updates from Windows Update
              </div>
              <div className="text-[11px] text-slate-400">
                Prevents Windows Update from overwriting GPU/chipset drivers (<code className="text-sky-300">ExcludeWUDriversInQualityUpdate=1</code>).
              </div>
            </div>
            <input
              type="checkbox"
              checked={draft.excludeDriverUpdates}
              onChange={(e) => setDraft({ ...draft, excludeDriverUpdates: e.target.checked })}
              className="mt-1 accent-sky-500 w-4 h-4"
            />
          </label>

          <label className="flex items-start justify-between gap-4 cursor-pointer">
            <div>
              <div className="text-xs font-medium text-slate-200">
                Disable Delivery Optimization P2P Uploads
              </div>
              <div className="text-[11px] text-slate-400">
                Sets <code className="text-sky-300">DODownloadMode=0</code> so your PC does not upload update chunks to peers.
              </div>
            </div>
            <input
              type="checkbox"
              checked={draft.disableDeliveryOpt}
              onChange={(e) => setDraft({ ...draft, disableDeliveryOpt: e.target.checked })}
              className="mt-1 accent-sky-500 w-4 h-4"
            />
          </label>
        </div>

        {/* Aggressive Update Service Blocker */}
        <div className="p-4 rounded-xl bg-rose-950/15 border border-rose-500/30 space-y-4">
          <div className="flex items-center gap-2 text-rose-300">
            <ShieldAlert className="w-4 h-4" />
            <h3 className="text-sm font-semibold">Aggressive Update Service Blocker</h3>
          </div>
          <p className="text-xs text-slate-400 leading-relaxed">
            Per Safe Service Defaults, <code className="text-rose-300">Start = 4 (Disabled)</code> for{' '}
            <code className="text-rose-300">wuauserv</code> and <code className="text-rose-300">UsoSvc</code> is isolated to this explicit toggle. Disabling them halts all Windows Updates and Microsoft Store installs until re-enabled.
          </p>

          <label className="flex items-start justify-between gap-4 p-3 rounded-lg bg-[#0c1018] border border-rose-500/20 cursor-pointer">
            <div>
              <div className="text-xs font-semibold text-rose-200">
                Hard-Disable wuauserv & UsoSvc (Start = 4)
              </div>
              <div className="text-[11px] text-slate-400 mt-0.5">
                Use only when you want updates completely paused.
              </div>
            </div>
            <input
              type="checkbox"
              checked={draft.disableUpdateServices}
              onChange={(e) => setDraft({ ...draft, disableUpdateServices: e.target.checked })}
              className="mt-1 accent-rose-500 w-4 h-4"
            />
          </label>
        </div>
      </div>
    </div>
  );
};
