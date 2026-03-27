import type {
  EnergyEstimate,
  ROIAnalysis,
  SavedLocation,
} from '@/types/energy';

// Get API base URL from environment variables
const API_BASE_URL = process.env.NEXT_PUBLIC_API_URL || 'http://localhost:8080';

// Custom error class for API errors
export class APIError extends Error {
  constructor(
    message: string,
    public status: number,
    public code?: string
  ) {
    super(message);
    this.name = 'APIError';
  }
}

// Generic fetch wrapper with error handling
async function apiFetch<T>(
  endpoint: string,
  options?: RequestInit
): Promise<T> {
  const url = `${API_BASE_URL}${endpoint}`;

  try {
    const response = await fetch(url, {
      ...options,
      headers: {
        'Content-Type': 'application/json',
        ...options?.headers,
      },
    });

    if (!response.ok) {
      // Try to parse error response
      let errorMessage = `HTTP ${response.status}: ${response.statusText}`;
      let errorCode: string | undefined;

      try {
        const errorData = await response.json();
        if (errorData.error) {
          errorMessage = errorData.error;
        }
        if (errorData.code) {
          errorCode = errorData.code;
        }
      } catch {
        // If error response is not JSON, use default message
      }

      throw new APIError(errorMessage, response.status, errorCode);
    }

    return await response.json();
  } catch (error) {
    if (error instanceof APIError) {
      throw error;
    }

    // Network or other errors
    if (error instanceof Error) {
      throw new APIError(
        `Network error: ${error.message}`,
        0
      );
    }

    throw new APIError('An unknown error occurred', 0);
  }
}

// Energy estimate parameters
export interface EnergyEstimateParams {
  lat: number;
  lng: number;
  solar_area?: number;
  solar_efficiency?: number;
  solar_loss_factor?: number;
  wind_diameter?: number;
  wind_efficiency?: number;
  wind_height?: number;
  wind_rated_power?: number;
  wind_capacity_factor?: number;
}

// Get energy estimate for a location
export async function getEnergyEstimate(
  params: EnergyEstimateParams
): Promise<EnergyEstimate> {
  const queryParams = new URLSearchParams();

  // Add required parameters
  queryParams.append('lat', params.lat.toString());
  queryParams.append('lng', params.lng.toString());

  // Add optional parameters if provided
  if (params.solar_area !== undefined) {
    queryParams.append('solar_area', params.solar_area.toString());
  }
  if (params.solar_efficiency !== undefined) {
    queryParams.append('solar_efficiency', params.solar_efficiency.toString());
  }
  if (params.solar_loss_factor !== undefined) {
    queryParams.append('solar_loss_factor', params.solar_loss_factor.toString());
  }
  if (params.wind_diameter !== undefined) {
    queryParams.append('wind_diameter', params.wind_diameter.toString());
  }
  if (params.wind_efficiency !== undefined) {
    queryParams.append('wind_efficiency', params.wind_efficiency.toString());
  }
  if (params.wind_height !== undefined) {
    queryParams.append('wind_height', params.wind_height.toString());
  }
  if (params.wind_rated_power !== undefined) {
    queryParams.append('wind_rated_power', params.wind_rated_power.toString());
  }
  if (params.wind_capacity_factor !== undefined) {
    queryParams.append('wind_capacity_factor', params.wind_capacity_factor.toString());
  }

  return apiFetch<EnergyEstimate>(`/api/energy?${queryParams.toString()}`);
}

// ROI calculation parameters
export interface ROIParams {
  monthly_energy_output: number;
  installation_cost: number;
  electricity_rate: number;
}

// Calculate ROI metrics
export async function calculateROI(params: ROIParams): Promise<ROIAnalysis> {
  return apiFetch<ROIAnalysis>('/api/roi', {
    method: 'POST',
    body: JSON.stringify(params),
  });
}

// Save location request
export interface SaveLocationRequest {
  name: string;
  latitude: number;
  longitude: number;
  energy_data: EnergyEstimate;
}

// Save location response
export interface SaveLocationResponse {
  id: string;
  message: string;
}

// Save a location with energy data
export async function saveLocation(
  location: SaveLocationRequest
): Promise<SaveLocationResponse> {
  return apiFetch<SaveLocationResponse>('/api/locations', {
    method: 'POST',
    body: JSON.stringify(location),
  });
}

// Get locations response
export interface GetLocationsResponse {
  locations: SavedLocation[];
}

// Get all saved locations
export async function getLocations(): Promise<SavedLocation[]> {
  const response = await apiFetch<GetLocationsResponse>('/api/locations');
  return response.locations;
}

// Delete location response
export interface DeleteLocationResponse {
  message: string;
}

// Delete a saved location
export async function deleteLocation(id: string): Promise<DeleteLocationResponse> {
  return apiFetch<DeleteLocationResponse>(`/api/locations/${id}`, {
    method: 'DELETE',
  });
}
