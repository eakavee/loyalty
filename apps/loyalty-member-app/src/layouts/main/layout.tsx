'use client';

import Image from 'next/image';

import { useProgramContext } from '@/components/program';
import styles from './layout.module.css';
// ----------------------------------------------------------------------

export type MainLayoutProps = {
  children: React.ReactNode;
};

export default function MainLayout({ children }: MainLayoutProps) {
  const { program } = useProgramContext();

  return (
    <main className={styles.screen}>
      <div className={styles.header}>
        {/* TODO: Get logo from program */}
        <Image
          loading="eager"
          alt={program?.name || ''}
          width={300}
          height={100}
          style={{ objectFit: 'contain' }}
          priority={true}
          src="https://design.oolio.dev/logo/oolio-lettermark-primary.webp"
        />
        <h1>{program?.name}</h1>
      </div>
      <div className={styles.content}>{children}</div>
    </main>
  );
}
