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

  // Extract data from energyData
  const solar = energyData!.solar;
  const wind = energyData!.wind;
  const recommendation = energyData!.recommendation;
  const monthlyForecast = energyData!.monthlyForecast || [];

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
          solarDaily={solar.dailyOutput}
          solarMonthly={solar.monthlyOutput}
          windDaily={wind.dailyOutput}
          windMonthly={wind.monthlyOutput}
          monthlyForecast={monthlyForecast.map(m => ({
            month: m.month,
            solar: m.solarOutput,
            wind: m.windOutput,
          }))}
          solarOptimization={solar.optimization ? {
            currentOutput: solar.monthlyOutput,
            optimalOutput: solar.monthlyOutput * (1 + (solar.optimization.improvementPercentage / 100)),
            improvement: solar.optimization.improvementPercentage,
            recommendations: [
              `Adjust tilt angle to ${solar.optimization.optimalTilt}°`,
              `Orient panels ${solar.optimization.optimalOrientation}`,
            ],
          } : undefined}
          windOptimization={wind.optimization ? {
            currentOutput: wind.monthlyOutput,
            optimalOutput: wind.monthlyOutput * (1 + (wind.optimization.improvementPercentage / 100)),
            improvement: wind.optimization.improvementPercentage,
            recommendations: [
              `Increase hub height to ${wind.optimization.optimalHubHeight}m`,
              `Consider rotor diameter of ${wind.optimization.optimalRotorDiameter}m`,
            ],
          } : undefined}
        />

        {/* Weather Adjustment Display */}
        <WeatherAdjustmentDisplay
          cloudCover={undefined}
          currentWindSpeed={wind.adjustedWindSpeed}
          solarBaseOutput={solar.dailyOutput}
          solarAdjustedOutput={solar.weatherAdjustedOutput}
          windBaseOutput={wind.dailyOutput}
          windAdjustedOutput={wind.weatherAdjustedOutput}
          weatherDataAvailable={energyData!.dataQuality?.weatherDataAvailable || false}
        />

        {/* ROI Calculator */}
        <ROICalculator />

        {/* Technical Bento Grid */}
        <TechnicalBento />

        {/* Calculation Transparency */}
        {energyData!.solarAssumptions && energyData!.windAssumptions && energyData!.dataQuality && (
          <CalculationTransparency
            solarAssumptions={{
              systemLossFactor: energyData!.solarAssumptions.systemLossFactor,
              uncertaintyFactor: energyData!.solarAssumptions.uncertaintyFactor,
              panelEfficiency: energyData!.solarAssumptions.panelEfficiency,
              panelArea: energyData!.solarAssumptions.panelArea,
              dataSource: energyData!.solarAssumptions.dataSource,
              timestamp: energyData!.solarAssumptions.dataTimestamp,
            }}
            windAssumptions={{
              capacityFactor: energyData!.windAssumptions.capacityFactor,
              uncertaintyFactor: energyData!.windAssumptions.uncertaintyFactor,
              airDensity: energyData!.windAssumptions.airDensity,
              powerCoefficient: energyData!.windAssumptions.powerCoefficient,
              cutInSpeed: energyData!.windAssumptions.cutInSpeed,
              ratedSpeed: energyData!.windAssumptions.ratedSpeed,
              shutdownSpeed: energyData!.windAssumptions.shutdownSpeed,
              hubHeight: energyData!.windAssumptions.hubHeight,
              rotorDiameter: energyData!.windAssumptions.rotorDiameter,
              dataSource: energyData!.windAssumptions.dataSource,
              timestamp: energyData!.windAssumptions.dataTimestamp,
            }}
            dataQuality={{
              dataType: energyData!.dataQuality.solarDataType === 'mixed' ? 'historical' : energyData!.dataQuality.solarDataType,
              confidenceLevel: energyData!.dataQuality.solarConfidenceLevel,
              weatherDataAvailable: energyData!.dataQuality.weatherDataAvailable,
              lastUpdated: energyData!.dataQuality.lastUpdated,
            }}
          />
        )}

      </div>
    </div>
  );
}
