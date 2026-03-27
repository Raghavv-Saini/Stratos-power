'use client';

import { Badge, MetricCard } from '@/components/ui';
import { SensorTable } from '@/components/SensorTable';
import { LineChart } from '@/components/charts/LineChart';
import { Terminal } from '@/components/Terminal';

export default function AnalysisPage() {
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
              Real-time performance monitoring
            </p>
          </div>
          
          <div className="flex flex-wrap items-center gap-4">
            <div className="bg-surface-container-high border-2 border-primary-container hard-shadow-primary px-4 py-2">
              <p className="font-label text-xs text-on-surface-variant uppercase tracking-wider mb-1">
                Sample Rate
              </p>
              <p className="font-headline font-bold text-xl text-primary-container">
                2.4ms
              </p>
            </div>
            
            <div className="bg-surface-container-high border-2 border-[#00daf3] shadow-[4px_4px_0px_0px_#00daf3] px-4 py-2">
              <p className="font-label text-xs text-on-surface-variant uppercase tracking-wider mb-1">
                Signal Strength
              </p>
              <p className="font-headline font-bold text-xl text-[#00daf3]">
                98.2%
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
            
            {/* Load Distribution Card */}
            <div className="bg-surface-container-high border-2 border-secondary-container hard-shadow p-6">
              <div className="flex items-center justify-between mb-4">
                <h3 className="font-headline font-black text-lg text-on-surface uppercase tracking-tight">
                  Load Distribution
                </h3>
                <span className="material-symbols-outlined text-secondary-container text-2xl">
                  pie_chart
                </span>
              </div>
              
              <div className="space-y-4">
                <div>
                  <div className="flex items-center justify-between mb-2">
                    <span className="font-label text-xs text-on-surface-variant uppercase tracking-wider">
                      Residential
                    </span>
                    <span className="font-headline text-sm text-secondary-container font-bold">
                      64%
                    </span>
                  </div>
                  <div className="w-full h-2 bg-surface-container-lowest border-2 border-outline overflow-hidden">
                    <div className="h-full bg-secondary-container" style={{ width: '64%' }} />
                  </div>
                </div>
                
                <div>
                  <div className="flex items-center justify-between mb-2">
                    <span className="font-label text-xs text-on-surface-variant uppercase tracking-wider">
                      Industrial
                    </span>
                    <span className="font-headline text-sm text-secondary-container font-bold">
                      28%
                    </span>
                  </div>
                  <div className="w-full h-2 bg-surface-container-lowest border-2 border-outline overflow-hidden">
                    <div className="h-full bg-secondary-container" style={{ width: '28%' }} />
                  </div>
                </div>
                
                <div>
                  <div className="flex items-center justify-between mb-2">
                    <span className="font-label text-xs text-on-surface-variant uppercase tracking-wider">
                      Commercial
                    </span>
                    <span className="font-headline text-sm text-secondary-container font-bold">
                      8%
                    </span>
                  </div>
                  <div className="w-full h-2 bg-surface-container-lowest border-2 border-outline overflow-hidden">
                    <div className="h-full bg-secondary-container" style={{ width: '8%' }} />
                  </div>
                </div>
              </div>
            </div>

            {/* Active Faults Card */}
            <div className="bg-surface-container-high border-2 border-secondary-container hard-shadow p-6">
              <div className="flex items-center justify-between mb-4">
                <h3 className="font-headline font-black text-lg text-on-surface uppercase tracking-tight">
                  Active Faults
                </h3>
                <span className="material-symbols-outlined text-secondary-container text-2xl">
                  warning
                </span>
              </div>
              
              <div className="text-center py-6">
                <p className="font-headline font-black text-5xl text-primary-container mb-2">
                  0
                </p>
                <p className="font-label text-sm text-on-surface-variant uppercase tracking-wider">
                  All systems nominal
                </p>
              </div>
            </div>

          </div>
        </div>

        {/* Dual Line Charts */}
        <div className="grid grid-cols-1 lg:grid-cols-2 gap-6">
          <LineChart 
            title="Solar Irradiance"
            currentValue="842"
            unit="W/m²"
            color="secondary"
          />
          
          <LineChart 
            title="Wind Velocity"
            currentValue="18.5"
            unit="m/s"
            color="tertiary"
          />
        </div>

        {/* Terminal System Log */}
        <Terminal />

      </div>
    </div>
  );
}
