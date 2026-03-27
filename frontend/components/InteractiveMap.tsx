'use client';

import { useEffect, useRef, useState } from 'react';

interface InteractiveMapProps {
  center?: { lat: number; lng: number };
  zoom?: number;
  onLocationSelect: (lat: number, lng: number, address: string) => void;
  selectedLocation?: { lat: number; lng: number } | null;
}

export function InteractiveMap({
  center = { lat: 37.7749, lng: -122.4194 }, // Default: San Francisco
  zoom = 10,
  onLocationSelect,
  selectedLocation,
}: InteractiveMapProps) {
  const mapRef = useRef<HTMLDivElement>(null);
  const mapInstanceRef = useRef<google.maps.Map | null>(null);
  const markerRef = useRef<google.maps.Marker | null>(null);
  const geocoderRef = useRef<google.maps.Geocoder | null>(null);
  const [isLoading, setIsLoading] = useState(true);
  const [error, setError] = useState<string | null>(null);

  // Initialize map
  useEffect(() => {
    if (!mapRef.current || mapInstanceRef.current) return;

    if (typeof window === 'undefined' || !window.google) {
      setError('Google Maps not loaded');
      setIsLoading(false);
      return;
    }

    try {
      // Initialize geocoder
      geocoderRef.current = new google.maps.Geocoder();

      // Create map
      const map = new google.maps.Map(mapRef.current, {
        center,
        zoom,
        styles: [
          {
            elementType: 'geometry',
            stylers: [{ color: '#1a1a1a' }],
          },
          {
            elementType: 'labels.text.stroke',
            stylers: [{ color: '#000000' }],
          },
          {
            elementType: 'labels.text.fill',
            stylers: [{ color: '#00ff41' }],
          },
          {
            featureType: 'water',
            elementType: 'geometry',
            stylers: [{ color: '#0a0a0a' }],
          },
          {
            featureType: 'road',
            elementType: 'geometry',
            stylers: [{ color: '#2a2a2a' }],
          },
        ],
        disableDefaultUI: false,
        zoomControl: true,
        mapTypeControl: false,
        streetViewControl: false,
        fullscreenControl: true,
      });

      mapInstanceRef.current = map;

      // Add click listener
      map.addListener('click', async (e: google.maps.MapMouseEvent) => {
        if (e.latLng) {
          const lat = e.latLng.lat();
          const lng = e.latLng.lng();
          
          // Perform reverse geocoding
          await reverseGeocode(lat, lng);
        }
      });

      setIsLoading(false);
    } catch (err) {
      setError('Failed to initialize map');
      setIsLoading(false);
    }
  }, []);

  // Update map center when center prop changes
  useEffect(() => {
    if (mapInstanceRef.current && center) {
      mapInstanceRef.current.setCenter(center);
      mapInstanceRef.current.setZoom(zoom);
    }
  }, [center, zoom]);

  // Update marker when selected location changes
  useEffect(() => {
    if (!mapInstanceRef.current) return;

    // Remove existing marker
    if (markerRef.current) {
      markerRef.current.setMap(null);
    }

    // Add new marker if location is selected
    if (selectedLocation) {
      markerRef.current = new google.maps.Marker({
        position: selectedLocation,
        map: mapInstanceRef.current,
        icon: {
          path: google.maps.SymbolPath.CIRCLE,
          scale: 10,
          fillColor: '#00ff41',
          fillOpacity: 1,
          strokeColor: '#000000',
          strokeWeight: 2,
        },
      });
    }
  }, [selectedLocation]);

  const reverseGeocode = async (lat: number, lng: number) => {
    if (!geocoderRef.current) {
      onLocationSelect(lat, lng, `${lat.toFixed(6)}, ${lng.toFixed(6)}`);
      return;
    }

    try {
      geocoderRef.current.geocode(
        { location: { lat, lng } },
        (results, status) => {
          if (status === google.maps.GeocoderStatus.OK && results && results[0]) {
            const address = results[0].formatted_address;
            onLocationSelect(lat, lng, address);
          } else {
            // Fallback to coordinates if reverse geocoding fails
            onLocationSelect(lat, lng, `${lat.toFixed(6)}, ${lng.toFixed(6)}`);
          }
        }
      );
    } catch (err) {
      // Fallback to coordinates on error
      onLocationSelect(lat, lng, `${lat.toFixed(6)}, ${lng.toFixed(6)}`);
    }
  };

  if (error) {
    return (
      <div className="w-full h-full bg-dark border-2 border-red-500 hard-shadow flex items-center justify-center">
        <div className="text-center p-6">
          <span className="material-symbols-outlined text-red-500 text-5xl mb-4 block">
            error
          </span>
          <p className="text-red-500 font-mono text-sm">{error}</p>
        </div>
      </div>
    );
  }

  return (
    <div className="relative w-full h-full">
      {/* Map Container */}
      <div
        ref={mapRef}
        className="w-full h-full border-2 border-primary hard-shadow"
      />

      {/* Loading Overlay */}
      {isLoading && (
        <div className="absolute inset-0 bg-dark/90 flex items-center justify-center">
          <div className="text-center">
            <span className="material-symbols-outlined text-primary text-5xl animate-spin block mb-4">
              progress_activity
            </span>
            <p className="text-primary font-mono text-sm">Loading map...</p>
          </div>
        </div>
      )}

      {/* Instructions Overlay */}
      <div className="absolute bottom-4 left-4 bg-dark/90 border-2 border-primary/50 px-4 py-2 font-mono text-xs text-light">
        <span className="material-symbols-outlined text-primary text-sm align-middle mr-2">
          info
        </span>
        Click anywhere on the map to select a location
      </div>
    </div>
  );
}
