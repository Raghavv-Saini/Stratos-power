import { describe, it, expect, vi, beforeEach } from 'vitest';
import { renderHook, waitFor } from '@testing-library/react';
import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
import { useEnergyEstimate, useROICalculation, useSavedLocations } from './hooks';
import * as api from './api';
import type { EnergyEstimate, ROIAnalysis, SavedLocation } from '@/types/energy';

// Mock the API module
vi.mock('./api');

// Helper to create a wrapper with QueryClient
function createWrapper() {
  const queryClient = new QueryClient({
    defaultOptions: {
      queries: {
        retry: false,
      },
    },
  });
  return ({ children }: { children: React.ReactNode }) => (
    <QueryClientProvider client={queryClient}>{children}</QueryClientProvider>
  );
}

describe('useEnergyEstimate', () => {
  beforeEach(() => {
    vi.clearAllMocks();
  });

  it('should fetch energy estimate when params are provided', async () => {
    const mockData: Partial<EnergyEstimate> = {
      location: { latitude: 37.7749, longitude: -122.4194, name: 'San Francisco' },
    };

    vi.mocked(api.getEnergyEstimate).mockResolvedValue(mockData as EnergyEstimate);

    const params = { lat: 37.7749, lng: -122.4194 };
    const { result } = renderHook(() => useEnergyEstimate(params), {
      wrapper: createWrapper(),
    });

    expect(result.current.isLoading).toBe(true);

    await waitFor(() => expect(result.current.isSuccess).toBe(true));

    expect(result.current.data).toEqual(mockData);
    expect(api.getEnergyEstimate).toHaveBeenCalledWith(params);
  });

  it('should not fetch when params are null', () => {
    const { result } = renderHook(() => useEnergyEstimate(null), {
      wrapper: createWrapper(),
    });

    expect(result.current.isLoading).toBe(false);
    expect(result.current.data).toBeUndefined();
    expect(api.getEnergyEstimate).not.toHaveBeenCalled();
  });

  it('should handle errors', async () => {
    const error = new Error('API Error');
    vi.mocked(api.getEnergyEstimate).mockRejectedValue(error);

    const params = { lat: 37.7749, lng: -122.4194 };
    const { result } = renderHook(() => useEnergyEstimate(params), {
      wrapper: createWrapper(),
    });

    await waitFor(() => expect(result.current.isError).toBe(true));

    expect(result.current.error).toEqual(error);
  });
});

describe('useROICalculation', () => {
  beforeEach(() => {
    vi.clearAllMocks();
  });

  it('should calculate ROI when params are provided', async () => {
    const mockData: ROIAnalysis = {
      paybackPeriod: 8.5,
      monthlySavings: 100,
      annualSavings: 1200,
    };

    vi.mocked(api.calculateROI).mockResolvedValue(mockData);

    const params = {
      monthly_energy_output: 500,
      installation_cost: 10000,
      electricity_rate: 0.12,
    };

    const { result } = renderHook(() => useROICalculation(params), {
      wrapper: createWrapper(),
    });

    expect(result.current.isLoading).toBe(true);

    await waitFor(() => expect(result.current.isSuccess).toBe(true));

    expect(result.current.data).toEqual(mockData);
    expect(api.calculateROI).toHaveBeenCalledWith(params);
  });

  it('should not fetch when params are null', () => {
    const { result } = renderHook(() => useROICalculation(null), {
      wrapper: createWrapper(),
    });

    expect(result.current.isLoading).toBe(false);
    expect(result.current.data).toBeUndefined();
    expect(api.calculateROI).not.toHaveBeenCalled();
  });
});

describe('useSavedLocations', () => {
  beforeEach(() => {
    vi.clearAllMocks();
  });

  it('should fetch saved locations', async () => {
    const mockData: SavedLocation[] = [
      {
        id: '1',
        name: 'Location 1',
        latitude: 37.7749,
        longitude: -122.4194,
        energyData: {} as EnergyEstimate,
        createdAt: '2024-01-01T00:00:00Z',
      },
    ];

    vi.mocked(api.getLocations).mockResolvedValue(mockData);

    const { result } = renderHook(() => useSavedLocations(), {
      wrapper: createWrapper(),
    });

    expect(result.current.isLoading).toBe(true);

    await waitFor(() => expect(result.current.isSuccess).toBe(true));

    expect(result.current.data).toEqual(mockData);
    expect(api.getLocations).toHaveBeenCalled();
  });
});
