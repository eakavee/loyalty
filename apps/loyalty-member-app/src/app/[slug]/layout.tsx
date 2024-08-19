import { notFound } from 'next/navigation';
import { revalidatePath } from 'next/cache';

import { getLoyaltyProgram } from '@/actions/program';
import { ProgramProvider } from '@/components/program';
// ----------------------------------------------------------------------
type Props = {
  children: React.ReactNode;
  params: { slug: string };
};

export default async function Layout({ children, params }: Props) {
  revalidatePath(`/${params.slug}`);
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
