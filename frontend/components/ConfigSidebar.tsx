'use client';

import { useState } from 'react';
import { Input, Button, Badge } from './ui';

interface ConfigSidebarProps {
  onRunEstimator?: (config: EnergyConfig) => void;
}

interface EnergyConfig {
  solar: {
    area: number;
    efficiency: number;
    systemLossFactor: number;
  };
  wind: {
    rotorDiameter: number;
    hubHeight: number;
    efficiency: number;
    ratedPower: number;
    capacityFactor: number;
  };
}

export function ConfigSidebar({ onRunEstimator }: ConfigSidebarProps) {
  const [config, setConfig] = useState<EnergyConfig>({
    solar: {
      area: 20,
      efficiency: 18,
      systemLossFactor: 0.75,
    },
    wind: {
      rotorDiameter: 10,
      hubHeight: 10,
      efficiency: 35,
      ratedPower: 5000,
      capacityFactor: 0.3,
    },
  });

  const handleSubmit = (e: React.FormEvent) => {
    e.preventDefault();
    onRunEstimator?.(config);
  };

  return (
    <aside className="w-full md:w-80 lg:w-96 bg-surface-container-high border-r-2 border-black p-6 overflow-y-auto">
      
      {/* Header */}
      <div className="flex items-center justify-between mb-6">
        <h2 className="font-headline font-black text-xl text-on-surface uppercase tracking-tight">
          Grid Inputs
        </h2>
        <Badge variant="nominal">Config</Badge>
      </div>

      <form onSubmit={handleSubmit} className="space-y-8">
        
        {/* Solar Parameters */}
        <section>
          <div className="flex items-center gap-2 mb-4">
            <span className="material-symbols-outlined text-secondary-container text-2xl" style={{ fontVariationSettings: "'FILL' 1" }}>
              wb_sunny
            </span>
            <h3 className="font-label font-bold text-sm text-on-surface uppercase tracking-wider">
              Solar Parameters
            </h3>
          </div>
          
          <div className="space-y-4">
            <Input
              label="Surface Area"
              type="number"
              value={config.solar.area}
              onChange={(e) => setConfig({
                ...config,
                solar: { ...config.solar, area: parseFloat(e.target.value) || 0 }
              })}
              unit="m²"
              placeholder="20"
            />
            
            <Input
              label="Cell Efficiency"
              type="number"
              value={config.solar.efficiency}
              onChange={(e) => setConfig({
                ...config,
                solar: { ...config.solar, efficiency: parseFloat(e.target.value) || 0 }
              })}
              unit="%"
              placeholder="18"
            />
            
            <Input
              label="System Loss Factor"
              type="number"
              step="0.01"
              value={config.solar.systemLossFactor}
              onChange={(e) => setConfig({
                ...config,
                solar: { ...config.solar, systemLossFactor: parseFloat(e.target.value) || 0 }
              })}
              placeholder="0.75"
            />
          </div>
        </section>

        {/* Wind Parameters */}
        <section>
          <div className="flex items-center gap-2 mb-4">
            <span className="material-symbols-outlined text-[#00daf3] text-2xl" style={{ fontVariationSettings: "'FILL' 1" }}>
              air
            </span>
            <h3 className="font-label font-bold text-sm text-on-surface uppercase tracking-wider">
              Wind Parameters
            </h3>
          </div>
          
          <div className="space-y-4">
            <Input
              label="Rotor Diameter"
              type="number"
              value={config.wind.rotorDiameter}
              onChange={(e) => setConfig({
                ...config,
                wind: { ...config.wind, rotorDiameter: parseFloat(e.target.value) || 0 }
              })}
              unit="m"
              placeholder="10"
            />
            
            <Input
              label="Hub Height"
              type="number"
              value={config.wind.hubHeight}
              onChange={(e) => setConfig({
                ...config,
                wind: { ...config.wind, hubHeight: parseFloat(e.target.value) || 0 }
              })}
              unit="m"
              placeholder="10"
            />
            
            <Input
              label="Efficiency"
              type="number"
              value={config.wind.efficiency}
              onChange={(e) => setConfig({
                ...config,
                wind: { ...config.wind, efficiency: parseFloat(e.target.value) || 0 }
              })}
              unit="%"
              placeholder="35"
            />
            
            <Input
              label="Rated Power"
              type="number"
              value={config.wind.ratedPower}
              onChange={(e) => setConfig({
                ...config,
                wind: { ...config.wind, ratedPower: parseFloat(e.target.value) || 0 }
              })}
              unit="W"
              placeholder="5000"
            />
            
            <Input
              label="Capacity Factor"
              type="number"
              step="0.01"
              value={config.wind.capacityFactor}
              onChange={(e) => setConfig({
                ...config,
                wind: { ...config.wind, capacityFactor: parseFloat(e.target.value) || 0 }
              })}
              placeholder="0.3"
            />
          </div>
        </section>

        {/* Run Button */}
        <Button type="submit" variant="primary" className="w-full flex items-center justify-center gap-2">
          <span className="material-symbols-outlined">play_arrow</span>
          Run Estimator
        </Button>

        {/* Mini Metric Card */}
        <div className="bg-surface-container-lowest border-2 border-outline p-4">
          <p className="font-label text-xs font-bold text-on-surface-variant uppercase tracking-widest mb-2">
            Local Grid Load
          </p>
          <p className="font-headline font-black text-2xl text-primary-container mb-3">
            84.2 <span className="text-base font-label">GW</span>
          </p>
          
          {/* Mini Bar Chart */}
          <div className="flex items-end gap-1 h-12">
            {[65, 78, 45, 89, 72, 56, 84, 92, 67, 75, 88, 70].map((height, i) => (
              <div
                key={i}
                className="flex-1 bg-primary-container transition-all duration-300 hover:bg-primary-fixed"
                style={{ height: `${height}%` }}
              />
            ))}
          </div>
        </div>

      </form>
    </aside>
  );
}
