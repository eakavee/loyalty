import { ActionFunction } from 'react-router';
import { processAuth } from '~/services/authentication.server';
import { updateGroupById } from '~/services/groups.server';

export const action: ActionFunction = async ({ request, params }) => {
  try {
    const groupId = params?.groupId;
    if (!groupId) {
      return;
    }
    const { org } = await processAuth(request);
    const group = await request.json();
    let result = null;
    if (groupId) {
      result = await updateGroupById(org.id, group.id, group);
    }
    return result;
  } catch (error) {
    if (error instanceof Error) {
      return {
        error: error.message || 'Failed to update group',
        message: error.message,
      };
    }

    return { error: 'An unexpected error occurred' };
  }
};
