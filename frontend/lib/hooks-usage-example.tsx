/**
 * Example usage of React Query hooks for energy data fetching
 * 
 * This file demonstrates how to use the custom hooks created for
 * the Renewable Energy Estimator application.
 */

'use client';

import { useEnergyEstimate, useROICalculation, useSavedLocations } from './hooks';
import React from 'react';
// Example 1: Fetching energy estimates
export function EnergyEstimateExample() {
  const { data, isLoading, error } = useEnergyEstimate({
    lat: 37.7749,
    lng: -122.4194,
    solar_area: 20,
    solar_efficiency: 18,
    wind_diameter: 10,
    wind_efficiency: 35,
    wind_height: 10,
  });

  if (isLoading) return <div>Loading energy estimate...</div>;
  if (error) return <div>Error: {error.message}</div>;
  if (!data) return null;

  return (
    <div>
      <h2>Energy Estimate for {data.location.name}</h2>
      <p>Solar Daily Output: {data.solar.dailyOutput} kWh</p>
      <p>Wind Daily Output: {data.wind.dailyOutput} kWh</p>
    </div>
  );
}

// Example 2: Calculating ROI with conditional fetching
export function ROICalculationExample() {
  const monthlyOutput = 500; // kWh
  const installationCost = 15000; // USD
  const electricityRate = 0.12; // USD per kWh

  const { data, isLoading, error } = useROICalculation({
    monthly_energy_output: monthlyOutput,
    installation_cost: installationCost,
    electricity_rate: electricityRate,
  });

  if (isLoading) return <div>Calculating ROI...</div>;
  if (error) return <div>Error: {error.message}</div>;
  if (!data) return null;

  return (
    <div>
      <h2>ROI Analysis</h2>
      <p>Payback Period: {data.paybackPeriod.toFixed(2)} years</p>
      <p>Monthly Savings: ${data.monthlySavings.toFixed(2)}</p>
      <p>Annual Savings: ${data.annualSavings.toFixed(2)}</p>
    </div>
  );
}

// Example 3: Fetching saved locations
export function SavedLocationsExample() {
  const { data: locations, isLoading, error } = useSavedLocations();

  if (isLoading) return <div>Loading saved locations...</div>;
  if (error) return <div>Error: {error.message}</div>;
  if (!locations || locations.length === 0) {
    return <div>No saved locations</div>;
  }

  return (
    <div>
      <h2>Saved Locations</h2>
      <ul>
        {locations.map((location) => (
          <li key={location.id}>
            {location.name} ({location.latitude}, {location.longitude})
          </li>
        ))}
      </ul>
    </div>
  );
}

// Example 4: Conditional fetching (only fetch when user clicks)
export function ConditionalFetchExample() {
  const [shouldFetch, setShouldFetch] = React.useState(false);

  const { data, isLoading } = useEnergyEstimate(
    {
      lat: 37.7749,
      lng: -122.4194,
    },
    { enabled: shouldFetch }
  );

  return (
    <div>
      <button onClick={() => setShouldFetch(true)}>
        Fetch Energy Estimate
      </button>
      {isLoading && <div>Loading...</div>}
      {data && <div>Solar Output: {data.solar.dailyOutput} kWh</div>}
    </div>
  );
}
