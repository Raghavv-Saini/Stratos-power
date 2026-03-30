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
  // Solar defaults (set to empty strings to allow clearing)
  const [solarArea, setSolarArea] = useState<number | ''>('');
  const [solarEfficiency, setSolarEfficiency] = useState<number | ''>('');
  const [systemLossFactor, setSystemLossFactor] = useState<number | ''>('');

  // Wind defaults (set to empty strings to allow clearing)
  const [windDiameter, setWindDiameter] = useState<number | ''>('');
  const [windEfficiency, setWindEfficiency] = useState<number | ''>('');
  const [hubHeight, setHubHeight] = useState<number | ''>('');
  const [ratedPower, setRatedPower] = useState<number | ''>('');
  const [capacityFactor, setCapacityFactor] = useState<number | ''>('');

  const [activeTab, setActiveTab] = useState<'solar' | 'wind'>('solar');

  const handleSubmit = () => {
    // Validate that no fields are empty
    if (solarArea === '' || solarEfficiency === '' || systemLossFactor === '' ||
        windDiameter === '' || windEfficiency === '' || hubHeight === '' ||
        ratedPower === '' || capacityFactor === '') {
      alert('Please fill in all configuration fields before running the estimator.');
      return;
    }

    // Validate system loss factor range
    if (systemLossFactor < 0.7 || systemLossFactor > 0.9) {
      alert('System Loss Factor must be between 0.7 and 0.9');
      return;
    }

    const solarConfig: SolarConfig = {
      area: solarArea,
      efficiency: solarEfficiency,
      systemLossFactor: systemLossFactor,
    };

    const windConfig: WindConfig = {
      diameter: windDiameter,
      efficiency: windEfficiency,
      hubHeight: hubHeight,
      ratedPower: ratedPower,
      capacityFactor: capacityFactor,
    };

    // Update parent state first, then trigger run
    onConfigChange(solarConfig, windConfig);
    // Use setTimeout to ensure state is updated before running
    setTimeout(() => {
      onRunEstimator();
    }, 0);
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
                onChange={(e) => setSolarArea(e.target.value === '' ? '' : Number(e.target.value))}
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
                onChange={(e) => setSolarEfficiency(e.target.value === '' ? '' : Number(e.target.value))}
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
                onChange={(e) => setSystemLossFactor(e.target.value === '' ? '' : Number(e.target.value))}
                min={0.7}
                max={0.9}
                step={0.01}
              />
              <p className="text-xs text-gray-500 mt-1 font-mono">
                Accounts for wiring, inverter losses (0.7-0.9)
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
                onChange={(e) => setWindDiameter(e.target.value === '' ? '' : Number(e.target.value))}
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
                onChange={(e) => setWindEfficiency(e.target.value === '' ? '' : Number(e.target.value))}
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
                onChange={(e) => setHubHeight(e.target.value === '' ? '' : Number(e.target.value))}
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
                onChange={(e) => setRatedPower(e.target.value === '' ? '' : Number(e.target.value))}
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
                onChange={(e) => setCapacityFactor(e.target.value === '' ? '' : Number(e.target.value))}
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
            className="w-full bg-green-500 hover:bg-green-600 text-dark border-2 border-black"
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
