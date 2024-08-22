'use client';

import { createContext, useContext, useMemo } from 'react';
import { Member } from '@oolio-group/loyalty-sdk';
// ----------------------------------------------------------------------

type MemberState = Member | null;

type MemberContextValue = {
  member: MemberState;
};

// ----------------------------------------------------------------------

const MemberContext = createContext<MemberContextValue | undefined>(undefined);

export const useMemberContext = () => {
  const context = useContext(MemberContext);

  if (!context) {
    throw new Error(
      'useMemberContext: Context must be used inside MemberProvider',
    );
  }

  return context;
};
// ----------------------------------------------------------------------

type Props = {
  children: React.ReactNode;
  member: MemberState;
};

export const MemberProvider = ({ children, member }: Props) => {
  const memoizedValue = useMemo(
    () => ({
      member,
    }),
    [member],
  );

  return (
    <MemberContext.Provider value={memoizedValue}>
      {children}
    </MemberContext.Provider>
  );
};
