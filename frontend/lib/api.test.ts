import { describe, it, expect, beforeEach, vi } from 'vitest';
import {
  getEnergyEstimate,
  calculateROI,
  saveLocation,
  getLocations,
  deleteLocation,
  APIError,
  type EnergyEstimateParams,
  type ROIParams,
  type SaveLocationRequest,
} from './api';
import type { EnergyEstimate, SavedLocation } from '@/types/energy';

// Mock fetch globally
global.fetch = vi.fn();

describe('API Client', () => {
  beforeEach(() => {
    vi.clearAllMocks();
  });

  describe('getEnergyEstimate', () => {
    it('should fetch energy estimate with required parameters', async () => {
      const mockResponse: EnergyEstimate = {
        location: { latitude: 37.7749, longitude: -122.4194, name: 'San Francisco' },
        solar: {
          irradiance: 5.2,
          dailyOutput: 18.72,
          monthlyOutput: 561.6,
          weatherAdjustedOutput: 450.0,
          finalOutput: 405.0,
          systemLossFactor: 0.75,
          uncertaintyFactor: 0.90,
          optimization: {
            optimalTilt: 34,
            optimalOrientation: 'South',
            improvementPercentage: 15.5,
          },
        },
        wind: {
          avgWindSpeed: 7.2,
          adjustedWindSpeed: 7.8,
          dailyOutput: 12.5,
          monthlyOutput: 375.0,
          weatherAdjustedOutput: 380.0,
          finalOutput: 342.0,
          capacityFactor: 0.35,
          uncertaintyFactor: 0.90,
          operatingStatus: 'normal',
          optimization: {
            optimalHubHeight: 15,
            optimalRotorDiameter: 12,
            improvementPercentage: 22.0,
          },
        },
        monthlyForecast: [],
        recommendation: { type: 'hybrid', reasoning: 'Both viable' },
        solarAssumptions: {
          systemLossFactor: 0.75,
          uncertaintyFactor: 0.90,
          panelEfficiency: 18.0,
          panelArea: 20.0,
          dataSource: 'NREL',
          dataTimestamp: '2024-01-15T10:30:00Z',
        },
        windAssumptions: {
          capacityFactor: 0.35,
          uncertaintyFactor: 0.90,
          airDensity: 1.225,
          powerCoefficient: 0.40,
          cutInSpeed: 3.0,
          ratedSpeed: 15.0,
          shutdownSpeed: 25.0,
          hubHeight: 10.0,
          rotorDiameter: 10.0,
          dataSource: 'NREL',
          dataTimestamp: '2024-01-15T10:30:00Z',
        },
        dataQuality: {
          solarDataType: 'historical',
          windDataType: 'mixed',
          solarConfidenceLevel: 'high',
          windConfidenceLevel: 'medium',
          weatherDataAvailable: true,
          lastUpdated: '2024-01-15T10:30:00Z',
        },
      };

      (global.fetch as any).mockResolvedValueOnce({
        ok: true,
        json: async () => mockResponse,
      });

      const params: EnergyEstimateParams = {
        lat: 37.7749,
        lng: -122.4194,
      };

      const result = await getEnergyEstimate(params);

      expect(result).toEqual(mockResponse);
      expect(global.fetch).toHaveBeenCalledWith(
        expect.stringContaining('/api/energy?lat=37.7749&lng=-122.4194'),
        expect.objectContaining({
          headers: expect.objectContaining({
            'Content-Type': 'application/json',
          }),
        })
      );
    });

    it('should include optional parameters in query string', async () => {
      (global.fetch as any).mockResolvedValueOnce({
        ok: true,
        json: async () => ({}),
      });

      const params: EnergyEstimateParams = {
        lat: 37.7749,
        lng: -122.4194,
        solar_area: 25,
        solar_efficiency: 20,
        wind_diameter: 12,
        wind_height: 15,
      };

      await getEnergyEstimate(params);

      const callUrl = (global.fetch as any).mock.calls[0][0];
      expect(callUrl).toContain('solar_area=25');
      expect(callUrl).toContain('solar_efficiency=20');
      expect(callUrl).toContain('wind_diameter=12');
      expect(callUrl).toContain('wind_height=15');
    });

    it('should throw APIError on HTTP error', async () => {
      (global.fetch as any).mockResolvedValueOnce({
        ok: false,
        status: 400,
        statusText: 'Bad Request',
        json: async () => ({ error: 'Invalid latitude' }),
      });

      const params: EnergyEstimateParams = {
        lat: 200, // Invalid
        lng: -122.4194,
      };

      await expect(getEnergyEstimate(params)).rejects.toThrow(APIError);
      await expect(getEnergyEstimate(params)).rejects.toThrow('Invalid latitude');
    });
  });

  describe('calculateROI', () => {
    it('should calculate ROI with valid parameters', async () => {
      const mockResponse = {
        paybackPeriod: 8.33,
        monthlySavings: 60.0,
        annualSavings: 720.0,
      };

      (global.fetch as any).mockResolvedValueOnce({
        ok: true,
        json: async () => mockResponse,
      });

      const params: ROIParams = {
        monthly_energy_output: 500.0,
        installation_cost: 15000.0,
        electricity_rate: 0.12,
      };

      const result = await calculateROI(params);

      expect(result).toEqual(mockResponse);
      expect(global.fetch).toHaveBeenCalledWith(
        expect.stringContaining('/api/roi'),
        expect.objectContaining({
          method: 'POST',
          body: JSON.stringify(params),
        })
      );
    });
  });

  describe('saveLocation', () => {
    it('should save location with energy data', async () => {
      const mockResponse = {
        id: 'uuid-123',
        message: 'Location saved successfully',
      };

      (global.fetch as any).mockResolvedValueOnce({
        ok: true,
        json: async () => mockResponse,
      });

      const request: SaveLocationRequest = {
        name: 'Test Location',
        latitude: 37.7749,
        longitude: -122.4194,
        energy_data: {} as EnergyEstimate,
      };

      const result = await saveLocation(request);

      expect(result).toEqual(mockResponse);
      expect(global.fetch).toHaveBeenCalledWith(
        expect.stringContaining('/api/locations'),
        expect.objectContaining({
          method: 'POST',
          body: JSON.stringify(request),
        })
      );
    });
  });

  describe('getLocations', () => {
    it('should retrieve all saved locations', async () => {
      const mockLocations: SavedLocation[] = [
        {
          id: 'uuid-1',
          name: 'Location 1',
          latitude: 37.7749,
          longitude: -122.4194,
          energyData: {} as EnergyEstimate,
          createdAt: '2024-01-15T10:30:00Z',
        },
      ];

      (global.fetch as any).mockResolvedValueOnce({
        ok: true,
        json: async () => ({ locations: mockLocations }),
      });

      const result = await getLocations();

      expect(result).toEqual(mockLocations);
      expect(global.fetch).toHaveBeenCalledWith(
        expect.stringContaining('/api/locations'),
        expect.any(Object)
      );
    });
  });

  describe('deleteLocation', () => {
    it('should delete a location by id', async () => {
      const mockResponse = {
        message: 'Location deleted successfully',
      };

      (global.fetch as any).mockResolvedValueOnce({
        ok: true,
        json: async () => mockResponse,
      });

      const result = await deleteLocation('uuid-123');

      expect(result).toEqual(mockResponse);
      expect(global.fetch).toHaveBeenCalledWith(
        expect.stringContaining('/api/locations/uuid-123'),
        expect.objectContaining({
          method: 'DELETE',
        })
      );
    });
  });

  describe('Error handling', () => {
    it('should handle network errors', async () => {
      (global.fetch as any).mockRejectedValueOnce(new Error('Network failure'));

      const params: EnergyEstimateParams = {
        lat: 37.7749,
        lng: -122.4194,
      };

      await expect(getEnergyEstimate(params)).rejects.toThrow(APIError);
      await expect(getEnergyEstimate(params)).rejects.toThrow('Network error');
    });

    it('should handle non-JSON error responses', async () => {
      (global.fetch as any).mockResolvedValueOnce({
        ok: false,
        status: 500,
        statusText: 'Internal Server Error',
        json: async () => {
          throw new Error('Not JSON');
        },
      });

      const params: EnergyEstimateParams = {
        lat: 37.7749,
        lng: -122.4194,
      };

      await expect(getEnergyEstimate(params)).rejects.toThrow(APIError);
      await expect(getEnergyEstimate(params)).rejects.toThrow('HTTP 500');
    });
  });
});
