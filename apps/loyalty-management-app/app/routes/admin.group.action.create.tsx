import { ActionFunction } from 'react-router';
import { processAuth } from '~/services/authentication.server';
import { createGroup } from '~/services/groups.server';

export const action: ActionFunction = async ({ request }) => {
  try {
    const { org } = await processAuth(request);
    const rule = await request.json();
    let result = null;
    result = await createGroup(org.id, rule);
    return result;
  } catch (error) {
    if (error instanceof Error) {
      return {
        error: error.message || 'Failed to create group',
        message: error.message,
      };
    }

    return { error: 'An unexpected error occurred' };
  }
};
