import {
  OOM_SERVICE_HOST_API_TOKEN,
  OOM_SERVICE_HOST,
} from '~/config/config.server';
import { OOMResponse } from '~/models/common';
import { Product } from '~/models/products';
import { transformData } from '~/utils/common';

export const getProductFromOrg = async (orgId: string) => {
  const response = await fetch(
    `${OOM_SERVICE_HOST}/management/org/${orgId}/products`,
    {
      headers: {
        Authorization: 'Bearer ' + OOM_SERVICE_HOST_API_TOKEN,
      },
    },
  );

  if (response.status === 404) {
    return null;
  }

  return response.json() as Promise<OOMResponse<Product[]>>;
};

//TODO: handle failure

export const getProductsFromLocation = async (
  locations: string[],
): Promise<{ label: string; value: string }[]> => {
  const fetchPromises = locations.map(async locationId => {
    try {
      const response = await fetch(
        `${OOM_SERVICE_HOST}/management/locations/${locationId}/products`,
        {
          headers: {
            Authorization: 'Bearer ' + OOM_SERVICE_HOST_API_TOKEN,
          },
        },
      );
      return response.json();
    } catch (error) {
      return { data: [] };
    }
  });

  const allProducts = await Promise.all(fetchPromises);
  const products = allProducts
    .map(resp => (Array.isArray(resp) ? resp : resp.data))
    .flat()
    .reduce((acc, product) => {
      if (!acc.some((p: Product) => p.posId === product.posId)) {
        acc.push(product);
      }
      return acc;
    }, []);
  const transformedProducts = transformData(products, 'name', 'posId');

  return transformedProducts;
};
