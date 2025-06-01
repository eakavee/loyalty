import { LoaderFunction } from 'react-router';
import { getExportJobStatus } from '~/services/members.server';

export const loader: LoaderFunction = async ({ request, params }) => {
  const url = new URL(request.url);
  const orgId = url.searchParams.get('orgId');
  const { jobId } = params;

  if (!jobId) {
    return new Response('Missing job ID', { status: 400 });
  }

  if (!orgId) {
    return new Response('Missing org ID', { status: 400 });
  }

  try {
    const status = await getExportJobStatus(orgId, jobId);
    return new Response(JSON.stringify(status), {
      status: 200,
      headers: {
        'Content-Type': 'application/json',
      },
    });
  } catch (error) {
    return new Response('Failed to fetch export job status', { status: 500 });
  }
};
