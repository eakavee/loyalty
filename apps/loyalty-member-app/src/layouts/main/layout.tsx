'use client';

import Image from 'next/image';

import { useProgramContext } from '@/components/program';
import styles from './layout.module.css';
import { setPrimaryColorInStylesheet } from '@oolio-group/design-ui-react';
// ----------------------------------------------------------------------

export type MainLayoutProps = {
  children: React.ReactNode;
};

export default function MainLayout({ children }: MainLayoutProps) {
  const { program } = useProgramContext();
  if (typeof document !== 'undefined' && program.brandColor) {
    setPrimaryColorInStylesheet(program.brandColor);
  }

  return (
    <main className={styles.screen}>
      <div className={styles.header}>
        {program.logo && (
          <Image
            loading="eager"
            alt={program.name || ''}
            width={300}
            height={100}
            style={{ objectFit: 'contain' }}
            priority={true}
            src={program.logo}
          />
        )}
        <h1>{program.name}</h1>
      </div>
      <div className={styles.content}>{children}</div>
    </main>
  );
}
