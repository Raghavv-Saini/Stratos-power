'use client';

import { useState, useEffect } from 'react';
import { useRouter } from 'next/navigation';
import dynamic from 'next/dynamic';
import { EnergyConfiguration } from '@/components/EnergyConfiguration';
import { MetricsGrid } from '@/components/MetricsGrid';
import { useEnergyEstimate } from '@/lib/hooks';
import type { EnergyEstimateParams } from '@/lib/api';
import { Button, Card } from '@/components/ui';

// Import LocationSelector
import { LocationSelector } from '@/components/LocationSelector';

// Dynamically import InteractiveMap with SSR disabled
const InteractiveMap = dynamic<{
  center?: { lat: number; lng: number };
  zoom?: number;
  onLocationSelect: (lat: number, lng: number, address: string) => void;
  selectedLocation?: { lat: number; lng: number } | null;
}>(
  () => import('@/components/InteractiveMap').then((mod) => mod.InteractiveMap),
  { ssr: false }
);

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
  const router = useRouter();
  const [selectedLocation, setSelectedLocation] = useState<{ 
    lat: number; 
    lng: number; 
    address: string;
  } | null>(null);
  
  const [solarConfig, setSolarConfig] = useState<SolarConfig | null>(null);
  const [windConfig, setWindConfig] = useState<WindConfig | null>(null);
  const [apiParams, setApiParams] = useState<EnergyEstimateParams | null>(null);

  // Fetch energy estimate when params are set
  const { data: energyData, isLoading, error } = useEnergyEstimate(apiParams);

  // Log API state changes
  useEffect(() => {
    if (apiParams) {
      console.log('API params set, fetching data...');
    }
    if (isLoading) {
      console.log('Loading energy data...');
    }
    if (error) {
      console.error('Error fetching energy data:', error);
    }
    if (energyData) {
      console.log('Energy data loaded:', energyData);
    }
  }, [apiParams, isLoading, error, energyData]);

  const handleLocationSelect = (lat: number, lng: number, address: string) => {
    setSelectedLocation({ lat, lng, address });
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

    // solarConfig and windConfig are guaranteed to be set by EnergyConfiguration
    // before this function is called
    if (!solarConfig || !windConfig) {
      return; // Should never happen, but safety check
    }

    console.log('Running estimator with:', { selectedLocation, solarConfig, windConfig });

    // Build API parameters
    const params: EnergyEstimateParams = {
      lat: selectedLocation.lat,
      lng: selectedLocation.lng,
      solar_area: solarConfig.area,
      solar_efficiency: solarConfig.efficiency,
      solar_loss_factor: solarConfig.systemLossFactor,
      wind_diameter: windConfig.diameter,
      wind_efficiency: windConfig.efficiency,
      wind_height: windConfig.hubHeight,
      wind_rated_power: windConfig.ratedPower,
      wind_capacity_factor: windConfig.capacityFactor,
    };

    console.log('API params:', params);
    setApiParams(params);
  };

  // Navigate to results when data is loaded - use useEffect to avoid render issues
  useEffect(() => {
    if (energyData && !isLoading) {
      console.log('Energy data received:', energyData);
      // Store data in sessionStorage for Results page
      sessionStorage.setItem('energyEstimate', JSON.stringify(energyData));
      sessionStorage.setItem('location', JSON.stringify(selectedLocation));
      console.log('Navigating to results page...');
      router.push('/results');
    }
  }, [energyData, isLoading, selectedLocation, router]);

  return (
    <div className="flex flex-col lg:flex-row min-h-screen">
      
      {/* Left Sidebar - Configuration */}
      <div className="w-full lg:w-96 bg-surface-container border-r-2 border-black">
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
      <div className="flex-1 flex flex-col">
        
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

        {/* Interactive Map - Larger fixed height */}
        <div className="h-[700px] p-6 bg-dark flex-shrink-0 relative z-0">
          <InteractiveMap
            key={selectedLocation ? `${selectedLocation.lat}-${selectedLocation.lng}` : 'default'}
            center={selectedLocation ? { lat: selectedLocation.lat, lng: selectedLocation.lng } : undefined}
            zoom={selectedLocation ? 13 : 10}
            onLocationSelect={handleLocationSelect}
            selectedLocation={selectedLocation ? { lat: selectedLocation.lat, lng: selectedLocation.lng } : null}
          />
        </div>

        {/* Loading/Error State */}
        {isLoading && (
          <div className="p-6 bg-surface-container border-t-2 border-black">
            <Card variant="standard" className="p-6">
              <div className="flex items-center gap-3">
                <span className="material-symbols-outlined text-primary text-2xl animate-spin">
                  progress_activity
                </span>
                <div>
                  <div className="text-base font-bold text-light font-space-grotesk">
                    CALCULATING ENERGY ESTIMATES...
                  </div>
                  <div className="text-sm text-gray-400 font-mono mt-1">
                    Fetching solar and wind data for your location
                  </div>
                </div>
              </div>
            </Card>
          </div>
        )}

        {error && (
          <div className="p-6 bg-surface-container border-t-2 border-black">
            <Card variant="standard" className="p-6 bg-red-500/10 border-red-500">
              <div className="flex items-start gap-3">
                <span className="material-symbols-outlined text-red-500 text-2xl">
                  error
                </span>
                <div className="flex-1">
                  <div className="text-base font-bold text-red-500 font-space-grotesk mb-2">
                    ERROR FETCHING DATA
                  </div>
                  <div className="text-sm text-gray-300 font-mono mb-4">
                    {error.message}
                  </div>
                  <Button
                    variant="secondary"
                    onClick={() => setApiParams(null)}
                  >
                    Try Again
                  </Button>
                </div>
              </div>
            </Card>
          </div>
        )}

        {/* Metrics Grid - Always visible, shows zeros initially */}
        <div className="p-6 bg-surface-container border-t-2 border-black pb-12">
          <MetricsGrid 
            solarOutput={energyData?.solar.monthly_output || 0}
            windOutput={energyData?.wind.monthly_output || 0}
          />
        </div>

      </div>

    </div>
  );
}
