import React from 'react';
import { Body, Font, Head, Html, Preview, Img } from '@react-email/components';
import { CommonControlSchema } from '../workflows/common';

type Props = {
  children: React.ReactNode;
} & CommonControlSchema;

export const StandardEmailLayout = ({ children, subject }: Props) => {
  return (
    <Html>
      <Head>
        <Font
          fontFamily="Inter"
          fallbackFontFamily="sans-serif"
          webFont={{
            url: 'https://fonts.googleapis.com/css2?family=Inter:wght@400;700&display=swap',
            format: 'woff2',
          }}
          fontStyle="normal"
        />
      </Head>
      <Preview>{subject}</Preview>
      <Body>
        {children}
        <Img
          src="http://cdn.mcauto-images-production.sendgrid.net/893b9b5cd896e392/68e6a7a7-ec17-4b49-a244-2d8dd05e0e1e/300x200.png"
          width="150"
          height="100"
          style={{
            margin: '40px auto',
          }}
        />
      </Body>
    </Html>
  );
};
