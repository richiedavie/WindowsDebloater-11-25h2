import React, { useState } from 'react';
import { Terminal, ChevronUp, ChevronDown, Trash2 } from 'lucide-react';
import type { LogEntry } from '../../bindings/windows11-debre/internal/models';

interface ActivityConsoleProps {
  logs: LogEntry[];
  onClear: () => void;
}

export const ActivityConsole: React.FC<ActivityConsoleProps> = ({ logs, onClear }) => {
  const [open, setOpen] = useState(false);

  const levelColor = (lvl: string) => {
    switch (lvl) {
      case 'SUCCESS':
        return 'text-emerald-400';
      case 'WARN':
        return 'text-amber-400';
      case 'ERROR':
        return 'text-rose-400';
      default:
        return 'text-sky-400';
    }
  };

  const latest = logs.length > 0 ? logs[logs.length - 1] : null;

  return (
    <div className="border-t border-slate-800/80 bg-[#0b0e14] shrink-0">
      <div className="h-9 px-4 flex items-center justify-between text-xs">
        <button
          onClick={() => setOpen(!open)}
          className="flex items-center gap-2 text-slate-300 hover:text-white transition-colors"
        >
          <Terminal className="w-3.5 h-3.5 text-sky-400" />
          <span className="font-medium">Activity Console</span>
          <span className="px-1.5 py-0.5 rounded bg-slate-800 text-slate-400 font-mono text-[10px]">
            {logs.length}
          </span>
          {latest && !open && (
            <span className="text-[11px] text-slate-500 truncate max-w-md ml-2 font-mono">
              [{latest.source}] {latest.message}
            </span>
          )}
        </button>

        <div className="flex items-center gap-2">
          {open && (
            <button
              onClick={onClear}
              className="flex items-center gap-1 px-2 py-1 rounded text-[11px] text-slate-400 hover:text-slate-200 hover:bg-slate-800"
            >
              <Trash2 className="w-3 h-3" />
              Clear
            </button>
          )}
          <button
            onClick={() => setOpen(!open)}
            className="p-1 text-slate-400 hover:text-slate-200"
            aria-label="Toggle activity console"
          >
            {open ? <ChevronDown className="w-4 h-4" /> : <ChevronUp className="w-4 h-4" />}
          </button>
        </div>
      </div>

      {open && (
        <div className="h-44 overflow-y-auto px-4 pb-3 font-mono text-[11px] space-y-1 border-t border-slate-800/60 bg-[#080a0f]">
          {logs.length === 0 ? (
            <div className="text-slate-600 py-3">No activity recorded yet.</div>
          ) : (
            logs.map((entry, idx) => (
              <div key={idx} className="flex items-start gap-2.5 py-0.5">
                <span className="text-slate-600 shrink-0">{entry.timestamp}</span>
                <span className={`font-semibold w-14 shrink-0 ${levelColor(entry.level)}`}>
                  {entry.level}
                </span>
                <span className="text-slate-400 shrink-0">[{entry.source}]</span>
                <span className="text-slate-200 break-all">{entry.message}</span>
              </div>
            ))
          )}
        </div>
      )}
    </div>
  );
};
