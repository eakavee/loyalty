// TODO: to be deleted
import { notFound } from 'next/navigation';

import { getMember } from '@/actions/member';
import { getLoyaltyProgram } from '@/actions/program';
import { MemberProvider } from '@/components/member';
// ----------------------------------------------------------------------
type Props = {
  children: React.ReactNode;
  params: { memberId: string; slug: string };
};

export default async function Layout({ children, params }: Props) {
  const { memberId, slug } = params;
  // TODO: get program from cache
  const program = await getLoyaltyProgram(slug);
  const member = await getMember(program?.orgId!, memberId);

  if (!member) {
    notFound();
  }

  return <MemberProvider member={member}>{children}</MemberProvider>;
}
