import { ActionFunction } from 'react-router';
import { processAuth } from '~/services/authentication.server';
import { createMemberGroup } from '~/services/member-group.server';

export const action: ActionFunction = async ({ request }) => {
  try {
    const { org } = await processAuth(request);
    const memberGroupExtend = await request.json();
    let result = null;
    result = await createMemberGroup(org.id, memberGroupExtend);
    return result;
  } catch (error) {
    if (error instanceof Error) {
      return {
        error: error.message || 'Failed to assign member group',
        message: error.message,
      };
    }

    return { error: 'An unexpected error occurred' };
  }
};
