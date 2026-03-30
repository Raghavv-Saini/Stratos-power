'use client';

import { Card, Badge } from './ui';

interface WeatherAdjustmentDisplayProps {
  cloudCover?: number;
  currentWindSpeed?: number;
  solarBaseOutput: number;
  solarAdjustedOutput: number;
  windBaseOutput: number;
  windAdjustedOutput: number;
  weatherDataAvailable: boolean;
}

export function WeatherAdjustmentDisplay({
  cloudCover = 0,
  currentWindSpeed = 0,
  solarBaseOutput = 0,
  solarAdjustedOutput = 0,
  windBaseOutput = 0,
  windAdjustedOutput = 0,
  weatherDataAvailable = false,
}: WeatherAdjustmentDisplayProps) {
  const solarReduction = solarBaseOutput > 0 
    ? ((solarBaseOutput - solarAdjustedOutput) / solarBaseOutput * 100)
    : 0;
  
  const windAdjustment = windBaseOutput > 0
    ? ((windAdjustedOutput - windBaseOutput) / windBaseOutput * 100)
    : 0;

  return (
    <div className="space-y-4">
      <div className="flex items-center gap-2 mb-4">
        <span className="material-symbols-outlined text-primary">
          cloud
        </span>
        <h2 className="text-lg font-bold text-light font-space-grotesk">
          WEATHER ADJUSTMENTS
        </h2>
        {weatherDataAvailable ? (
          <Badge variant="live">Real-Time Data</Badge>
        ) : (
          <Badge variant="warning">Historical Data</Badge>
        )}
      </div>

      {!weatherDataAvailable && (
        <Card variant="standard" className="p-4 bg-yellow-500/10 border-yellow-500">
          <div className="flex items-start gap-3">
            <span className="material-symbols-outlined text-yellow-500 text-2xl">
              warning
            </span>
            <div>
              <div className="text-sm font-bold text-yellow-500 font-space-grotesk mb-1">
                WEATHER DATA UNAVAILABLE
              </div>
              <div className="text-xs text-gray-300 font-mono">
                Calculations are based on historical averages. Real-time weather data could not be retrieved.
              </div>
            </div>
          </div>
        </Card>
      )}

      <div className="grid grid-cols-1 lg:grid-cols-2 gap-4">
        {/* Solar Weather Adjustment */}
        <Card variant="standard" className="p-6">
          <div className="flex items-center gap-2 mb-4">
            <span className="material-symbols-outlined text-yellow-green text-2xl">
              wb_sunny
            </span>
            <h3 className="text-base font-bold text-light font-space-grotesk">
              SOLAR ADJUSTMENT
            </h3>
          </div>

          <div className="space-y-4">
            {/* Cloud Cover */}
            <div>
              <div className="flex justify-between items-center mb-2">
                <span className="text-sm text-gray-400 font-mono">Cloud Cover</span>
                <span className="text-lg font-bold text-light font-mono">
                  {cloudCover !== undefined ? `${cloudCover.toFixed(1)}%` : 'N/A'}
                </span>
              </div>
              {cloudCover !== undefined && (
                <div className="w-full bg-gray-800 h-2 border border-gray-700">
                  <div 
                    className="h-full bg-yellow-green transition-all duration-300"
                    style={{ width: `${cloudCover}%` }}
                  />
                </div>
              )}
            </div>

            {/* Output Comparison */}
            <div className="pt-4 border-t-2 border-gray-800">
              <div className="flex justify-between items-center mb-2">
                <span className="text-sm text-gray-400 font-mono">Base Output</span>
                <span className="text-base font-mono text-gray-300">
                  {solarBaseOutput.toFixed(2)} kWh
                </span>
              </div>
              <div className="flex justify-between items-center mb-2">
                <span className="text-sm text-gray-400 font-mono">Weather-Adjusted</span>
                <span className="text-lg font-bold font-mono text-yellow-green">
                  {solarAdjustedOutput.toFixed(2)} kWh
                </span>
              </div>
              {solarReduction > 0 && (
                <div className="mt-3">
                  <Badge variant="warning">
                    -{solarReduction.toFixed(1)}% due to cloud cover
                  </Badge>
                </div>
              )}
            </div>
          </div>
        </Card>

        {/* Wind Weather Adjustment */}
        <Card variant="standard" className="p-6">
          <div className="flex items-center gap-2 mb-4">
            <span className="material-symbols-outlined text-cyan text-2xl">
              air
            </span>
            <h3 className="text-base font-bold text-light font-space-grotesk">
              WIND ADJUSTMENT
            </h3>
          </div>

          <div className="space-y-4">
            {/* Current Wind Speed */}
            <div>
              <div className="flex justify-between items-center mb-2">
                <span className="text-sm text-gray-400 font-mono">Current Wind Speed</span>
                <span className="text-lg font-bold text-light font-mono">
                  {currentWindSpeed !== undefined ? `${currentWindSpeed.toFixed(1)} m/s` : 'N/A'}
                </span>
              </div>
              {currentWindSpeed !== undefined && (
                <div className="flex items-center gap-2 text-xs text-gray-500 font-mono">
                  <span className="material-symbols-outlined text-primary text-sm">
                    info
                  </span>
                  <span>
                    {currentWindSpeed < 3 && 'Below cut-in speed'}
                    {currentWindSpeed >= 3 && currentWindSpeed < 15 && 'Operating range'}
                    {currentWindSpeed >= 15 && currentWindSpeed < 25 && 'Rated power'}
                    {currentWindSpeed >= 25 && 'Shutdown speed exceeded'}
                  </span>
                </div>
              )}
            </div>

            {/* Output Comparison */}
            <div className="pt-4 border-t-2 border-gray-800">
              <div className="flex justify-between items-center mb-2">
                <span className="text-sm text-gray-400 font-mono">Base Output</span>
                <span className="text-base font-mono text-gray-300">
                  {windBaseOutput.toFixed(2)} kWh
                </span>
              </div>
              <div className="flex justify-between items-center mb-2">
                <span className="text-sm text-gray-400 font-mono">Weather-Adjusted</span>
                <span className="text-lg font-bold font-mono text-cyan">
                  {windAdjustedOutput.toFixed(2)} kWh
                </span>
              </div>
              {windAdjustment !== 0 && (
                <div className="mt-3">
                  <Badge variant={windAdjustment > 0 ? 'active' : 'warning'}>
                    {windAdjustment > 0 ? '+' : ''}{windAdjustment.toFixed(1)}% from real-time wind
                  </Badge>
                </div>
              )}
            </div>
          </div>
        </Card>
      </div>
    </div>
  );
}
