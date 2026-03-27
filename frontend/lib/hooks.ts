import { useMutation, useQuery } from '@tanstack/react-query';
import {
  getEnergyEstimate,
  calculateROI,
  saveLocation,
  getLocations,
  deleteLocation,
  type EnergyEstimateParams,
  type ROIParams,
  type SaveLocationRequest,
} from './api';
import type { EnergyEstimate, ROIAnalysis, SavedLocation } from '@/types/energy';

// Hook for fetching energy estimates
export function useEnergyEstimate(
  params: EnergyEstimateParams | null,
  options?: { enabled?: boolean }
) {
  return useQuery<EnergyEstimate, Error>({
    queryKey: ['energy-estimate', params],
    queryFn: () => {
      if (!params) {
        throw new Error('Parameters are required');
      }
      return getEnergyEstimate(params);
    },
    enabled: options?.enabled !== false && params !== null,
  });
}

// Hook for calculating ROI
export function useROICalculation(
  params: ROIParams | null,
  options?: { enabled?: boolean }
) {
  return useQuery<ROIAnalysis, Error>({
    queryKey: ['roi-calculation', params],
    queryFn: () => {
      if (!params) {
        throw new Error('Parameters are required');
      }
      return calculateROI(params);
    },
    enabled: options?.enabled !== false && params !== null,
  });
}

// Hook for fetching saved locations
export function useSavedLocations() {
  return useQuery<SavedLocation[], Error>({
    queryKey: ['saved-locations'],
    queryFn: getLocations,
  });
}

// Hook for saving a location (mutation)
export function useSaveLocation() {
  return useMutation({
    mutationFn: (location: SaveLocationRequest) => saveLocation(location),
  });
}

// Hook for deleting a location (mutation)
export function useDeleteLocation() {
  return useMutation({
    mutationFn: (id: string) => deleteLocation(id),
  });
}
