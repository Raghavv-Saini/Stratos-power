'use client';

import { useState, useEffect, useRef } from 'react';
import { Input } from './ui';

interface LocationSuggestion {
  placeId: string;
  description: string;
  lat?: number;
  lng?: number;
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
  const autocompleteService = useRef<google.maps.places.AutocompleteService | null>(null);
  const geocoder = useRef<google.maps.Geocoder | null>(null);

  // Initialize Google Maps services
  useEffect(() => {
    if (typeof window !== 'undefined' && window.google) {
      autocompleteService.current = new google.maps.places.AutocompleteService();
      geocoder.current = new google.maps.Geocoder();
    }
  }, []);

  // Fetch suggestions when search query changes
  useEffect(() => {
    if (!searchQuery || searchQuery.length < 3) {
      setSuggestions([]);
      setShowSuggestions(false);
      return;
    }

    const timer = setTimeout(() => {
      fetchSuggestions(searchQuery);
    }, 300); // Debounce

    return () => clearTimeout(timer);
  }, [searchQuery]);

  const fetchSuggestions = async (query: string) => {
    if (!autocompleteService.current) {
      setError('Google Maps not loaded');
      return;
    }

    setIsLoading(true);
    setError(null);

    try {
      autocompleteService.current.getPlacePredictions(
        { input: query },
        (predictions, status) => {
          setIsLoading(false);
          
          if (status === google.maps.places.PlacesServiceStatus.OK && predictions) {
            setSuggestions(
              predictions.map((p) => ({
                placeId: p.place_id,
                description: p.description,
              }))
            );
            setShowSuggestions(true);
          } else if (status === google.maps.places.PlacesServiceStatus.ZERO_RESULTS) {
            setSuggestions([]);
            setShowSuggestions(false);
          } else {
            setError('Failed to fetch location suggestions');
            setSuggestions([]);
            setShowSuggestions(false);
          }
        }
      );
    } catch (err) {
      setIsLoading(false);
      setError('Geocoding error occurred');
      setSuggestions([]);
      setShowSuggestions(false);
    }
  };

  const handleSuggestionClick = async (suggestion: LocationSuggestion) => {
    if (!geocoder.current) {
      setError('Google Maps not loaded');
      return;
    }

    setIsLoading(true);
    setError(null);
    setShowSuggestions(false);

    try {
      geocoder.current.geocode(
        { placeId: suggestion.placeId },
        (results, status) => {
          setIsLoading(false);

          if (status === google.maps.GeocoderStatus.OK && results && results[0]) {
            const location = results[0].geometry.location;
            const lat = location.lat();
            const lng = location.lng();
            const address = results[0].formatted_address;

            setSearchQuery(address);
            onLocationSelect(lat, lng, address);
          } else {
            setError('Failed to get coordinates for selected location');
          }
        }
      );
    } catch (err) {
      setIsLoading(false);
      setError('Geocoding error occurred');
    }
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
        <div className="absolute z-50 w-full mt-2 bg-dark border-2 border-primary hard-shadow max-h-64 overflow-y-auto">
          {suggestions.map((suggestion) => (
            <button
              key={suggestion.placeId}
              onClick={() => handleSuggestionClick(suggestion)}
              className="w-full text-left px-4 py-3 hover:bg-primary/10 border-b border-gray-800 last:border-b-0 transition-colors font-mono text-sm text-light"
            >
              <span className="material-symbols-outlined text-primary text-base align-middle mr-2">
                location_on
              </span>
              {suggestion.description}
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
