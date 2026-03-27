'use client';

import { Badge } from './ui';

interface LogEntry {
  timestamp: string;
  level: 'INFO' | 'METRIC' | 'WARN' | 'SYSTEM' | 'LIVE';
  message: string;
}

const mockLogs: LogEntry[] = [
  { timestamp: '14:32:18', level: 'LIVE', message: 'SOLAR ARRAY VOLTAGE NOMINAL AT 240.2V' },
  { timestamp: '14:32:15', level: 'METRIC', message: 'WIND TURBINE RPM: 18.5 | TARGET: 18.0' },
  { timestamp: '14:32:12', level: 'INFO', message: 'GRID SYNCHRONIZATION COMPLETE' },
  { timestamp: '14:32:09', level: 'SYSTEM', message: 'INVERTER TEMPERATURE: 42.8°C' },
  { timestamp: '14:32:06', level: 'METRIC', message: 'BATTERY SOC: 87.3% | CHARGING' },
  { timestamp: '14:32:03', level: 'INFO', message: 'POWER OUTPUT: 1.2 MWH' },
  { timestamp: '14:32:00', level: 'LIVE', message: 'IRRADIANCE READING: 842 W/M²' },
  { timestamp: '14:31:57', level: 'SYSTEM', message: 'NETWORK HEALTH CHECK: PASSED' },
  { timestamp: '14:31:54', level: 'METRIC', message: 'WIND VELOCITY: 18.2 M/S | OPTIMAL' },
  { timestamp: '14:31:51', level: 'INFO', message: 'LOAD DISTRIBUTION: BALANCED' },
  { timestamp: '14:31:48', level: 'SYSTEM', message: 'SENSOR ARRAY STATUS: ALL NOMINAL' },
  { timestamp: '14:31:45', level: 'LIVE', message: 'GRID FREQUENCY: 60.0 HZ | STABLE' },
];

export function Terminal() {
  const getLevelColor = (level: LogEntry['level']) => {
    switch (level) {
      case 'LIVE':
        return 'text-primary-container';
      case 'METRIC':
        return 'text-[#00daf3]';
      case 'WARN':
        return 'text-secondary-container';
      case 'SYSTEM':
        return 'text-on-surface-variant';
      case 'INFO':
      default:
        return 'text-primary-container';
    }
  };

  return (
    <div className="bg-surface-dim border-2 border-black hard-shadow overflow-hidden">
      
      {/* Terminal Header */}
      <div className="flex items-center justify-between px-6 py-3 bg-surface-container-high border-b-2 border-black">
        <div className="flex items-center gap-3">
          {/* Traffic Light Dots */}
          <div className="flex items-center gap-2">
            <div className="w-3 h-3 rounded-full bg-error border border-black" />
            <div className="w-3 h-3 rounded-full bg-secondary-container border border-black" />
            <div className="w-3 h-3 rounded-full bg-primary-container border border-black" />
          </div>
          <span className="font-label text-xs font-bold text-on-surface-variant uppercase tracking-wider">
            Terminal System Log
          </span>
        </div>
        <Badge variant="active">Active</Badge>
      </div>

      {/* Terminal Content */}
      <div className="p-6 font-mono text-sm max-h-96 overflow-y-auto custom-scrollbar">
        <div className="space-y-1">
          {mockLogs.map((log, index) => (
            <div 
              key={index}
              className="flex items-start gap-4 hover:bg-surface-container-high/30 px-2 py-1 transition-colors"
            >
              {/* Timestamp */}
              <span className="text-on-surface-variant font-bold tabular-nums flex-shrink-0">
                [{log.timestamp}]
              </span>
              
              {/* Level */}
              <span className={`${getLevelColor(log.level)} font-bold uppercase flex-shrink-0 w-16`}>
                {log.level}
              </span>
              
              {/* Message */}
              <span className="text-on-surface italic flex-1">
                {log.message}
              </span>
              
              {/* Live Indicator */}
              {log.level === 'LIVE' && (
                <span className="w-2 h-2 rounded-full bg-primary-container pulse-glow flex-shrink-0 mt-1.5" />
              )}
            </div>
          ))}
        </div>
      </div>

      {/* Terminal Footer */}
      <div className="px-6 py-3 bg-surface-container-high border-t-2 border-black flex items-center justify-between">
        <span className="font-label text-xs text-on-surface-variant uppercase tracking-wider">
          {mockLogs.length} entries
        </span>
        <span className="font-label text-xs text-primary-container uppercase tracking-wider">
          Live monitoring active
        </span>
      </div>

      <style jsx>{`
        .custom-scrollbar::-webkit-scrollbar {
          width: 8px;
        }
        .custom-scrollbar::-webkit-scrollbar-track {
          background: #0e0e0e;
          border-left: 2px solid #000;
        }
        .custom-scrollbar::-webkit-scrollbar-thumb {
          background: #00ff41;
          border: 2px solid #000;
        }
        .custom-scrollbar::-webkit-scrollbar-thumb:hover {
          background: #00e639;
        }
      `}</style>
    </div>
  );
}
