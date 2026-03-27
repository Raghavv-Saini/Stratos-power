'use client';

import { useState } from 'react';
import { Badge, MetricCard } from './ui';

interface MapVisualizationProps {
  onLocationSelect?: (lat: number, lng: number) => void;
}

export function MapVisualization({ onLocationSelect }: MapVisualizationProps) {
  const [coordinates, setCoordinates] = useState({ lat: 37.7749, lng: -122.4194 });

  const handleMapClick = (e: React.MouseEvent<HTMLDivElement>) => {
    // Placeholder for actual map click handling
    // In production, this would integrate with Google Maps or Leaflet
    const newLat = 37.7749 + (Math.random() - 0.5) * 0.1;
    const newLng = -122.4194 + (Math.random() - 0.5) * 0.1;
    setCoordinates({ lat: newLat, lng: newLng });
    onLocationSelect?.(newLat, newLng);
  };

  return (
    <div className="relative w-full h-[500px] md:h-full bg-surface-dim border-2 border-black overflow-hidden">
      
      {/* Dark Gradient Overlay */}
      <div className="absolute inset-0 bg-gradient-to-b from-black/60 via-transparent to-transparent z-10 pointer-events-none" />

      {/* Live Stream Indicator */}
      <div className="absolute top-4 left-4 z-20">
        <Badge variant="live" animated>
          Live Feed
        </Badge>
      </div>

      {/* Coordinates Display */}
      <div className="absolute top-4 right-4 z-20 bg-surface-container-high border-2 border-black hard-shadow px-4 py-2">
        <p className="font-label text-xs font-bold text-on-surface-variant uppercase tracking-wider mb-1">
          Coordinates
        </p>
        <p className="font-headline font-bold text-primary-container">
          {coordinates.lat.toFixed(4)}°, {coordinates.lng.toFixed(4)}°
        </p>
      </div>

      {/* Metric Overlays - Bottom Right */}
      <div className="absolute bottom-4 right-4 z-20 space-y-3">
        <div className="bg-surface-container-high border-2 border-secondary-container hard-shadow p-4 min-w-[200px]">
          <div className="flex items-center justify-between mb-2">
            <span className="font-label text-xs font-bold text-on-surface-variant uppercase tracking-widest">
              Irradiance
            </span>
            <span className="material-symbols-outlined text-secondary-container text-xl">
              wb_sunny
            </span>
          </div>
          <p className="font-headline font-black text-2xl text-secondary-container">
            842 <span className="text-base font-label">W/m²</span>
          </p>
        </div>

        <div className="bg-surface-container-high border-2 border-[#00daf3] hard-shadow p-4 min-w-[200px]">
          <div className="flex items-center justify-between mb-2">
            <span className="font-label text-xs font-bold text-on-surface-variant uppercase tracking-widest">
              Wind Velocity
            </span>
            <span className="material-symbols-outlined text-[#00daf3] text-xl">
              air
            </span>
          </div>
          <p className="font-headline font-black text-2xl text-[#00daf3]">
            18.5 <span className="text-base font-label">m/s</span>
          </p>
        </div>
      </div>

      {/* Placeholder Map (will be replaced with actual map) */}
      <div 
        className="w-full h-full bg-surface-dim flex items-center justify-center cursor-crosshair"
        onClick={handleMapClick}
      >
        <div className="text-center">
          <span className="material-symbols-outlined text-6xl text-on-surface-variant mb-4 block">
            map
          </span>
          <p className="font-label text-sm text-on-surface-variant uppercase tracking-wider">
            Click to select location
          </p>
          <p className="font-body text-xs text-on-surface-variant mt-2">
            (Map integration placeholder)
          </p>
        </div>
      </div>

      {/* Crosshair Overlay (Mobile) */}
      <div className="md:hidden absolute inset-0 z-10 pointer-events-none flex items-center justify-center">
        <div className="relative w-12 h-12">
          <div className="absolute top-1/2 left-0 right-0 h-0.5 bg-primary-container -translate-y-1/2" />
          <div className="absolute left-1/2 top-0 bottom-0 w-0.5 bg-primary-container -translate-x-1/2" />
          <div className="absolute top-1/2 left-1/2 w-3 h-3 border-2 border-primary-container rounded-full -translate-x-1/2 -translate-y-1/2" />
        </div>
      </div>

      {/* Hover Markers (Desktop) */}
      <div className="hidden md:block absolute top-1/3 left-1/4 z-10 group">
        <div className="w-4 h-4 bg-primary-container border-2 border-black rounded-full cursor-pointer hover:scale-125 transition-transform" />
        <div className="absolute left-6 top-0 opacity-0 group-hover:opacity-100 transition-opacity bg-surface-container-high border-2 border-black hard-shadow px-3 py-2 whitespace-nowrap">
          <p className="font-label text-xs font-bold text-primary-container">
            Turbine Alpha-9
          </p>
          <p className="font-body text-xs text-on-surface-variant">
            98.2% OP
          </p>
        </div>
      </div>

    </div>
  );
}
