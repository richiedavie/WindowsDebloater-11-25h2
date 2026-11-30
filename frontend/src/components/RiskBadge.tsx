import React from 'react';

export const RiskBadge: React.FC<{ risk: string }> = ({ risk }) => {
  const styles: Record<string, string> = {
    Safe: 'bg-emerald-500/15 text-emerald-300 border-emerald-500/30',
    Moderate: 'bg-amber-500/15 text-amber-300 border-amber-500/30',
    Aggressive: 'bg-rose-500/15 text-rose-300 border-rose-500/30',
  };
  return (
    <span
      className={`inline-flex items-center px-2 py-0.5 rounded-full text-[11px] font-medium border ${
        styles[risk] ?? 'bg-slate-700/40 text-slate-300 border-slate-600/40'
      }`}
    >
      {risk}
    </span>
  );
};

export const StartTypeBadge: React.FC<{ start: number }> = ({ start }) => {
  if (start === 2) {
    return (
      <span className="inline-flex items-center px-2 py-0.5 rounded text-[11px] font-mono bg-slate-800 text-slate-300 border border-slate-700">
        Auto (2)
      </span>
    );
  }
  if (start === 3) {
    return (
      <span className="inline-flex items-center px-2 py-0.5 rounded text-[11px] font-mono bg-sky-500/15 text-sky-300 border border-sky-500/30">
        Manual (3)
      </span>
    );
  }
  if (start === 4) {
    return (
      <span className="inline-flex items-center px-2 py-0.5 rounded text-[11px] font-mono bg-rose-500/15 text-rose-300 border border-rose-500/30">
        Disabled (4)
      </span>
    );
  }
  return (
    <span className="inline-flex items-center px-2 py-0.5 rounded text-[11px] font-mono bg-slate-800/60 text-slate-500 border border-slate-800">
      N/A
    </span>
  );
};
