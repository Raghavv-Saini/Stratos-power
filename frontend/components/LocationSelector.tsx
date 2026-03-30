'use client';

import { useState, useEffect } from 'react';
import { Input } from './ui';

interface LocationSuggestion {
  placeId: string;
  displayName: string;
  lat: number;
  lon: number;
}

interface LocationSelectorProps {
  onLocationSelect: (lat: number, lng: number, address: string) => void;
  selectedLocation?: { lat: number; lng: number; address: string } | null;
}

export function LocationSelector({ onLocationSelect, selectedLocation }: LocationSelectorProps) {
  const [searchQuery, setSearchQuery] = useState('');
  const [suggestions, setSuggestions] = useState<LocationSuggestion[]>([]);
  const [isLoading, setIsLoading] = useState(false);
  const [error, setError] = useState<string | null>(null);
  const [showSuggestions, setShowSuggestions] = useState(false);

  // Fetch suggestions when search query changes
  useEffect(() => {
    if (!searchQuery || searchQuery.length < 3) {
      setSuggestions([]);
      setShowSuggestions(false);
      return;
    }

    const timer = setTimeout(() => {
      fetchSuggestions(searchQuery);
    }, 500); // Debounce to respect Nominatim rate limit (1 req/sec)

    return () => clearTimeout(timer);
  }, [searchQuery]);

  const fetchSuggestions = async (query: string) => {
    setIsLoading(true);
    setError(null);

    try {
      const url = `https://nominatim.openstreetmap.org/search?q=${encodeURIComponent(query)}&format=json&limit=5`;
      
      const response = await fetch(url, {
        headers: {
          'User-Agent': 'StratosPower/1.0',
        },
      });

      if (!response.ok) {
        throw new Error('Failed to fetch location suggestions');
      }

      const data = await response.json();
      
      if (Array.isArray(data) && data.length > 0) {
        setSuggestions(
          data.map((item: any) => ({
            placeId: item.place_id,
            displayName: item.display_name,
            lat: parseFloat(item.lat),
            lon: parseFloat(item.lon),
          }))
        );
        setShowSuggestions(true);
      } else {
        setSuggestions([]);
        setShowSuggestions(false);
      }
    } catch (err) {
      setError('Failed to fetch location suggestions');
      setSuggestions([]);
      setShowSuggestions(false);
    } finally {
      setIsLoading(false);
    }
  };

  const handleSuggestionClick = (suggestion: LocationSuggestion) => {
    setSearchQuery(suggestion.displayName);
    setShowSuggestions(false);
    onLocationSelect(suggestion.lat, suggestion.lon, suggestion.displayName);
  };

  return (
    <div className="relative">
      {/* Search Input */}
      <div className="relative">
        <Input
          type="text"
          placeholder="Search location (e.g., San Francisco, CA)"
          value={searchQuery}
          onChange={(e) => setSearchQuery(e.target.value)}
          onFocus={() => suggestions.length > 0 && setShowSuggestions(true)}
          className="w-full"
        />
        {isLoading && (
          <div className="absolute right-3 top-1/2 -translate-y-1/2">
            <span className="material-symbols-outlined text-primary animate-spin">
              progress_activity
            </span>
          </div>
        )}
      </div>

      {/* Error Message */}
      {error && (
        <div className="mt-2 p-3 bg-red-500/10 border-2 border-red-500 text-red-500 font-mono text-sm">
          <span className="material-symbols-outlined text-base align-middle mr-2">
            error
          </span>
          {error}
        </div>
      )}

      {/* Suggestions Dropdown */}
      {showSuggestions && suggestions.length > 0 && (
        <div className="absolute z-[1100] w-full mt-2 bg-[#0e0e0e] border-2 border-[#84967e] hard-shadow max-h-64 overflow-y-auto">
          {suggestions.map((suggestion) => (
            <button
              key={suggestion.placeId}
              onClick={() => handleSuggestionClick(suggestion)}
              className="w-full text-left px-4 py-3 hover:bg-[#2a2a2a] border-b-2 border-[#84967e] last:border-b-0 transition-all duration-200 font-mono text-sm text-[#00ff41]"
            >
              <span className="material-symbols-outlined text-[#00ff41] text-base align-middle mr-2">
                location_on
              </span>
              <span className="text-[#e5e2e1]">{suggestion.displayName}</span>
            </button>
          ))}
        </div>
      )}

      {/* Selected Location Display */}
      {selectedLocation && (
        <div className="mt-3 p-3 bg-primary/5 border-2 border-primary/30 font-mono text-sm">
          <div className="flex items-start gap-2">
            <span className="material-symbols-outlined text-primary text-base">
              check_circle
            </span>
            <div className="flex-1">
              <div className="text-light mb-1">{selectedLocation.address}</div>
              <div className="text-gray-400 text-xs">
                Lat: {selectedLocation.lat.toFixed(6)}, Lng: {selectedLocation.lng.toFixed(6)}
              </div>
            </div>
          </div>
        </div>
      )}
    </div>
  );
}
