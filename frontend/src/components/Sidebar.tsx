import React from 'react';
import {
  LayoutDashboard,
  Sliders,
  ServerCog,
  PackageMinus,
  ShieldAlert,
  Disc,
  History,
  ShieldCheck,
} from 'lucide-react';

export type NavTab =
  | 'dashboard'
  | 'tweaks'
  | 'services'
  | 'apps'
  | 'updates'
  | 'wim'
  | 'snapshots';

interface SidebarProps {
  activeTab: NavTab;
  onSelect: (tab: NavTab) => void;
  counts: {
    tweaksApplied: number;
    tweaksTotal: number;
    servicesOptimized: number;
    servicesTotal: number;
    appsInstalled: number;
    snapshots: number;
    policyGuardActive: boolean;
  };
}

export const Sidebar: React.FC<SidebarProps> = ({ activeTab, onSelect, counts }) => {
  const navItems: Array<{
    id: NavTab;
    label: string;
    icon: React.ReactNode;
    badge?: string;
    accent?: boolean;
  }> = [
    {
      id: 'dashboard',
      label: 'Overview',
      icon: <LayoutDashboard className="w-4 h-4" />,
    },
    {
      id: 'tweaks',
      label: 'AI & Privacy Tweaks',
      icon: <Sliders className="w-4 h-4" />,
      badge: `${counts.tweaksApplied}/${counts.tweaksTotal}`,
    },
    {
      id: 'services',
      label: 'Background Services',
      icon: <ServerCog className="w-4 h-4" />,
      badge: `${counts.servicesOptimized}/${counts.servicesTotal}`,
    },
    {
      id: 'apps',
      label: 'AppX Debloater',
      icon: <PackageMinus className="w-4 h-4" />,
      badge: `${counts.appsInstalled}`,
    },
    {
      id: 'updates',
      label: 'Updates & PolicyGuard',
      icon: <ShieldAlert className="w-4 h-4" />,
      accent: counts.policyGuardActive,
    },
    {
      id: 'wim',
      label: 'Offline WIM Mode',
      icon: <Disc className="w-4 h-4" />,
    },
    {
      id: 'snapshots',
      label: 'Snapshots & Rollback',
      icon: <History className="w-4 h-4" />,
      badge: `${counts.snapshots}`,
    },
  ];

  return (
    <aside className="w-64 shrink-0 bg-[#0f131b] border-r border-slate-800/80 flex flex-col select-none">
      <div className="px-4 py-4 border-b border-slate-800/80 flex items-center gap-3">
        <div className="w-9 h-9 rounded-lg bg-sky-500/15 border border-sky-500/30 flex items-center justify-center text-sky-400">
          <ShieldCheck className="w-5 h-5" />
        </div>
        <div>
          <div className="text-sm font-semibold tracking-tight text-slate-100">
            Windows11-debre
          </div>
          <div className="text-[11px] text-slate-400">Policy-First Debloater</div>
        </div>
      </div>

      <nav className="flex-1 p-2.5 space-y-1 overflow-y-auto">
        {navItems.map((item) => {
          const active = activeTab === item.id;
          return (
            <button
              key={item.id}
              onClick={() => onSelect(item.id)}
              className={`w-full flex items-center justify-between px-3 py-2.5 rounded-lg text-xs font-medium transition-colors ${
                active
                  ? 'bg-sky-500/15 text-sky-300 border border-sky-500/30'
                  : 'text-slate-400 hover:text-slate-200 hover:bg-slate-800/50 border border-transparent'
              }`}
            >
              <span className="flex items-center gap-2.5">
                {item.icon}
                <span>{item.label}</span>
              </span>
              {item.badge !== undefined && (
                <span
                  className={`px-1.5 py-0.5 rounded text-[10px] font-mono ${
                    active
                      ? 'bg-sky-500/20 text-sky-200'
                      : 'bg-slate-800 text-slate-400'
                  }`}
                >
                  {item.badge}
                </span>
              )}
              {item.accent && (
                <span className="w-2 h-2 rounded-full bg-emerald-400 shadow-[0_0_8px_rgba(52,211,153,0.7)]" />
              )}
            </button>
          );
        })}
      </nav>

      <div className="p-3 border-t border-slate-800/80 text-[11px] text-slate-500 space-y-1">
        <div className="flex items-center justify-between">
          <span>Architecture</span>
          <span className="text-slate-300 font-mono">Wails v3</span>
        </div>
        <div className="flex items-center justify-between">
          <span>Zero .bat / .ps1</span>
          <span className="text-emerald-400 font-medium">Compiled Go</span>
        </div>
      </div>
    </aside>
  );
};
