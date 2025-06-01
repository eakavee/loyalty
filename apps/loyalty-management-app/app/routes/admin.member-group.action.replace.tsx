import { ActionFunction } from 'react-router';
import { processAuth } from '~/services/authentication.server';
import { deleteMemberGroup } from '~/services/member-group.server';

export const action: ActionFunction = async ({ request }) => {
  try {
    const { org } = await processAuth(request);
    const memberGroupReplacement = await request.json();

    let result = null;
    result = await deleteMemberGroup(org.id, memberGroupReplacement);
    return result;
  } catch (error) {
    if (error instanceof Error) {
      return {
        error: error.message || 'Failed to unassign member group',
        message: error.message,
      };
    }

    return { error: 'An unexpected error occurred' };
  }
};
