'use client';

import { MetricCard, ProgressBar } from './ui';

interface MetricsGridProps {
  solarOutput?: number;  // Monthly solar output in kWh
  windOutput?: number;   // Monthly wind output in kWh
}

export function MetricsGrid({ 
  solarOutput = 0, 
  windOutput = 0
}: MetricsGridProps) {
  // Calculate total monthly production in kWh
  const totalProduction = solarOutput + windOutput;
  
  // Calculate CO2 offset using EPA standard: 0.709 kg CO2 per kWh
  // This represents the carbon intensity of the US electricity grid average
  const co2OffsetKg = totalProduction * 0.709;
  
  // Calculate equivalent trees planted
  // One tree absorbs approximately 21.77 kg of CO2 per year
  const treesEquivalent = Math.round(co2OffsetKg / 21.77);

  return (
    <div className="grid grid-cols-1 md:grid-cols-3 gap-6">
      
      {/* Solar Output */}
      <MetricCard
        label="Solar Output"
        value={solarOutput.toFixed(1)}
        unit="kWh/month"
        color="primary"
        icon={<span className="material-symbols-outlined text-3xl">wb_sunny</span>}
      >
        <div className="mt-4 p-3 bg-surface-container-lowest border-2 border-primary-container">
          <p className="font-label text-xs text-on-surface-variant uppercase tracking-wider">
            Daily Average
          </p>
          <p className="font-body text-sm text-primary-container font-bold mt-1">
            {(solarOutput / 30).toFixed(1)} kWh/day
          </p>
        </div>
      </MetricCard>

      {/* Wind Output */}
      <MetricCard
        label="Wind Output"
        value={windOutput.toFixed(1)}
        unit="kWh/month"
        color="tertiary"
        icon={<span className="material-symbols-outlined text-3xl">air</span>}
      >
        <div className="mt-4 p-3 bg-surface-container-lowest border-2 border-[#00daf3]">
          <p className="font-label text-xs text-on-surface-variant uppercase tracking-wider">
            Daily Average
          </p>
          <p className="font-body text-sm text-[#00daf3] font-bold mt-1">
            {(windOutput / 30).toFixed(1)} kWh/day
          </p>
        </div>
      </MetricCard>

      {/* CO2 Offset */}
      <MetricCard
        label="CO2 Offset"
        value={co2OffsetKg.toFixed(0)}
        unit="kg/month"
        color="secondary"
        icon={<span className="material-symbols-outlined text-3xl">eco</span>}
      >
        <div className="mt-4 p-3 bg-surface-container-lowest border-2 border-secondary-container">
          <p className="font-label text-xs text-on-surface-variant uppercase tracking-wider">
            Equivalent to
          </p>
          <p className="font-body text-sm text-secondary-container font-bold mt-1">
            {treesEquivalent} {treesEquivalent === 1 ? 'tree' : 'trees'} planted
          </p>
          <p className="font-mono text-xs text-gray-500 mt-2">
            Based on EPA grid average (0.709 kg CO₂/kWh)
          </p>
        </div>
      </MetricCard>

    </div>
  );
}
