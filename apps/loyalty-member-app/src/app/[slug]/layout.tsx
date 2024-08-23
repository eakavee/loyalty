import { notFound } from 'next/navigation';

import { getLoyaltyProgram } from '@/actions/program';
import { ProgramProvider } from '@/components/program';
// ----------------------------------------------------------------------
type Props = {
  children: React.ReactNode;
  params: { slug: string };
};

export const revalidate = 60; // invalidate cache after 1 minute

export default async function Layout({ children, params }: Props) {
  const program = await getLoyaltyProgram(params.slug);
  if (!program) {
    notFound();
  }

  return (
    <ProgramProvider program={program} slug={params.slug}>
      {children}
    </ProgramProvider>
  );
}
