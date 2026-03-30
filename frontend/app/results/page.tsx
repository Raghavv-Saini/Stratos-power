'use client';

import { useEffect, useState } from 'react';
import { useRouter } from 'next/navigation';
import { RecommendationCard } from '@/components/RecommendationCard';
import { ROICalculator } from '@/components/ROICalculator';
import { TechnicalBento } from '@/components/TechnicalBento';
import { VisualizationDashboard } from '@/components/VisualizationDashboard';
import { CalculationTransparency } from '@/components/CalculationTransparency';
import { WeatherAdjustmentDisplay } from '@/components/WeatherAdjustmentDisplay';
import { Button, Card } from '@/components/ui';
import type { EnergyEstimate } from '@/types/energy';

export default function ResultsPage() {
  const router = useRouter();
  const [energyData, setEnergyData] = useState<EnergyEstimate | null>(null);
  const [location, setLocation] = useState<{ lat: number; lng: number; address: string } | null>(null);
  const [isLoading, setIsLoading] = useState(true);

  useEffect(() => {
    // Load data from sessionStorage
    const storedData = sessionStorage.getItem('energyEstimate');
    const storedLocation = sessionStorage.getItem('location');

    if (storedData && storedLocation) {
      setEnergyData(JSON.parse(storedData));
      setLocation(JSON.parse(storedLocation));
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
            <Button
              variant="primary"
              onClick={() => router.push('/')}
            >
              <span className="material-symbols-outlined text-base align-middle mr-2">
                arrow_back
              </span>
              Go to Home
            </Button>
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
          <p className="text-primary font-mono text-sm">Loading results...</p>
        </div>
      </div>
    );
  }

  // Extract data from energyData with safe defaults
  const solar = energyData!.solar;
  const wind = energyData!.wind;
  const recommendation = energyData!.recommendation;
  const monthlyForecast = energyData!.monthly_forecast || [];

  // Calculate daily outputs from monthly (divide by 30)
  const solarDaily = solar.daily_output || (solar.monthly_output || 0) / 30;
  const windDaily = wind.daily_output || (wind.monthly_output || 0) / 30;

  return (
    <div className="min-h-screen bg-dark">
      <div className="max-w-7xl mx-auto p-6 space-y-8">
        
        {/* Location Info */}
        {location && (
          <Card variant="standard" className="p-4">
            <div className="flex items-center justify-between">
              <div className="flex items-center gap-3">
                <span className="material-symbols-outlined text-primary text-2xl">
                  location_on
                </span>
                <div>
                  <div className="text-sm font-bold text-light font-space-grotesk">
                    {location.address}
                  </div>
                  <div className="text-xs text-gray-400 font-mono">
                    {location.lat.toFixed(6)}, {location.lng.toFixed(6)}
                  </div>
                </div>
              </div>
              <Button
                variant="secondary"
                onClick={() => router.push('/')}
              >
                <span className="material-symbols-outlined text-base align-middle mr-2">
                  edit
                </span>
                Change Location
              </Button>
            </div>
          </Card>
        )}

        {/* Recommendation Card */}
        {recommendation && (
          <RecommendationCard
            type={recommendation.type === 'none' ? 'not-recommended' : recommendation.type}
            efficiency={98.4}
            confidence={85}
            reasoning={recommendation.reasoning}
          />
        )}

        {/* Visualization Dashboard */}
        <VisualizationDashboard
          solarDaily={solarDaily}
          solarMonthly={solar.monthly_output || 0}
          windDaily={windDaily}
          windMonthly={wind.monthly_output || 0}
          monthlyForecast={monthlyForecast.map(m => ({
            month: m.month,
            solar: m.solar_output || 0,
            wind: m.wind_output || 0,
          }))}
          solarOptimization={solar.optimization ? {
            currentOutput: solar.monthly_output || 0,
            optimalOutput: (solar.monthly_output || 0) * (1 + ((solar.optimization.improvement_percentage || 0) / 100)),
            improvement: solar.optimization.improvement_percentage || 0,
            recommendations: [
              `Adjust tilt angle to ${solar.optimization.optimal_tilt}°`,
              `Orient panels ${solar.optimization.optimal_orientation}`,
            ],
          } : undefined}
          windOptimization={wind.optimization ? {
            currentOutput: wind.monthly_output || 0,
            optimalOutput: (wind.monthly_output || 0) * (1 + ((wind.optimization.improvement_percentage || 0) / 100)),
            improvement: wind.optimization.improvement_percentage || 0,
            recommendations: [
              `Increase hub height to ${wind.optimization.optimal_hub_height}m`,
              `Consider rotor diameter of ${wind.optimization.optimal_rotor_diameter}m`,
            ],
          } : undefined}
        />

        {/* Weather Adjustment Display */}
        <WeatherAdjustmentDisplay
          cloudCover={undefined}
          currentWindSpeed={wind.adjusted_wind_speed}
          solarBaseOutput={solarDaily}
          solarAdjustedOutput={solar.weather_adjusted_output || solarDaily}
          windBaseOutput={windDaily}
          windAdjustedOutput={wind.weather_adjusted_output || windDaily}
          weatherDataAvailable={energyData!.data_quality?.weather_data_available || false}
        />

        {/* ROI Calculator */}
        <ROICalculator monthlyOutput={(solar.monthly_output || 0) + (wind.monthly_output || 0)} />

        {/* Technical Bento Grid */}
        <TechnicalBento />

        {/* Calculation Transparency */}
        {energyData!.solar_assumptions && energyData!.wind_assumptions && energyData!.data_quality && (
          <CalculationTransparency
            solarAssumptions={{
              systemLossFactor: energyData!.solar_assumptions.system_loss_factor,
              uncertaintyFactor: energyData!.solar_assumptions.uncertainty_factor,
              panelEfficiency: energyData!.solar_assumptions.panel_efficiency,
              panelArea: energyData!.solar_assumptions.panel_area,
              dataSource: energyData!.solar_assumptions.data_source,
              timestamp: energyData!.solar_assumptions.data_timestamp,
            }}
            windAssumptions={{
              capacityFactor: energyData!.wind_assumptions.capacity_factor,
              uncertaintyFactor: energyData!.wind_assumptions.uncertainty_factor,
              airDensity: energyData!.wind_assumptions.air_density,
              powerCoefficient: energyData!.wind_assumptions.power_coefficient,
              cutInSpeed: energyData!.wind_assumptions.cut_in_speed,
              ratedSpeed: energyData!.wind_assumptions.rated_speed,
              shutdownSpeed: energyData!.wind_assumptions.shutdown_speed,
              hubHeight: energyData!.wind_assumptions.hub_height,
              rotorDiameter: energyData!.wind_assumptions.rotor_diameter,
              dataSource: energyData!.wind_assumptions.data_source,
              timestamp: energyData!.wind_assumptions.data_timestamp,
            }}
            dataQuality={{
              dataType: energyData!.data_quality.solar_data_type === 'mixed' ? 'historical' : energyData!.data_quality.solar_data_type,
              confidenceLevel: energyData!.data_quality.solar_confidence_level,
              weatherDataAvailable: energyData!.data_quality.weather_data_available,
              lastUpdated: energyData!.data_quality.last_updated,
            }}
          />
        )}

      </div>
    </div>
  );
}
