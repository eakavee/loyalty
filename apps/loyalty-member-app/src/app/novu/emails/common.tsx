import React from 'react';
import { Body, Head, Html, Preview } from '@react-email/components';
import { CommonControlSchema } from '../workflows/common';

type Props = {
  children: React.ReactNode;
} & CommonControlSchema;

export const StandardEmailLayout = ({ children, subject }: Props) => {
  return (
    <Html>
      <Head />
      <Preview>{subject}</Preview>
      <Body>{children}</Body>
    </Html>
  );
};
