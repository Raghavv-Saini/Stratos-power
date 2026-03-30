'use client';

import { Card, MetricCard, Badge } from './ui';
import { ComparisonChart } from './charts/ComparisonChart';

interface MonthlyForecast {
  month: string;
  solar: number;
  wind: number;
}

interface Optimization {
  currentOutput: number;
  optimalOutput: number;
  improvement: number;
  recommendations: string[];
}

interface VisualizationDashboardProps {
  solarDaily: number;
  solarMonthly: number;
  windDaily: number;
  windMonthly: number;
  monthlyForecast: MonthlyForecast[];
  solarOptimization?: Optimization;
  windOptimization?: Optimization;
}

export function VisualizationDashboard({
  solarDaily = 0,
  solarMonthly = 0,
  windDaily = 0,
  windMonthly = 0,
  monthlyForecast = [],
  solarOptimization,
  windOptimization,
}: VisualizationDashboardProps) {
  return (
    <div className="space-y-6">
      {/* Current Output Metrics */}
      <div>
        <div className="flex items-center gap-2 mb-4">
          <span className="material-symbols-outlined text-primary">
            bolt
          </span>
          <h2 className="text-lg font-bold text-light font-space-grotesk">
            CURRENT OUTPUT ESTIMATES
          </h2>
        </div>
        
        <div className="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-4 gap-4">
          <MetricCard
            label="Solar Daily"
            value={solarDaily.toFixed(2)}
            unit="kWh"
            icon={<span className="material-symbols-outlined text-2xl">wb_sunny</span>}
            color="primary"
          />
          <MetricCard
            label="Solar Monthly"
            value={solarMonthly.toFixed(2)}
            unit="kWh"
            icon={<span className="material-symbols-outlined text-2xl">wb_sunny</span>}
            color="primary"
          />
          <MetricCard
            label="Wind Daily"
            value={windDaily.toFixed(2)}
            unit="kWh"
            icon={<span className="material-symbols-outlined text-2xl">air</span>}
            color="tertiary"
          />
          <MetricCard
            label="Wind Monthly"
            value={windMonthly.toFixed(2)}
            unit="kWh"
            icon={<span className="material-symbols-outlined text-2xl">air</span>}
            color="tertiary"
          />
        </div>
      </div>

      {/* 12-Month Forecast Chart */}
      <div>
        <div className="flex items-center gap-2 mb-4">
          <span className="material-symbols-outlined text-primary">
            trending_up
          </span>
          <h2 className="text-lg font-bold text-light font-space-grotesk">
            12-MONTH ENERGY FORECAST
          </h2>
        </div>
        
        <Card variant="standard" className="p-6">
          <ComparisonChart data={monthlyForecast} />
        </Card>
      </div>

      {/* Optimization Suggestions */}
      {(solarOptimization || windOptimization) && (
        <div>
          <div className="flex items-center gap-2 mb-4">
            <span className="material-symbols-outlined text-primary">
              lightbulb
            </span>
            <h2 className="text-lg font-bold text-light font-space-grotesk">
              OPTIMIZATION SUGGESTIONS
            </h2>
          </div>

          <div className="grid grid-cols-1 lg:grid-cols-2 gap-4">
            {/* Solar Optimization */}
            {solarOptimization && (
              <Card variant="standard" className="p-6">
                <div className="flex items-center gap-2 mb-4">
                  <span className="material-symbols-outlined text-yellow-green text-2xl">
                    wb_sunny
                  </span>
                  <h3 className="text-base font-bold text-light font-space-grotesk">
                    SOLAR OPTIMIZATION
                  </h3>
                </div>

                <div className="space-y-4">
                  <div className="flex justify-between items-center">
                    <span className="text-sm text-gray-400 font-mono">Current Output</span>
                    <span className="text-lg font-bold text-light font-mono">
                      {solarOptimization.currentOutput.toFixed(2)} kWh
                    </span>
                  </div>
                  
                  <div className="flex justify-between items-center">
                    <span className="text-sm text-gray-400 font-mono">Optimal Output</span>
                    <span className="text-lg font-bold text-yellow-green font-mono">
                      {solarOptimization.optimalOutput.toFixed(2)} kWh
                    </span>
                  </div>

                  <div className="pt-3 border-t-2 border-gray-800">
                    <Badge variant="active" className="mb-3">
                      +{solarOptimization.improvement.toFixed(1)}% Improvement
                    </Badge>
                    
                    <div className="space-y-2">
                      {solarOptimization.recommendations.map((rec, idx) => (
                        <div key={idx} className="flex items-start gap-2 text-sm text-gray-300 font-mono">
                          <span className="material-symbols-outlined text-primary text-base mt-0.5">
                            arrow_right
                          </span>
                          <span>{rec}</span>
                        </div>
                      ))}
                    </div>
                  </div>
                </div>
              </Card>
            )}

            {/* Wind Optimization */}
            {windOptimization && (
              <Card variant="standard" className="p-6">
                <div className="flex items-center gap-2 mb-4">
                  <span className="material-symbols-outlined text-cyan text-2xl">
                    air
                  </span>
                  <h3 className="text-base font-bold text-light font-space-grotesk">
                    WIND OPTIMIZATION
                  </h3>
                </div>

                <div className="space-y-4">
                  <div className="flex justify-between items-center">
                    <span className="text-sm text-gray-400 font-mono">Current Output</span>
                    <span className="text-lg font-bold text-light font-mono">
                      {windOptimization.currentOutput.toFixed(2)} kWh
                    </span>
                  </div>
                  
                  <div className="flex justify-between items-center">
                    <span className="text-sm text-gray-400 font-mono">Optimal Output</span>
                    <span className="text-lg font-bold text-cyan font-mono">
                      {windOptimization.optimalOutput.toFixed(2)} kWh
                    </span>
                  </div>

                  <div className="pt-3 border-t-2 border-gray-800">
                    <Badge variant="active" className="mb-3">
                      +{windOptimization.improvement.toFixed(1)}% Improvement
                    </Badge>
                    
                    <div className="space-y-2">
                      {windOptimization.recommendations.map((rec, idx) => (
                        <div key={idx} className="flex items-start gap-2 text-sm text-gray-300 font-mono">
                          <span className="material-symbols-outlined text-primary text-base mt-0.5">
                            arrow_right
                          </span>
                          <span>{rec}</span>
                        </div>
                      ))}
                    </div>
                  </div>
                </div>
              </Card>
            )}
          </div>
        </div>
      )}
    </div>
  );
}
