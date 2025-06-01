import { ActionFunction } from 'react-router';
import { processAuth } from '~/services/authentication.server';
import { createMember } from '~/services/members.server';

export const action: ActionFunction = async ({ request }) => {
  try {
    const { org } = await processAuth(request);
    const member = await request.json();
    let result = null;
    result = await createMember(org.id, member);
    return result;
  } catch (error) {
    if (error instanceof Error) {
      return {
        error: error.message || 'Failed to create member',
        message: error.message,
      };
    }

    return { error: 'An unexpected error occurred' };
  }
};
