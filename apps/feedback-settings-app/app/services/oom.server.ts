import { OOM_SERVICE_HOST, OOM_SERVICE_HOST_API_TOKEN } from '~/config.server';

import type { Location, OOMResponse } from '~/types/locations';

export const getLocationsFromOOM = async (orgId: string) => {
  const response = await fetch(
    `${OOM_SERVICE_HOST}/management/org/${orgId}/locations`,
    {
      headers: {
        Authorization: 'Bearer ' + OOM_SERVICE_HOST_API_TOKEN,
      },
    },
  );

  if (response.status === 404) {
    return null;
  }
  return response.json() as Promise<OOMResponse<Location[]>>;
};
