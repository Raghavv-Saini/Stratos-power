'use client';

import { useEffect, useState } from 'react';
import { MapContainer, TileLayer, Marker, Popup, useMapEvents, useMap } from 'react-leaflet';
import L from 'leaflet';
import 'leaflet/dist/leaflet.css';

// Fix Leaflet default marker icon issue in Next.js
if (typeof window !== 'undefined') {
  L.Icon.Default.mergeOptions({
    iconRetinaUrl: '/leaflet/marker-icon-2x.png',
    iconUrl: '/leaflet/marker-icon.png',
    shadowUrl: '/leaflet/marker-shadow.png',
  });
}

interface InteractiveMapProps {
  center?: { lat: number; lng: number };
  zoom?: number;
  onLocationSelect: (lat: number, lng: number, address: string) => void;
  selectedLocation?: { lat: number; lng: number } | null;
}

// Component to handle map click events
function MapClickHandler({ onLocationSelect }: { onLocationSelect: (lat: number, lng: number, address: string) => void }) {
  useMapEvents({
    click: async (e) => {
      const { lat, lng } = e.latlng;
      
      // Perform reverse geocoding
      try {
        const url = `https://nominatim.openstreetmap.org/reverse?lat=${lat}&lon=${lng}&format=json`;
        const response = await fetch(url, {
          headers: {
            'User-Agent': 'StratosPower/1.0',
          },
        });

        if (response.ok) {
          const data = await response.json();
          const address = data.display_name || `${lat.toFixed(6)}, ${lng.toFixed(6)}`;
          onLocationSelect(lat, lng, address);
        } else {
          onLocationSelect(lat, lng, `${lat.toFixed(6)}, ${lng.toFixed(6)}`);
        }
      } catch (error) {
        // Fallback to coordinates if reverse geocoding fails
        onLocationSelect(lat, lng, `${lat.toFixed(6)}, ${lng.toFixed(6)}`);
      }
    },
  });

  return null;
}

// Component to update map center when props change
function MapUpdater({ center, zoom }: { center: { lat: number; lng: number }; zoom: number }) {
  const map = useMap();

  useEffect(() => {
    map.setView([center.lat, center.lng], zoom);
  }, [center.lat, center.lng, zoom, map]);

  return null;
}

export function InteractiveMap({
  center = { lat: 37.7749, lng: -122.4194 }, // Default: San Francisco
  zoom = 10,
  onLocationSelect,
  selectedLocation,
}: InteractiveMapProps) {
  const [isClient, setIsClient] = useState(false);

  useEffect(() => {
    setIsClient(true);
  }, []);

  if (!isClient) {
    return (
      <div className="w-full h-full bg-dark border-2 border-primary hard-shadow flex items-center justify-center">
        <div className="text-center">
          <span className="material-symbols-outlined text-primary text-5xl animate-spin block mb-4">
            progress_activity
          </span>
          <p className="text-primary font-mono text-sm">Loading map...</p>
        </div>
      </div>
    );
  }

  return (
    <div className="relative w-full h-full">
      <MapContainer
        center={[center.lat, center.lng]}
        zoom={zoom}
        className="w-full h-full border-2 border-primary hard-shadow"
        style={{ height: '100%', minHeight: '400px' }}
      >
        <TileLayer
          attribution='&copy; <a href="https://www.openstreetmap.org/copyright">OpenStreetMap</a> contributors'
          url="https://{s}.tile.openstreetmap.org/{z}/{x}/{y}.png"
        />
        
        <MapClickHandler onLocationSelect={onLocationSelect} />
        <MapUpdater center={center} zoom={zoom} />

        {selectedLocation && (
          <Marker position={[selectedLocation.lat, selectedLocation.lng]}>
            <Popup>
              Selected Location
              <br />
              {selectedLocation.lat.toFixed(6)}, {selectedLocation.lng.toFixed(6)}
            </Popup>
          </Marker>
        )}
      </MapContainer>

      {/* Instructions Overlay */}
      <div className="absolute bottom-4 left-4 bg-dark/90 border-2 border-primary/50 px-4 py-2 font-mono text-xs text-light z-[1000]">
        <span className="material-symbols-outlined text-primary text-sm align-middle mr-2">
          info
        </span>
        Click anywhere on the map to select a location
      </div>
    </div>
  );
}
