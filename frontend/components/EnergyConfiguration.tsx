'use client';

import { useState } from 'react';
import { Input, Button, Card } from './ui';

interface SolarConfig {
  area: number;
  efficiency: number;
  systemLossFactor: number;
}

interface WindConfig {
  diameter: number;
  efficiency: number;
  hubHeight: number;
  ratedPower: number;
  capacityFactor: number;
}

interface EnergyConfigurationProps {
  onConfigChange: (solar: SolarConfig, wind: WindConfig) => void;
  onRunEstimator: () => void;
}

export function EnergyConfiguration({ onConfigChange, onRunEstimator }: EnergyConfigurationProps) {
  // Solar defaults
  const [solarArea, setSolarArea] = useState(20);
  const [solarEfficiency, setSolarEfficiency] = useState(18);
  const [systemLossFactor, setSystemLossFactor] = useState(0.85);

  // Wind defaults
  const [windDiameter, setWindDiameter] = useState(5);
  const [windEfficiency, setWindEfficiency] = useState(35);
  const [hubHeight, setHubHeight] = useState(30);
  const [ratedPower, setRatedPower] = useState(10);
  const [capacityFactor, setCapacityFactor] = useState(0.3);

  const [activeTab, setActiveTab] = useState<'solar' | 'wind'>('solar');

  const handleSubmit = () => {
    const solarConfig: SolarConfig = {
      area: solarArea,
      efficiency: solarEfficiency,
      systemLossFactor,
    };

    const windConfig: WindConfig = {
      diameter: windDiameter,
      efficiency: windEfficiency,
      hubHeight,
      ratedPower,
      capacityFactor,
    };

    onConfigChange(solarConfig, windConfig);
    onRunEstimator();
  };

  return (
    <Card variant="standard" className="p-0">
      {/* Tab Headers */}
      <div className="flex border-b-2 border-black">
        <button
          onClick={() => setActiveTab('solar')}
          className={`flex-1 px-4 py-3 font-space-grotesk font-bold text-sm transition-colors ${
            activeTab === 'solar'
              ? 'bg-yellow-green text-dark'
              : 'bg-surface-container text-gray-400 hover:text-light'
          }`}
        >
          <span className="material-symbols-outlined text-base align-middle mr-2">
            wb_sunny
          </span>
          SOLAR
        </button>
        <button
          onClick={() => setActiveTab('wind')}
          className={`flex-1 px-4 py-3 font-space-grotesk font-bold text-sm border-l-2 border-black transition-colors ${
            activeTab === 'wind'
              ? 'bg-cyan text-dark'
              : 'bg-surface-container text-gray-400 hover:text-light'
          }`}
        >
          <span className="material-symbols-outlined text-base align-middle mr-2">
            air
          </span>
          WIND
        </button>
      </div>

      {/* Tab Content */}
      <div className="p-6">
        {activeTab === 'solar' && (
          <div className="space-y-4">
            <div>
              <label className="block text-xs font-space-grotesk font-bold text-gray-400 mb-2">
                PANEL AREA (m²)
              </label>
              <Input
                type="number"
                value={solarArea}
                onChange={(e) => setSolarArea(Number(e.target.value))}
                min={1}
                step={1}
                unit="m²"
              />
              <p className="text-xs text-gray-500 mt-1 font-mono">
                Total solar panel surface area
              </p>
            </div>

            <div>
              <label className="block text-xs font-space-grotesk font-bold text-gray-400 mb-2">
                PANEL EFFICIENCY (%)
              </label>
              <Input
                type="number"
                value={solarEfficiency}
                onChange={(e) => setSolarEfficiency(Number(e.target.value))}
                min={0}
                max={100}
                step={0.1}
                unit="%"
              />
              <p className="text-xs text-gray-500 mt-1 font-mono">
                Typical range: 15-22%
              </p>
            </div>

            <div>
              <label className="block text-xs font-space-grotesk font-bold text-gray-400 mb-2">
                SYSTEM LOSS FACTOR
              </label>
              <Input
                type="number"
                value={systemLossFactor}
                onChange={(e) => setSystemLossFactor(Number(e.target.value))}
                min={0}
                max={1}
                step={0.01}
              />
              <p className="text-xs text-gray-500 mt-1 font-mono">
                Accounts for wiring, inverter losses (0.8-0.9)
              </p>
            </div>
          </div>
        )}

        {activeTab === 'wind' && (
          <div className="space-y-4">
            <div>
              <label className="block text-xs font-space-grotesk font-bold text-gray-400 mb-2">
                ROTOR DIAMETER (m)
              </label>
              <Input
                type="number"
                value={windDiameter}
                onChange={(e) => setWindDiameter(Number(e.target.value))}
                min={1}
                step={0.1}
                unit="m"
              />
              <p className="text-xs text-gray-500 mt-1 font-mono">
                Turbine blade diameter
              </p>
            </div>

            <div>
              <label className="block text-xs font-space-grotesk font-bold text-gray-400 mb-2">
                TURBINE EFFICIENCY (%)
              </label>
              <Input
                type="number"
                value={windEfficiency}
                onChange={(e) => setWindEfficiency(Number(e.target.value))}
                min={0}
                max={100}
                step={0.1}
                unit="%"
              />
              <p className="text-xs text-gray-500 mt-1 font-mono">
                Power coefficient (Cp), typical: 30-45%
              </p>
            </div>

            <div>
              <label className="block text-xs font-space-grotesk font-bold text-gray-400 mb-2">
                HUB HEIGHT (m)
              </label>
              <Input
                type="number"
                value={hubHeight}
                onChange={(e) => setHubHeight(Number(e.target.value))}
                min={1}
                step={1}
                unit="m"
              />
              <p className="text-xs text-gray-500 mt-1 font-mono">
                Height of turbine center above ground
              </p>
            </div>

            <div>
              <label className="block text-xs font-space-grotesk font-bold text-gray-400 mb-2">
                RATED POWER (kW)
              </label>
              <Input
                type="number"
                value={ratedPower}
                onChange={(e) => setRatedPower(Number(e.target.value))}
                min={0.1}
                step={0.1}
                unit="kW"
              />
              <p className="text-xs text-gray-500 mt-1 font-mono">
                Maximum turbine power output
              </p>
            </div>

            <div>
              <label className="block text-xs font-space-grotesk font-bold text-gray-400 mb-2">
                CAPACITY FACTOR
              </label>
              <Input
                type="number"
                value={capacityFactor}
                onChange={(e) => setCapacityFactor(Number(e.target.value))}
                min={0}
                max={1}
                step={0.01}
              />
              <p className="text-xs text-gray-500 mt-1 font-mono">
                Typical range: 0.2-0.4
              </p>
            </div>
          </div>
        )}

        {/* Run Button */}
        <div className="mt-6 pt-6 border-t-2 border-gray-800">
          <Button
            variant="primary"
            onClick={handleSubmit}
            className="w-full"
          >
            <span className="material-symbols-outlined text-base align-middle mr-2">
              play_arrow
            </span>
            RUN ESTIMATOR
          </Button>
        </div>
      </div>
    </Card>
  );
}
