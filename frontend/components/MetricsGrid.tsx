'use client';

import { MetricCard, ProgressBar } from './ui';

interface MetricsGridProps {
  production?: number;
  co2Offset?: number;
  networkHealth?: number;
}

export function MetricsGrid({ 
  production = 1.2, 
  co2Offset = 420, 
  networkHealth = 99.8 
}: MetricsGridProps) {
  return (
    <div className="grid grid-cols-1 md:grid-cols-3 gap-6">
      
      {/* Est. Production */}
      <MetricCard
        label="Est. Production"
        value={production.toFixed(1)}
        unit="MWh"
        color="primary"
        icon={<span className="material-symbols-outlined text-3xl">bolt</span>}
      >
        <ProgressBar 
          value={85} 
          color="primary" 
          showPercentage 
          animated 
        />
        <p className="font-label text-xs text-on-surface-variant mt-2 uppercase tracking-wider">
          Monthly Target: 1.4 MWh
        </p>
      </MetricCard>

      {/* CO2 Offset */}
      <MetricCard
        label="CO2 Offset"
        value={co2Offset}
        unit="Kg"
        color="secondary"
        icon={<span className="material-symbols-outlined text-3xl">eco</span>}
      >
        <div className="mt-4 p-3 bg-surface-container-lowest border-2 border-secondary-container">
          <p className="font-label text-xs text-on-surface-variant uppercase tracking-wider">
            Equivalent to
          </p>
          <p className="font-body text-sm text-secondary-container font-bold mt-1">
            52 trees planted
          </p>
        </div>
      </MetricCard>

      {/* Network Health */}
      <MetricCard
        label="Network Health"
        value={networkHealth.toFixed(1)}
        unit="%"
        color="tertiary"
        icon={<span className="material-symbols-outlined text-3xl">health_and_safety</span>}
      >
        <div className="mt-4 space-y-2">
          <div className="flex items-center justify-between">
            <span className="font-label text-xs text-on-surface-variant uppercase">
              Uptime
            </span>
            <span className="font-headline text-sm text-[#00daf3] font-bold">
              99.9%
            </span>
          </div>
          <ProgressBar value={99.9} color="tertiary" height="sm" />
          
          <div className="flex items-center justify-between">
            <span className="font-label text-xs text-on-surface-variant uppercase">
              Efficiency
            </span>
            <span className="font-headline text-sm text-[#00daf3] font-bold">
              98.2%
            </span>
          </div>
          <ProgressBar value={98.2} color="tertiary" height="sm" />
        </div>
      </MetricCard>

    </div>
  );
}
