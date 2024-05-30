import { useFetcher } from '@remix-run/react';
import { useEffect } from 'react';

export function useProducts(
  locations: string[],
  orgId: string,
): { data: { label: string; value: string }[]; loading: boolean } {
  const { load, ...fetcher } =
    useFetcher<Array<{ label: string; value: string }>>();

  useEffect(() => {
    if (locations) {
      const params = new URLSearchParams({});
      locations.forEach(location => params.append('location', location));
      params.append('orgId', orgId);

      const url = `/admin/data/product?${params.toString()}`;

      load(url);
    }
  }, [load, locations, orgId]);

  return {
    data: fetcher.data || [],
    loading: fetcher.state !== 'idle',
  };
}
