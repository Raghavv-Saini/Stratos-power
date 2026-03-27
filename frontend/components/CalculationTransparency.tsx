'use client';

import { useState } from 'react';
import { Card, Badge } from './ui';

interface SolarAssumptions {
  systemLossFactor: number;
  uncertaintyFactor: number;
  panelEfficiency: number;
  panelArea: number;
  dataSource: string;
  timestamp: string;
}

interface WindAssumptions {
  capacityFactor: number;
  uncertaintyFactor: number;
  airDensity: number;
  powerCoefficient: number;
  cutInSpeed: number;
  ratedSpeed: number;
  shutdownSpeed: number;
  hubHeight: number;
  rotorDiameter: number;
  dataSource: string;
  timestamp: string;
}

interface DataQuality {
  dataType: 'real-time' | 'historical' | 'estimated';
  confidenceLevel: 'high' | 'medium' | 'low';
  weatherDataAvailable: boolean;
  lastUpdated: string;
}

interface CalculationTransparencyProps {
  solarAssumptions: SolarAssumptions;
  windAssumptions: WindAssumptions;
  dataQuality: DataQuality;
}

export function CalculationTransparency({
  solarAssumptions,
  windAssumptions,
  dataQuality,
}: CalculationTransparencyProps) {
  const [expandedSection, setExpandedSection] = useState<'solar' | 'wind' | 'quality' | null>(null);

  const toggleSection = (section: 'solar' | 'wind' | 'quality') => {
    setExpandedSection(expandedSection === section ? null : section);
  };

  const getDataTypeBadge = (type: string) => {
    switch (type) {
      case 'real-time':
        return <Badge variant="live">Real-Time</Badge>;
      case 'historical':
        return <Badge variant="active">Historical</Badge>;
      case 'estimated':
        return <Badge variant="nominal">Estimated</Badge>;
      default:
        return <Badge variant="nominal">{type}</Badge>;
    }
  };

  const getConfidenceBadge = (level: string) => {
    switch (level) {
      case 'high':
        return <Badge variant="active">High Confidence</Badge>;
      case 'medium':
        return <Badge variant="nominal">Medium Confidence</Badge>;
      case 'low':
        return <Badge variant="warning">Low Confidence</Badge>;
      default:
        return <Badge variant="nominal">{level}</Badge>;
    }
  };

  return (
    <div className="space-y-4">
      <div className="flex items-center gap-2 mb-4">
        <span className="material-symbols-outlined text-primary">
          visibility
        </span>
        <h2 className="text-lg font-bold text-light font-space-grotesk">
          CALCULATION TRANSPARENCY
        </h2>
      </div>

      {/* Solar Assumptions */}
      <Card variant="standard" className="overflow-hidden">
        <button
          onClick={() => toggleSection('solar')}
          className="w-full px-6 py-4 flex items-center justify-between hover:bg-primary/5 transition-colors"
        >
          <div className="flex items-center gap-3">
            <span className="material-symbols-outlined text-yellow-green text-2xl">
              wb_sunny
            </span>
            <span className="text-base font-bold text-light font-space-grotesk">
              SOLAR CALCULATION ASSUMPTIONS
            </span>
          </div>
          <span className="material-symbols-outlined text-primary">
            {expandedSection === 'solar' ? 'expand_less' : 'expand_more'}
          </span>
        </button>

        {expandedSection === 'solar' && (
          <div className="px-6 pb-6 border-t-2 border-gray-800">
            <div className="grid grid-cols-1 md:grid-cols-2 gap-4 mt-4">
              <div>
                <div className="text-xs text-gray-400 font-space-grotesk mb-1">System Loss Factor</div>
                <div className="text-lg font-bold text-light font-mono">{solarAssumptions.systemLossFactor}</div>
                <div className="text-xs text-gray-500 font-mono mt-1">Wiring & inverter losses</div>
              </div>

              <div>
                <div className="text-xs text-gray-400 font-space-grotesk mb-1">Uncertainty Factor</div>
                <div className="text-lg font-bold text-light font-mono">{solarAssumptions.uncertaintyFactor}</div>
                <div className="text-xs text-gray-500 font-mono mt-1">Conservative estimate</div>
              </div>

              <div>
                <div className="text-xs text-gray-400 font-space-grotesk mb-1">Panel Efficiency</div>
                <div className="text-lg font-bold text-light font-mono">{solarAssumptions.panelEfficiency}%</div>
                <div className="text-xs text-gray-500 font-mono mt-1">Energy conversion rate</div>
              </div>

              <div>
                <div className="text-xs text-gray-400 font-space-grotesk mb-1">Panel Area</div>
                <div className="text-lg font-bold text-light font-mono">{solarAssumptions.panelArea} m²</div>
                <div className="text-xs text-gray-500 font-mono mt-1">Total surface area</div>
              </div>

              <div className="md:col-span-2">
                <div className="text-xs text-gray-400 font-space-grotesk mb-1">Data Source</div>
                <div className="text-sm text-light font-mono">{solarAssumptions.dataSource}</div>
              </div>

              <div className="md:col-span-2">
                <div className="text-xs text-gray-400 font-space-grotesk mb-1">Timestamp</div>
                <div className="text-sm text-gray-500 font-mono">{solarAssumptions.timestamp}</div>
              </div>
            </div>
          </div>
        )}
      </Card>

      {/* Wind Assumptions */}
      <Card variant="standard" className="overflow-hidden">
        <button
          onClick={() => toggleSection('wind')}
          className="w-full px-6 py-4 flex items-center justify-between hover:bg-primary/5 transition-colors"
        >
          <div className="flex items-center gap-3">
            <span className="material-symbols-outlined text-cyan text-2xl">
              air
            </span>
            <span className="text-base font-bold text-light font-space-grotesk">
              WIND CALCULATION ASSUMPTIONS
            </span>
          </div>
          <span className="material-symbols-outlined text-primary">
            {expandedSection === 'wind' ? 'expand_less' : 'expand_more'}
          </span>
        </button>

        {expandedSection === 'wind' && (
          <div className="px-6 pb-6 border-t-2 border-gray-800">
            <div className="grid grid-cols-1 md:grid-cols-2 gap-4 mt-4">
              <div>
                <div className="text-xs text-gray-400 font-space-grotesk mb-1">Capacity Factor</div>
                <div className="text-lg font-bold text-light font-mono">{windAssumptions.capacityFactor}</div>
                <div className="text-xs text-gray-500 font-mono mt-1">Average vs rated output</div>
              </div>

              <div>
                <div className="text-xs text-gray-400 font-space-grotesk mb-1">Uncertainty Factor</div>
                <div className="text-lg font-bold text-light font-mono">{windAssumptions.uncertaintyFactor}</div>
                <div className="text-xs text-gray-500 font-mono mt-1">Conservative estimate</div>
              </div>

              <div>
                <div className="text-xs text-gray-400 font-space-grotesk mb-1">Air Density</div>
                <div className="text-lg font-bold text-light font-mono">{windAssumptions.airDensity} kg/m³</div>
                <div className="text-xs text-gray-500 font-mono mt-1">Standard sea level</div>
              </div>

              <div>
                <div className="text-xs text-gray-400 font-space-grotesk mb-1">Power Coefficient (Cp)</div>
                <div className="text-lg font-bold text-light font-mono">{windAssumptions.powerCoefficient}</div>
                <div className="text-xs text-gray-500 font-mono mt-1">Turbine efficiency</div>
              </div>

              <div>
                <div className="text-xs text-gray-400 font-space-grotesk mb-1">Hub Height</div>
                <div className="text-lg font-bold text-light font-mono">{windAssumptions.hubHeight} m</div>
                <div className="text-xs text-gray-500 font-mono mt-1">Turbine center height</div>
              </div>

              <div>
                <div className="text-xs text-gray-400 font-space-grotesk mb-1">Rotor Diameter</div>
                <div className="text-lg font-bold text-light font-mono">{windAssumptions.rotorDiameter} m</div>
                <div className="text-xs text-gray-500 font-mono mt-1">Blade diameter</div>
              </div>

              <div className="md:col-span-2">
                <div className="text-xs text-gray-400 font-space-grotesk mb-2">Operating Limits</div>
                <div className="flex gap-4 flex-wrap">
                  <div>
                    <div className="text-xs text-gray-500 font-mono">Cut-in</div>
                    <div className="text-sm font-bold text-light font-mono">{windAssumptions.cutInSpeed} m/s</div>
                  </div>
                  <div>
                    <div className="text-xs text-gray-500 font-mono">Rated</div>
                    <div className="text-sm font-bold text-light font-mono">{windAssumptions.ratedSpeed} m/s</div>
                  </div>
                  <div>
                    <div className="text-xs text-gray-500 font-mono">Shutdown</div>
                    <div className="text-sm font-bold text-light font-mono">{windAssumptions.shutdownSpeed} m/s</div>
                  </div>
                </div>
              </div>

              <div className="md:col-span-2">
                <div className="text-xs text-gray-400 font-space-grotesk mb-1">Data Source</div>
                <div className="text-sm text-light font-mono">{windAssumptions.dataSource}</div>
              </div>

              <div className="md:col-span-2">
                <div className="text-xs text-gray-400 font-space-grotesk mb-1">Timestamp</div>
                <div className="text-sm text-gray-500 font-mono">{windAssumptions.timestamp}</div>
              </div>
            </div>
          </div>
        )}
      </Card>

      {/* Data Quality Indicators */}
      <Card variant="standard" className="overflow-hidden">
        <button
          onClick={() => toggleSection('quality')}
          className="w-full px-6 py-4 flex items-center justify-between hover:bg-primary/5 transition-colors"
        >
          <div className="flex items-center gap-3">
            <span className="material-symbols-outlined text-primary text-2xl">
              verified
            </span>
            <span className="text-base font-bold text-light font-space-grotesk">
              DATA QUALITY INDICATORS
            </span>
          </div>
          <span className="material-symbols-outlined text-primary">
            {expandedSection === 'quality' ? 'expand_less' : 'expand_more'}
          </span>
        </button>

        {expandedSection === 'quality' && (
          <div className="px-6 pb-6 border-t-2 border-gray-800">
            <div className="grid grid-cols-1 md:grid-cols-2 gap-4 mt-4">
              <div>
                <div className="text-xs text-gray-400 font-space-grotesk mb-2">Data Type</div>
                {getDataTypeBadge(dataQuality.dataType)}
              </div>

              <div>
                <div className="text-xs text-gray-400 font-space-grotesk mb-2">Confidence Level</div>
                {getConfidenceBadge(dataQuality.confidenceLevel)}
              </div>

              <div>
                <div className="text-xs text-gray-400 font-space-grotesk mb-2">Weather Data</div>
                <Badge variant={dataQuality.weatherDataAvailable ? 'active' : 'warning'}>
                  {dataQuality.weatherDataAvailable ? 'Available' : 'Unavailable'}
                </Badge>
              </div>

              <div>
                <div className="text-xs text-gray-400 font-space-grotesk mb-1">Last Updated</div>
                <div className="text-sm text-gray-500 font-mono">{dataQuality.lastUpdated}</div>
              </div>
            </div>
          </div>
        )}
      </Card>
    </div>
  );
}
