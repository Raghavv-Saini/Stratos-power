'use client';

import { RecommendationCard } from '@/components/RecommendationCard';
import { ROICalculator } from '@/components/ROICalculator';
import { TechnicalBento } from '@/components/TechnicalBento';
import { VisualizationDashboard } from '@/components/VisualizationDashboard';
import { CalculationTransparency } from '@/components/CalculationTransparency';

// Mock data for demonstration
const mockMonthlyData = [
  { month: 'Jan', solar: 450, wind: 380 },
  { month: 'Feb', solar: 520, wind: 420 },
  { month: 'Mar', solar: 680, wind: 390 },
  { month: 'Apr', solar: 750, wind: 360 },
  { month: 'May', solar: 820, wind: 340 },
  { month: 'Jun', solar: 880, wind: 320 },
  { month: 'Jul', solar: 900, wind: 310 },
  { month: 'Aug', solar: 850, wind: 330 },
  { month: 'Sep', solar: 720, wind: 370 },
  { month: 'Oct', solar: 600, wind: 410 },
  { month: 'Nov', solar: 480, wind: 450 },
  { month: 'Dec', solar: 420, wind: 480 },
];

const mockSolarOptimization = {
  currentOutput: 650,
  optimalOutput: 780,
  improvement: 20,
  recommendations: [
    'Adjust tilt angle to 34° (0.9 × latitude)',
    'Orient panels south for northern hemisphere',
    'Consider seasonal tilt adjustment',
  ],
};

const mockWindOptimization = {
  currentOutput: 380,
  optimalOutput: 450,
  improvement: 18.4,
  recommendations: [
    'Increase hub height to 40m for better wind speeds',
    'Consider larger rotor diameter (7m)',
    'Optimize for local wind patterns',
  ],
};

const mockSolarAssumptions = {
  systemLossFactor: 0.85,
  uncertaintyFactor: 0.9,
  panelEfficiency: 18,
  panelArea: 20,
  dataSource: 'NASA POWER API',
  timestamp: '2024-03-28 14:32:15 UTC',
};

const mockWindAssumptions = {
  capacityFactor: 0.3,
  uncertaintyFactor: 0.9,
  airDensity: 1.225,
  powerCoefficient: 0.35,
  cutInSpeed: 3,
  ratedSpeed: 15,
  shutdownSpeed: 25,
  hubHeight: 30,
  rotorDiameter: 5,
  dataSource: 'NREL Wind Toolkit',
  timestamp: '2024-03-28 14:32:15 UTC',
};

const mockDataQuality = {
  dataType: 'historical' as const,
  confidenceLevel: 'high' as const,
  weatherDataAvailable: true,
  lastUpdated: '2024-03-28 14:32:15 UTC',
};

export default function ResultsPage() {
  return (
    <div className="min-h-screen bg-dark">
      <div className="max-w-7xl mx-auto p-6 space-y-8">
        
        {/* Recommendation Card */}
        <RecommendationCard
          type="hybrid"
          efficiency={98.4}
          confidence={92}
          reasoning="Both solar and wind resources are excellent at this location. A hybrid system will provide consistent year-round energy production with complementary generation patterns."
        />

        {/* Visualization Dashboard */}
        <VisualizationDashboard
          solarDaily={28.5}
          solarMonthly={650}
          windDaily={16.8}
          windMonthly={380}
          monthlyForecast={mockMonthlyData}
          solarOptimization={mockSolarOptimization}
          windOptimization={mockWindOptimization}
        />

        {/* ROI Calculator */}
        <ROICalculator />

        {/* Technical Bento Grid */}
        <TechnicalBento />

        {/* Calculation Transparency */}
        <CalculationTransparency
          solarAssumptions={mockSolarAssumptions}
          windAssumptions={mockWindAssumptions}
          dataQuality={mockDataQuality}
        />

      </div>
    </div>
  );
}
