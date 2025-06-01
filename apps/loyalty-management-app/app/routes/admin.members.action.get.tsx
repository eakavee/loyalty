import { LoaderFunction, ShouldRevalidateFunction } from 'react-router';
import { processAuth } from '~/services/authentication.server';
import { getPaginatedMembers } from '~/services/members.server';

export const shouldRevalidate: ShouldRevalidateFunction = ({
  currentUrl,
  nextUrl,
  defaultShouldRevalidate,
}) => {
  if (currentUrl.toString() === nextUrl.toString()) {
    return false;
  }
  return defaultShouldRevalidate;
};

export const loader: LoaderFunction = async ({ request }) => {
  const url = new URL(request.url);
  const cursor = url.searchParams.get('cursor') || '';
  const query = url.searchParams.get('query') || '';
  const group = url.searchParams.get('group') || '';
  const groupId = url.searchParams.get('groupId') || '';
  const enrollmentSource = url.searchParams.get('enrollmentSource') || '';
  const marketingSubscriber = url.searchParams.get('marketingSubscriber') || '';
  const { org } = await processAuth(request);
  const result = await getPaginatedMembers(
    org.id,
    cursor,
    50,
    query,
    group,
    groupId,
    enrollmentSource,
    marketingSubscriber,
  );
  return result;
};
