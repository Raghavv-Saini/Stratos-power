'use client';

import { Card, Badge } from '@/components/ui';
import { LineChart } from '@/components/charts/LineChart';

// Mock forecast data
const solarForecastData = [
  { time: 'Jan', value: 450 },
  { time: 'Feb', value: 520 },
  { time: 'Mar', value: 680 },
  { time: 'Apr', value: 750 },
  { time: 'May', value: 820 },
  { time: 'Jun', value: 880 },
  { time: 'Jul', value: 900 },
  { time: 'Aug', value: 850 },
  { time: 'Sep', value: 720 },
  { time: 'Oct', value: 600 },
  { time: 'Nov', value: 480 },
  { time: 'Dec', value: 420 },
];

const windForecastData = [
  { time: 'Jan', value: 380 },
  { time: 'Feb', value: 420 },
  { time: 'Mar', value: 390 },
  { time: 'Apr', value: 360 },
  { time: 'May', value: 340 },
  { time: 'Jun', value: 320 },
  { time: 'Jul', value: 310 },
  { time: 'Aug', value: 330 },
  { time: 'Sep', value: 370 },
  { time: 'Oct', value: 410 },
  { time: 'Nov', value: 450 },
  { time: 'Dec', value: 480 },
];

export default function ForecastPage() {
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
              7,890 kWh
            </div>
            <div className="text-xs text-gray-500 font-mono mt-2">
              Peak: July (900 kWh)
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
              4,560 kWh
            </div>
            <div className="text-xs text-gray-500 font-mono mt-2">
              Peak: December (480 kWh)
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
              12,450 kWh
            </div>
            <div className="text-xs text-gray-500 font-mono mt-2">
              Avg: 1,038 kWh/month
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
              currentValue="900"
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
              currentValue="480"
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
                  <span>Peak production in summer months (Jun-Aug)</span>
                </div>
                <div className="flex items-start gap-2">
                  <span className="material-symbols-outlined text-primary text-base mt-0.5">
                    arrow_right
                  </span>
                  <span>30% reduction in winter due to shorter days</span>
                </div>
                <div className="flex items-start gap-2">
                  <span className="material-symbols-outlined text-primary text-base mt-0.5">
                    arrow_right
                  </span>
                  <span>Spring/Fall provide consistent mid-range output</span>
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
                  <span>Strongest winds in winter months (Nov-Feb)</span>
                </div>
                <div className="flex items-start gap-2">
                  <span className="material-symbols-outlined text-primary text-base mt-0.5">
                    arrow_right
                  </span>
                  <span>Summer shows 25% lower wind speeds</span>
                </div>
                <div className="flex items-start gap-2">
                  <span className="material-symbols-outlined text-primary text-base mt-0.5">
                    arrow_right
                  </span>
                  <span>Complements solar production patterns well</span>
                </div>
              </div>
            </Card>
          </div>
        </div>

      </div>
    </div>
  );
}
