'use client';

import { useState } from 'react';
import { LocationSelector } from '@/components/LocationSelector';
import { InteractiveMap } from '@/components/InteractiveMap';
import { EnergyConfiguration } from '@/components/EnergyConfiguration';
import { MetricsGrid } from '@/components/MetricsGrid';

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

export default function Home() {
  const [selectedLocation, setSelectedLocation] = useState<{ 
    lat: number; 
    lng: number; 
    address: string;
  } | null>(null);
  
  const [solarConfig, setSolarConfig] = useState<SolarConfig | null>(null);
  const [windConfig, setWindConfig] = useState<WindConfig | null>(null);

  const handleLocationSelect = (lat: number, lng: number, address: string) => {
    setSelectedLocation({ lat, lng, address });
    console.log('Location selected:', { lat, lng, address });
  };

  const handleConfigChange = (solar: SolarConfig, wind: WindConfig) => {
    setSolarConfig(solar);
    setWindConfig(wind);
  };

  const handleRunEstimator = () => {
    if (!selectedLocation) {
      alert('Please select a location first');
      return;
    }
    console.log('Running estimator with:', {
      location: selectedLocation,
      solar: solarConfig,
      wind: windConfig,
    });
    // TODO: Call API with config and location
  };

  return (
    <div className="flex flex-col lg:flex-row h-[calc(100vh-4rem)]">
      
      {/* Left Sidebar - Configuration */}
      <div className="w-full lg:w-96 bg-surface-container border-r-2 border-black overflow-y-auto">
        <div className="p-6">
          <div className="mb-6">
            <div className="flex items-center gap-2 mb-4">
              <span className="material-symbols-outlined text-primary">
                tune
              </span>
              <h2 className="text-lg font-bold text-light font-space-grotesk">
                CONFIGURATION
              </h2>
            </div>
            <EnergyConfiguration
              onConfigChange={handleConfigChange}
              onRunEstimator={handleRunEstimator}
            />
          </div>
        </div>
      </div>

      {/* Main Content Area */}
      <div className="flex-1 flex flex-col overflow-hidden">
        
        {/* Location Search Section */}
        <div className="p-6 bg-surface-container border-b-2 border-black">
          <div className="mb-2 flex items-center gap-2">
            <span className="material-symbols-outlined text-primary">
              search
            </span>
            <h2 className="text-lg font-bold text-light font-space-grotesk">
              SELECT LOCATION
            </h2>
          </div>
          <LocationSelector 
            onLocationSelect={handleLocationSelect}
            selectedLocation={selectedLocation}
          />
        </div>

        {/* Interactive Map */}
        <div className="flex-1 p-6 bg-dark">
          <InteractiveMap
            center={selectedLocation ? { lat: selectedLocation.lat, lng: selectedLocation.lng } : undefined}
            zoom={selectedLocation ? 13 : 10}
            onLocationSelect={handleLocationSelect}
            selectedLocation={selectedLocation ? { lat: selectedLocation.lat, lng: selectedLocation.lng } : null}
          />
        </div>

        {/* Metrics Grid */}
        <div className="p-6 bg-surface-container border-t-2 border-black">
          <MetricsGrid />
        </div>

      </div>

    </div>
  );
}
