import { useFetcher } from 'react-router';
import { useEffect } from 'react';

type Props = {
  data: { label: string; value: string }[];
  loading: boolean;
  getProductName: (
    allProducts: Array<{ value: string; label: string }>,
  ) => (refId: string) => string;
};

export function useProducts(locations: string[], orgId: string): Props {
  const { load, ...fetcher } =
    useFetcher<Array<{ label: string; value: string }>>();

  const getProductName = (
    allProducts: Array<{ value: string; label: string }>,
  ) => {
    const productMap = new Map(
      allProducts.map(product => [product.value, product.label]),
    );

    return (refId: string): string => {
      return productMap.get(refId) || 'Product Label';
    };
  };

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
    getProductName: getProductName,
  };
}
