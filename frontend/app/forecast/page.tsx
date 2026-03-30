'use client';

import { useEffect, useState } from 'react';
import { useRouter } from 'next/navigation';
import { Card, Badge } from '@/components/ui';
import { LineChart } from '@/components/charts/LineChart';
import type { EnergyEstimate } from '@/types/energy';

export default function ForecastPage() {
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
      <div className="min-h-screen bg-dark flex items-center justify-center p-6">
        <Card variant="standard" className="p-8 max-w-md">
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
              className="bg-primary text-black px-6 py-3 font-bold uppercase"
            >
              Go to Home
            </button>
          </div>
        </Card>
      </div>
    );
  }

  if (isLoading) {
    return (
      <div className="min-h-screen bg-dark flex items-center justify-center">
        <div className="text-center">
          <span className="material-symbols-outlined text-primary text-6xl animate-spin block mb-4">
            progress_activity
          </span>
          <p className="text-primary font-mono text-sm">Loading forecast...</p>
        </div>
      </div>
    );
  }

  // Extract monthly forecast data
  const monthlyForecast = energyData!.monthly_forecast || [];
  
  // Transform to chart format
  const solarForecastData = monthlyForecast.map(m => ({
    time: m.month,
    value: m.solar_output || 0,
  }));

  const windForecastData = monthlyForecast.map(m => ({
    time: m.month,
    value: m.wind_output || 0,
  }));

  // Calculate totals
  const solarAnnual = monthlyForecast.reduce((sum, m) => sum + (m.solar_output || 0), 0);
  const windAnnual = monthlyForecast.reduce((sum, m) => sum + (m.wind_output || 0), 0);
  const totalAnnual = solarAnnual + windAnnual;

  // Find peak months
  const solarPeak = monthlyForecast.reduce((max, m) => 
    (m.solar_output || 0) > (max.solar_output || 0) ? m : max, 
    monthlyForecast[0] || { month: 'N/A', solar_output: 0, wind_output: 0 }
  );
  const windPeak = monthlyForecast.reduce((max, m) => 
    (m.wind_output || 0) > (max.wind_output || 0) ? m : max, 
    monthlyForecast[0] || { month: 'N/A', solar_output: 0, wind_output: 0 }
  );

  return (
    <div className="min-h-screen bg-dark">
      <div className="max-w-7xl mx-auto p-6 space-y-8">
        
        {/* Page Header */}
        <div>
          <div className="flex items-center gap-2 mb-2">
            <span className="material-symbols-outlined text-primary text-3xl">
              trending_up
            </span>
            <h1 className="text-3xl font-black text-light font-space-grotesk uppercase">
              12-MONTH FORECAST
            </h1>
          </div>
          <p className="text-gray-400 font-mono text-sm">
            Projected energy generation based on historical patterns and seasonal variations
          </p>
        </div>

        {/* Summary Cards */}
        <div className="grid grid-cols-1 md:grid-cols-3 gap-4">
          <Card variant="standard" className="p-6">
            <div className="flex items-center gap-3 mb-3">
              <span className="material-symbols-outlined text-yellow-green text-2xl">
                wb_sunny
              </span>
              <span className="text-sm font-bold text-gray-400 font-space-grotesk">
                SOLAR ANNUAL
              </span>
            </div>
            <div className="text-3xl font-black text-yellow-green font-mono">
              {solarAnnual.toFixed(0)} kWh
            </div>
            <div className="text-xs text-gray-500 font-mono mt-2">
              Peak: {solarPeak.month} ({(solarPeak.solar_output || 0).toFixed(0)} kWh)
            </div>
          </Card>

          <Card variant="standard" className="p-6">
            <div className="flex items-center gap-3 mb-3">
              <span className="material-symbols-outlined text-cyan text-2xl">
                air
              </span>
              <span className="text-sm font-bold text-gray-400 font-space-grotesk">
                WIND ANNUAL
              </span>
            </div>
            <div className="text-3xl font-black text-cyan font-mono">
              {windAnnual.toFixed(0)} kWh
            </div>
            <div className="text-xs text-gray-500 font-mono mt-2">
              Peak: {windPeak.month} ({(windPeak.wind_output || 0).toFixed(0)} kWh)
            </div>
          </Card>

          <Card variant="standard" className="p-6">
            <div className="flex items-center gap-3 mb-3">
              <span className="material-symbols-outlined text-primary text-2xl">
                bolt
              </span>
              <span className="text-sm font-bold text-gray-400 font-space-grotesk">
                TOTAL ANNUAL
              </span>
            </div>
            <div className="text-3xl font-black text-primary font-mono">
              {totalAnnual.toFixed(0)} kWh
            </div>
            <div className="text-xs text-gray-500 font-mono mt-2">
              Avg: {(totalAnnual / 12).toFixed(0)} kWh/month
            </div>
          </Card>
        </div>

        {/* Solar Forecast Chart */}
        <div>
          <div className="flex items-center justify-between mb-4">
            <div className="flex items-center gap-2">
              <span className="material-symbols-outlined text-yellow-green">
                wb_sunny
              </span>
              <h2 className="text-lg font-bold text-light font-space-grotesk">
                SOLAR ENERGY FORECAST
              </h2>
            </div>
            <Badge variant="active">Historical Data</Badge>
          </div>
          <Card variant="standard" className="p-6">
            <LineChart 
              data={solarForecastData} 
              color="secondary"
              title="Solar Energy"
              currentValue={(solarPeak.solar_output || 0).toFixed(0)}
              unit="kWh"
            />
          </Card>
        </div>

        {/* Wind Forecast Chart */}
        <div>
          <div className="flex items-center justify-between mb-4">
            <div className="flex items-center gap-2">
              <span className="material-symbols-outlined text-cyan">
                air
              </span>
              <h2 className="text-lg font-bold text-light font-space-grotesk">
                WIND ENERGY FORECAST
              </h2>
            </div>
            <Badge variant="active">Historical Data</Badge>
          </div>
          <Card variant="standard" className="p-6">
            <LineChart 
              data={windForecastData} 
              color="tertiary"
              title="Wind Energy"
              currentValue={(windPeak.wind_output || 0).toFixed(0)}
              unit="kWh"
            />
          </Card>
        </div>

        {/* Seasonal Insights */}
        <div>
          <div className="flex items-center gap-2 mb-4">
            <span className="material-symbols-outlined text-primary">
              lightbulb
            </span>
            <h2 className="text-lg font-bold text-light font-space-grotesk">
              SEASONAL INSIGHTS
            </h2>
          </div>

          <div className="grid grid-cols-1 md:grid-cols-2 gap-4">
            <Card variant="standard" className="p-6">
              <div className="flex items-center gap-2 mb-3">
                <span className="material-symbols-outlined text-yellow-green text-xl">
                  wb_sunny
                </span>
                <h3 className="text-base font-bold text-light font-space-grotesk">
                  SOLAR PATTERNS
                </h3>
              </div>
              <div className="space-y-3 text-sm text-gray-300 font-mono">
                <div className="flex items-start gap-2">
                  <span className="material-symbols-outlined text-primary text-base mt-0.5">
                    arrow_right
                  </span>
                  <span>Peak production in {solarPeak.month}</span>
                </div>
                <div className="flex items-start gap-2">
                  <span className="material-symbols-outlined text-primary text-base mt-0.5">
                    arrow_right
                  </span>
                  <span>Average monthly output: {(solarAnnual / 12).toFixed(0)} kWh</span>
                </div>
                <div className="flex items-start gap-2">
                  <span className="material-symbols-outlined text-primary text-base mt-0.5">
                    arrow_right
                  </span>
                  <span>Based on {energyData!.data_quality.solar_data_type} data</span>
                </div>
              </div>
            </Card>

            <Card variant="standard" className="p-6">
              <div className="flex items-center gap-2 mb-3">
                <span className="material-symbols-outlined text-cyan text-xl">
                  air
                </span>
                <h3 className="text-base font-bold text-light font-space-grotesk">
                  WIND PATTERNS
                </h3>
              </div>
              <div className="space-y-3 text-sm text-gray-300 font-mono">
                <div className="flex items-start gap-2">
                  <span className="material-symbols-outlined text-primary text-base mt-0.5">
                    arrow_right
                  </span>
                  <span>Peak production in {windPeak.month}</span>
                </div>
                <div className="flex items-start gap-2">
                  <span className="material-symbols-outlined text-primary text-base mt-0.5">
                    arrow_right
                  </span>
                  <span>Average monthly output: {(windAnnual / 12).toFixed(0)} kWh</span>
                </div>
                <div className="flex items-start gap-2">
                  <span className="material-symbols-outlined text-primary text-base mt-0.5">
                    arrow_right
                  </span>
                  <span>Based on {energyData!.data_quality.wind_data_type} data</span>
                </div>
              </div>
            </Card>
          </div>
        </div>

      </div>
    </div>
  );
}
