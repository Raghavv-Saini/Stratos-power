'use client';

import { useState } from 'react';
import { MapVisualization } from '@/components/MapVisualization';
import { ConfigSidebar } from '@/components/ConfigSidebar';
import { MetricsGrid } from '@/components/MetricsGrid';

export default function Home() {
  const [selectedLocation, setSelectedLocation] = useState<{ lat: number; lng: number } | null>(null);

  const handleLocationSelect = (lat: number, lng: number) => {
    setSelectedLocation({ lat, lng });
    console.log('Location selected:', { lat, lng });
  };

  const handleRunEstimator = (config: any) => {
    console.log('Running estimator with config:', config);
    // TODO: Call API with config
  };

  return (
    <div className="flex flex-col md:flex-row h-[calc(100vh-4rem)] md:h-[calc(100vh-4rem)]">
      
      {/* Configuration Sidebar */}
      <ConfigSidebar onRunEstimator={handleRunEstimator} />

      {/* Main Content Area */}
      <div className="flex-1 flex flex-col overflow-hidden">
        
        {/* Map Visualization */}
        <div className="flex-1">
          <MapVisualization onLocationSelect={handleLocationSelect} />
        </div>

        {/* Metrics Grid */}
        <div className="p-6 bg-surface-container border-t-2 border-black">
          <MetricsGrid />
        </div>

      </div>

    </div>
  );
}
