import React, { useState } from 'react';
import { Disc, FolderOpen, HardDrive, CheckCircle2, AlertCircle } from 'lucide-react';
import type {
  WimSession,
  WimActionRequest,
  AppState,
} from '../../bindings/windows11-debre/internal/models';

interface OfflineWimViewProps {
  session: WimSession | null;
  apps: AppState[];
  busy: boolean;
  onInspect: (wimPath: string) => void;
  onMount: (wimPath: string, index: number, mountDir: string) => void;
  onApplyPreset: (req: WimActionRequest) => void;
  onUnmount: (commit: boolean) => void;
}

export const OfflineWimView: React.FC<OfflineWimViewProps> = ({
  session,
  apps,
  busy,
  onInspect,
  onMount,
  onApplyPreset,
  onUnmount,
}) => {
  const [wimPath, setWimPath] = useState(session?.wimPath || 'D:\\sources\\install.wim');
  const [mountDir, setMountDir] = useState(session?.mountDir || 'C:\\WimMount');
  const [selectedIndex, setSelectedIndex] = useState<number>(session?.mountedIndex || 6);

  const [applyRecallAI, setApplyRecallAI] = useState(true);
  const [applyPrivacy, setApplyPrivacy] = useState(true);
  const [disableRecallDism, setDisableRecallDism] = useState(true);
  const [applySafeServices, setApplySafeServices] = useState(true);
  const [removeSafeAppx, setRemoveSafeAppx] = useState(true);

  const handleApply = () => {
    const appIds = removeSafeAppx
      ? apps.filter((a) => a.offlineSupported && a.risk === 'Safe').map((a) => a.id)
      : [];
    onApplyPreset({
      applyRecallAndAIPolicies: applyRecallAI,
      applyPrivacyPolicies: applyPrivacy,
      disableRecallFeature: disableRecallDism,
      applySafeServices: applySafeServices,
      removeAppIDs: appIds,
    });
  };

  return (
    <div className="space-y-6">
      <div>
        <h1 className="text-xl font-semibold text-white">Offline WIM Image Servicing (DISM)</h1>
        <p className="text-xs text-slate-400 mt-1">
          Pre-debloat a Windows 11 <code className="text-sky-300">install.wim</code> before deployment: inject Recall & AI policy locks, disable{' '}
          <code className="text-sky-300">Recall</code> via DISM, set <code className="text-sky-300">WSAIFabricSvc=3</code>, and strip provisioned AppX packages.
        </p>
      </div>

      {/* Step 1 & 2: Inspect & Mount */}
      <div className="grid grid-cols-1 lg:grid-cols-2 gap-4">
        <div className="p-4 rounded-xl bg-[#111622] border border-slate-800/80 space-y-3">
          <div className="flex items-center gap-2 text-sm font-semibold text-white">
            <Disc className="w-4 h-4 text-sky-400" />
            1. Inspect WIM / ESD Image
          </div>
          <div className="flex gap-2">
            <input
              type="text"
              value={wimPath}
              onChange={(e) => setWimPath(e.target.value)}
              disabled={busy || !!session?.isMounted}
              className="flex-1 px-3 py-2 rounded-lg text-xs font-mono bg-[#0b0e14] border border-slate-800 text-slate-200 disabled:opacity-50"
              placeholder="D:\sources\install.wim"
            />
            <button
              onClick={() => onInspect(wimPath)}
              disabled={busy || !!session?.isMounted}
              className="px-3.5 py-2 rounded-lg text-xs font-medium bg-sky-600 hover:bg-sky-500 text-white disabled:opacity-40"
            >
              Inspect
            </button>
          </div>

          {session?.images && session.images.length > 0 && (
            <div className="space-y-1.5 pt-2">
              {session.images.map((img) => (
                <label
                  key={img.index}
                  className={`flex items-center justify-between p-2.5 rounded-lg border text-xs cursor-pointer ${
                    selectedIndex === img.index
                      ? 'bg-sky-500/15 border-sky-500/40 text-white'
                      : 'bg-[#0b0e14] border-slate-800 text-slate-300'
                  }`}
                >
                  <span className="flex items-center gap-2">
                    <input
                      type="radio"
                      name="wimIndex"
                      checked={selectedIndex === img.index}
                      onChange={() => setSelectedIndex(img.index)}
                      disabled={!!session.isMounted}
                      className="accent-sky-500"
                    />
                    <span className="font-mono text-sky-300">[{img.index}]</span>
                    <span className="font-medium">{img.name}</span>
                  </span>
                  <span className="font-mono text-[11px] text-slate-400">{img.architecture}</span>
                </label>
              ))}
            </div>
          )}
        </div>

        <div className="p-4 rounded-xl bg-[#111622] border border-slate-800/80 space-y-3">
          <div className="flex items-center gap-2 text-sm font-semibold text-white">
            <FolderOpen className="w-4 h-4 text-sky-400" />
            2. Mount & Session Control
          </div>
          <div className="flex gap-2">
            <input
              type="text"
              value={mountDir}
              onChange={(e) => setMountDir(e.target.value)}
              disabled={busy || !!session?.isMounted}
              className="flex-1 px-3 py-2 rounded-lg text-xs font-mono bg-[#0b0e14] border border-slate-800 text-slate-200 disabled:opacity-50"
              placeholder="C:\WimMount"
            />
            {!session?.isMounted ? (
              <button
                onClick={() => onMount(wimPath, selectedIndex, mountDir)}
                disabled={busy}
                className="px-3.5 py-2 rounded-lg text-xs font-medium bg-emerald-600 hover:bg-emerald-500 text-white disabled:opacity-40"
              >
                Mount Index {selectedIndex}
              </button>
            ) : (
              <span className="inline-flex items-center gap-1.5 px-3 py-2 rounded-lg text-xs font-medium bg-emerald-500/15 text-emerald-300 border border-emerald-500/30">
                <CheckCircle2 className="w-3.5 h-3.5" />
                Mounted
              </span>
            )}
          </div>

          <div className="p-3 rounded-lg bg-[#0b0e14] border border-slate-800 text-xs space-y-1">
            <div className="flex items-center justify-between text-slate-400">
              <span>Status:</span>
              <span className="text-slate-200 font-mono">
                {session?.isMounted
                  ? `Mounted Index ${session.mountedIndex} @ ${session.mountDir}`
                  : 'Unmounted'}
              </span>
            </div>
            {session?.lastOperation && (
              <div className="flex items-center justify-between text-slate-400">
                <span>Last Action:</span>
                <span className="text-sky-300 font-mono truncate max-w-xs">
                  {session.lastOperation}
                </span>
              </div>
            )}
          </div>

          {session?.isMounted && (
            <div className="flex items-center gap-2 pt-1">
              <button
                onClick={() => onUnmount(true)}
                disabled={busy}
                className="flex-1 py-2 rounded-lg text-xs font-medium bg-emerald-600 hover:bg-emerald-500 text-white disabled:opacity-40"
              >
                Commit & Unmount WIM
              </button>
              <button
                onClick={() => onUnmount(false)}
                disabled={busy}
                className="px-3.5 py-2 rounded-lg text-xs font-medium bg-rose-600/20 hover:bg-rose-600/30 text-rose-200 border border-rose-500/30 disabled:opacity-40"
              >
                Discard
              </button>
            </div>
          )}
        </div>
      </div>

      {/* Step 3: Offline Remediation Options */}
      <div className="p-4 rounded-xl bg-[#111622] border border-slate-800/80 space-y-4">
        <div className="flex items-center justify-between">
          <div className="flex items-center gap-2 text-sm font-semibold text-white">
            <HardDrive className="w-4 h-4 text-purple-400" />
            3. Offline Image Remediation Payload
          </div>
          <button
            onClick={handleApply}
            disabled={busy || !session?.isMounted}
            className="px-4 py-2 rounded-lg text-xs font-medium bg-purple-600 hover:bg-purple-500 text-white transition-colors disabled:opacity-40"
          >
            Inject into Mounted WIM
          </button>
        </div>

        {!session?.isMounted && (
          <div className="flex items-center gap-2 text-xs text-amber-300 bg-amber-500/10 border border-amber-500/25 rounded-lg p-2.5">
            <AlertCircle className="w-4 h-4 shrink-0" />
            Inspect and mount a WIM index above before injecting offline modifications.
          </div>
        )}

        <div className="grid grid-cols-1 md:grid-cols-2 gap-3 text-xs">
          <label className="flex items-start gap-3 p-3 rounded-lg bg-[#0b0e14] border border-slate-800 cursor-pointer">
            <input
              type="checkbox"
              checked={applyRecallAI}
              onChange={(e) => setApplyRecallAI(e.target.checked)}
              className="mt-0.5 accent-purple-500"
            />
            <div>
              <div className="font-medium text-white">Recall, Click to Do & Copilot Policy Locks</div>
              <div className="text-[11px] text-slate-400">
                Injects <code className="text-purple-300">DisableAIDataAnalysis=1</code>,{' '}
                <code className="text-purple-300">AllowRecallEnablement=0</code>, and Copilot locks into offline SOFTWARE hive.
              </div>
            </div>
          </label>

          <label className="flex items-start gap-3 p-3 rounded-lg bg-[#0b0e14] border border-slate-800 cursor-pointer">
            <input
              type="checkbox"
              checked={disableRecallDism}
              onChange={(e) => setDisableRecallDism(e.target.checked)}
              className="mt-0.5 accent-purple-500"
            />
            <div>
              <div className="font-medium text-white">DISM Offline Recall Feature Removal</div>
              <div className="text-[11px] text-slate-400">
                Runs <code className="text-purple-300">DISM /Image:&lt;mount&gt; /Disable-Feature /FeatureName:Recall /NoRestart</code>.
              </div>
            </div>
          </label>

          <label className="flex items-start gap-3 p-3 rounded-lg bg-[#0b0e14] border border-slate-800 cursor-pointer">
            <input
              type="checkbox"
              checked={applySafeServices}
              onChange={(e) => setApplySafeServices(e.target.checked)}
              className="mt-0.5 accent-purple-500"
            />
            <div>
              <div className="font-medium text-white">Offline Safe Service Defaults (WSAIFabricSvc=3)</div>
              <div className="text-[11px] text-slate-400">
                Sets <code className="text-sky-300">WSAIFabricSvc=3</code>, non-critical services to Manual (3), and <code className="text-rose-300">DiagTrack=4</code> in offline SYSTEM hive.
              </div>
            </div>
          </label>

          <label className="flex items-start gap-3 p-3 rounded-lg bg-[#0b0e14] border border-slate-800 cursor-pointer">
            <input
              type="checkbox"
              checked={applyPrivacy}
              onChange={(e) => setApplyPrivacy(e.target.checked)}
              className="mt-0.5 accent-purple-500"
            />
            <div>
              <div className="font-medium text-white">Offline Privacy & Telemetry Policies</div>
              <div className="text-[11px] text-slate-400">
                Injects minimal telemetry, Consumer Features block, and Activity History disable keys.
              </div>
            </div>
          </label>

          <label className="flex items-start gap-3 p-3 rounded-lg bg-[#0b0e14] border border-slate-800 cursor-pointer md:col-span-2">
            <input
              type="checkbox"
              checked={removeSafeAppx}
              onChange={(e) => setRemoveSafeAppx(e.target.checked)}
              className="mt-0.5 accent-purple-500"
            />
            <div>
              <div className="font-medium text-white">Strip Safe Provisioned AppX Bloatware</div>
              <div className="text-[11px] text-slate-400">
                Removes Clipchamp, Bing News/Weather, Solitaire, Copilot, and Consumer promos from the mounted image so they never provision on first boot.
              </div>
            </div>
          </label>
        </div>
      </div>
    </div>
  );
};
