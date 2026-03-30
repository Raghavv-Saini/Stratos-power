'use client';

import { useEffect, useState } from 'react';
import { useRouter } from 'next/navigation';
import { Badge, MetricCard } from '@/components/ui';
import { SensorTable } from '@/components/SensorTable';
import { LineChart } from '@/components/charts/LineChart';
import { Terminal } from '@/components/Terminal';
import type { EnergyEstimate } from '@/types/energy';

export default function AnalysisPage() {
  const router = useRouter();
  const [energyData, setEnergyData] = useState<EnergyEstimate | null>(null);
  const [isLoading, setIsLoading] = useState(true);

  useEffect(() => {
    // Load data from sessionStorage
    const storedData = sessionStorage.getItem('energyEstimate');

    if (storedData) {
      setEnergyData(JSON.parse(storedData));
    }
    
    setIsLoading(false);
  }, []);

  // If no data, show message to run estimator
  if (!isLoading && !energyData) {
    return (
      <div className="min-h-screen bg-background grid-bg flex items-center justify-center p-6">
        <div className="bg-surface-container-high border-2 border-black hard-shadow p-8 max-w-md">
          <div className="text-center">
            <span className="material-symbols-outlined text-primary text-6xl mb-4 block">
              info
            </span>
            <h2 className="text-xl font-bold text-light font-space-grotesk mb-3">
              NO DATA AVAILABLE
            </h2>
            <p className="text-gray-400 font-mono text-sm mb-6">
              Please run the energy estimator from the home page first.
            </p>
            <button
              onClick={() => router.push('/')}
              className="bg-primary text-black px-6 py-3 font-bold uppercase border-2 border-black hard-shadow"
            >
              Go to Home
            </button>
          </div>
        </div>
      </div>
    );
  }

  if (isLoading) {
    return (
      <div className="min-h-screen bg-background grid-bg flex items-center justify-center">
        <div className="text-center">
          <span className="material-symbols-outlined text-primary text-6xl animate-spin block mb-4">
            progress_activity
          </span>
          <p className="text-primary font-mono text-sm">Loading analysis...</p>
        </div>
      </div>
    );
  }

  const solar = energyData!.solar;
  const wind = energyData!.wind;

  return (
    <div className="min-h-screen bg-background grid-bg">
      <div className="max-w-7xl mx-auto px-4 sm:px-6 lg:px-8 py-12 space-y-8">
        
        {/* Header with Live Metrics */}
        <div className="flex flex-col md:flex-row items-start md:items-center justify-between gap-4">
          <div>
            <h1 className="font-headline font-black text-4xl md:text-5xl text-on-surface uppercase tracking-tight mb-2">
              System
              <br className="md:hidden" />
              <span className="italic text-primary-container"> Analysis</span>
            </h1>
            <p className="font-label text-sm text-on-surface-variant uppercase tracking-wider">
              Energy performance monitoring
            </p>
          </div>
          
          <div className="flex flex-wrap items-center gap-4">
            <div className="bg-surface-container-high border-2 border-primary-container hard-shadow-primary px-4 py-2">
              <p className="font-label text-xs text-on-surface-variant uppercase tracking-wider mb-1">
                Solar Irradiance
              </p>
              <p className="font-headline font-bold text-xl text-primary-container">
                {solar.irradiance.toFixed(1)} kWh/m²
              </p>
            </div>
            
            <div className="bg-surface-container-high border-2 border-[#00daf3] shadow-[4px_4px_0px_0px_#00daf3] px-4 py-2">
              <p className="font-label text-xs text-on-surface-variant uppercase tracking-wider mb-1">
                Wind Speed
              </p>
              <p className="font-headline font-bold text-xl text-[#00daf3]">
                {wind.avg_wind_speed.toFixed(1)} m/s
              </p>
            </div>
          </div>
        </div>

        {/* Sensor Table and Side Cards */}
        <div className="grid grid-cols-1 lg:grid-cols-12 gap-6">
          
          {/* Sensor Table - 8 columns */}
          <div className="lg:col-span-8">
            <SensorTable />
          </div>

          {/* Side Cards - 4 columns */}
          <div className="lg:col-span-4 space-y-6">
            
            {/* Energy Output Card */}
            <div className="bg-surface-container-high border-2 border-secondary-container hard-shadow p-6">
              <div className="flex items-center justify-between mb-4">
                <h3 className="font-headline font-black text-lg text-on-surface uppercase tracking-tight">
                  Daily Output
                </h3>
                <span className="material-symbols-outlined text-secondary-container text-2xl">
                  bolt
                </span>
              </div>
              
              <div className="space-y-4">
                <div>
                  <div className="flex items-center justify-between mb-2">
                    <span className="font-label text-xs text-on-surface-variant uppercase tracking-wider">
                      Solar
                    </span>
                    <span className="font-headline text-sm text-secondary-container font-bold">
                      {solar.daily_output.toFixed(1)} kWh
                    </span>
                  </div>
                  <div className="w-full h-2 bg-surface-container-lowest border-2 border-outline overflow-hidden">
                    <div 
                      className="h-full bg-secondary-container" 
                      style={{ width: `${Math.min((solar.daily_output / (solar.daily_output + wind.daily_output)) * 100, 100)}%` }} 
                    />
                  </div>
                </div>
                
                <div>
                  <div className="flex items-center justify-between mb-2">
                    <span className="font-label text-xs text-on-surface-variant uppercase tracking-wider">
                      Wind
                    </span>
                    <span className="font-headline text-sm text-secondary-container font-bold">
                      {wind.daily_output.toFixed(1)} kWh
                    </span>
                  </div>
                  <div className="w-full h-2 bg-surface-container-lowest border-2 border-outline overflow-hidden">
                    <div 
                      className="h-full bg-secondary-container" 
                      style={{ width: `${Math.min((wind.daily_output / (solar.daily_output + wind.daily_output)) * 100, 100)}%` }} 
                    />
                  </div>
                </div>
                
                <div>
                  <div className="flex items-center justify-between mb-2">
                    <span className="font-label text-xs text-on-surface-variant uppercase tracking-wider">
                      Total
                    </span>
                    <span className="font-headline text-sm text-secondary-container font-bold">
                      {(solar.daily_output + wind.daily_output).toFixed(1)} kWh
                    </span>
                  </div>
                  <div className="w-full h-2 bg-surface-container-lowest border-2 border-outline overflow-hidden">
                    <div className="h-full bg-secondary-container" style={{ width: '100%' }} />
                  </div>
                </div>
              </div>
            </div>

            {/* System Status Card */}
            <div className="bg-surface-container-high border-2 border-secondary-container hard-shadow p-6">
              <div className="flex items-center justify-between mb-4">
                <h3 className="font-headline font-black text-lg text-on-surface uppercase tracking-tight">
                  System Status
                </h3>
                <span className="material-symbols-outlined text-secondary-container text-2xl">
                  check_circle
                </span>
              </div>
              
              <div className="space-y-3">
                <div className="flex items-center justify-between">
                  <span className="font-label text-xs text-on-surface-variant uppercase tracking-wider">
                    Solar Confidence
                  </span>
                  <Badge variant="active">
                    {energyData!.data_quality.solar_confidence_level}
                  </Badge>
                </div>
                <div className="flex items-center justify-between">
                  <span className="font-label text-xs text-on-surface-variant uppercase tracking-wider">
                    Wind Confidence
                  </span>
                  <Badge variant="active">
                    {energyData!.data_quality.wind_confidence_level}
                  </Badge>
                </div>
                <div className="flex items-center justify-between">
                  <span className="font-label text-xs text-on-surface-variant uppercase tracking-wider">
                    Weather Data
                  </span>
                  <Badge variant={energyData!.data_quality.weather_data_available ? "active" : "inactive"}>
                    {energyData!.data_quality.weather_data_available ? 'Available' : 'Unavailable'}
                  </Badge>
                </div>
              </div>
            </div>

          </div>
        </div>

        {/* Dual Line Charts */}
        <div className="grid grid-cols-1 lg:grid-cols-2 gap-6">
          <LineChart 
            title="Solar Output"
            currentValue={solar.daily_output.toFixed(1)}
            unit="kWh/day"
            color="secondary"
          />
          
          <LineChart 
            title="Wind Output"
            currentValue={wind.daily_output.toFixed(1)}
            unit="kWh/day"
            color="tertiary"
          />
        </div>

        {/* Terminal System Log */}
        <Terminal />

      </div>
    </div>
  );
}
