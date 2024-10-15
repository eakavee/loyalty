import { notFound } from 'next/navigation';

import { getLoyaltyProgram } from '@/actions/program';
import { ProgramProvider } from '@/components/program';
import { Metadata } from 'next';
// ----------------------------------------------------------------------
type Params = {
  params: { slug: string };
};

type Props = Params & {
  children: React.ReactNode;
};

export const revalidate = 60; // invalidate cache after 1 minute

export async function generateMetadata({ params }: Params): Promise<Metadata> {
  const program = await getLoyaltyProgram(params.slug);

  return {
    applicationName: program?.name,
    appleWebApp: {
      capable: true,
      title: program?.name,
    },
    ...(program?.logo && {
      icons: [{ rel: 'apple-touch-icon', url: program?.logo }],
    }),
  };
}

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
