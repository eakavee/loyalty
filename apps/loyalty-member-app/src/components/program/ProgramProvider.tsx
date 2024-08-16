'use client';

import { createContext, useContext, useMemo } from 'react';
import { LoyaltyProgram } from '@oolio-group/loyalty-sdk';
// ----------------------------------------------------------------------

type ProgramState = LoyaltyProgram | null;

type ProgramContextValue = {
  program: ProgramState;
  slug: string;
};

// ----------------------------------------------------------------------

const ProgramContext = createContext<ProgramContextValue | undefined>(
  undefined,
);

export const useProgramContext = () => {
  const context = useContext(ProgramContext);

  if (!context) {
    throw new Error(
      'useProgramContext: Context must be used inside ProgramProvider',
    );
  }

  return context;
};
// ----------------------------------------------------------------------

type Props = {
  children: React.ReactNode;
  program: ProgramState;
  slug: string;
};

export const ProgramProvider = ({ children, program, slug }: Props) => {
  const memoizedValue = useMemo(
    () => ({
      program,
      slug,
    }),
    [program, slug],
  );

  return (
    <ProgramContext.Provider value={memoizedValue}>
      {children}
    </ProgramContext.Provider>
  );
};
