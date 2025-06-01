import { ActionFunction } from 'react-router';
import { processAuth } from '~/services/authentication.server';
import { deleteGroup } from '~/services/groups.server';

export const action: ActionFunction = async ({ request, params }) => {
  try {
    const groupId = params?.groupId;
    if (!groupId) {
      return { error: 'Group ID is required' };
    }

    const { org } = await processAuth(request);
    const result = await deleteGroup(org.id, groupId);

    return result;
  } catch (error) {
    if (error instanceof Error) {
      return {
        error: error.message || 'Failed to delete group',
        message: error.message,
      };
    }

    return { error: 'An unexpected error occurred' };
  }
};
