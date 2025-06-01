import { ActionFunction } from 'react-router';
import { processAuth } from '~/services/authentication.server';
import { exportMembers } from '~/services/members.server';

export const action: ActionFunction = async ({ request }) => {
  const { org } = await processAuth(request);
  const data = await request.json();

  try {
    const result = await exportMembers(org.id, data);
    return new Response(JSON.stringify(result), {
      status: 200,
      headers: {
        'Content-Type': 'application/json',
      },
    });
  } catch (error) {
    return new Response('Failed to export members', { status: 500 });
  }
};
