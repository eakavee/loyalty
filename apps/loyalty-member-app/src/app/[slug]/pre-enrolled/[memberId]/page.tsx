import { notFound } from 'next/navigation';

import PreEnrolled from './PreEnrolled';
import { CONFIG } from '@/config-global';
import { getMember } from '@/actions/member';
import { getLoyaltyProgram } from '@/actions/program';

// ---------------------------------------------------------------------

export const metadata = { title: `Pre-Enrolled - ${CONFIG.site.name}` };

interface Props {
  params: { slug: string; memberId: string };
}

export default async function Page({ params }: Props) {
  const { slug, memberId } = params;

  const program = await getLoyaltyProgram(slug);
  if (!program) {
    return notFound();
  }
  const member = await getMember(program.orgId, memberId);
  if (!member || !member.enrolled || !member.email) {
    return notFound();
  }

  return <PreEnrolled orgId={program.orgId} memberEmail={member.email} />;
}
