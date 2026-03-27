# React Query Setup

This document describes the React Query setup for API state management in the Renewable Energy Estimator frontend.

## Overview

React Query (@tanstack/react-query) is configured to handle all API interactions with the backend, providing:
- Automatic caching and background refetching
- Loading and error states
- Request deduplication
- Optimistic updates support

## Files

### `query-client.ts`
Configures the QueryClient with default options:
- **staleTime**: 5 minutes - data is considered fresh for 5 minutes
- **gcTime**: 10 minutes - unused data is garbage collected after 10 minutes
- **retry**: 1 - failed requests are retried once
- **refetchOnWindowFocus**: false - prevents automatic refetching when window regains focus

### `providers.tsx`
Client component wrapper that provides the QueryClient to the entire application via QueryClientProvider.

### `hooks.ts`
Custom React Query hooks for API operations:

#### Query Hooks (for fetching data)
- **useEnergyEstimate**: Fetches energy estimates for a location
- **useROICalculation**: Calculates ROI metrics
- **useSavedLocations**: Fetches all saved locations

#### Mutation Hooks (for modifying data)
- **useSaveLocation**: Saves a new location
- **useDeleteLocation**: Deletes a saved location

## Usage

### Basic Query Example

```typescript
import { useEnergyEstimate } from '@/lib/hooks';

function MyComponent() {
  const { data, isLoading, error } = useEnergyEstimate({
    lat: 37.7749,
    lng: -122.4194,
    solar_area: 20,
    solar_efficiency: 18,
  });

  if (isLoading) return <div>Loading...</div>;
  if (error) return <div>Error: {error.message}</div>;
  
  return <div>Solar Output: {data.solar.dailyOutput} kWh</div>;
}
```

### Conditional Fetching

```typescript
const { data, isLoading } = useEnergyEstimate(
  params,
  { enabled: shouldFetch } // Only fetch when shouldFetch is true
);
```

### Mutation Example

```typescript
import { useSaveLocation } from '@/lib/hooks';

function SaveButton() {
  const { mutate, isPending, error } = useSaveLocation();

  const handleSave = () => {
    mutate({
      name: 'My Location',
      latitude: 37.7749,
      longitude: -122.4194,
      energy_data: energyEstimate,
    });
  };

  return (
    <button onClick={handleSave} disabled={isPending}>
      {isPending ? 'Saving...' : 'Save Location'}
    </button>
  );
}
```

## Integration with App Layout

The QueryClientProvider is added to the root layout (`app/layout.tsx`) via the `Providers` component, making React Query available throughout the application.

## Testing

Tests are located in `lib/hooks.test.tsx` and verify:
- Successful data fetching
- Error handling
- Conditional fetching behavior
- Loading states

Run tests with:
```bash
npm test
```

## Benefits

1. **Automatic Caching**: Reduces unnecessary API calls
2. **Loading States**: Built-in loading indicators
3. **Error Handling**: Consistent error management
4. **Type Safety**: Full TypeScript support
5. **Developer Experience**: React DevTools integration for debugging

## Related Files

- `lib/api.ts` - API client functions wrapped by the hooks
- `types/energy.ts` - TypeScript type definitions
- `lib/hooks-usage-example.tsx` - Example usage patterns
