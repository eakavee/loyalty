import { OOM_SERVICE_HOST, OOM_SERVICE_HOST_API_TOKEN } from '~/config.server';
import type { DataResponse } from '@oolio-group/oom-types';

import type { Location } from '~/types/locations';

export const getLocationsFromOOM = async (
  orgId: string,
): Promise<DataResponse<Location[]>> => {
  try {
    const response = await fetch(
      `${OOM_SERVICE_HOST}/management/org/${orgId}/locations`,
      {
        headers: {
          Authorization: 'Bearer ' + OOM_SERVICE_HOST_API_TOKEN,
        },
      },
    );

    if (!response.ok) {
      return {
        errMes: 'Failed to get locations',
        data: [] as Location[],
      };
    }

    const result = await response.json();
    if (result.error) {
      return {
        errMes: result.error,
        data: [] as Location[],
      };
    }
    return {
      data: result.data as Location[],
    };
  } catch (error) {
    console.log('error', error);
    return {
      errMes: 'Failed to get locations',
      data: [] as Location[],
    };
  }
};
