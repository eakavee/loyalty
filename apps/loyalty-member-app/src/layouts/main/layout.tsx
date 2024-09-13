'use client';

import Image from 'next/image';

import { useProgramContext } from '@/components/program';
import styles from './layout.module.css';
import { setPrimaryColorInStylesheet } from '@oolio-group/design-ui-react';
import ButtonHome from '@/components/Button/ButtonHome';
import { usePathname } from 'next/navigation';

// ----------------------------------------------------------------------

export type MainLayoutProps = {
  children: React.ReactNode;
  showProgramName?: boolean;
};

export default function MainLayout({
  children,
  showProgramName = true,
}: MainLayoutProps) {
  const { program, slug } = useProgramContext();
  if (typeof document !== 'undefined' && program.brandColor) {
    setPrimaryColorInStylesheet(program.brandColor);
  }

  const pathname = usePathname();

  const showNavigationButton = pathname !== `/${slug}`;

  return (
    <main className={styles.screen}>
      <div className={styles.header}>
        {showNavigationButton && <ButtonHome />}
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
        {showProgramName ? <h1>{program.name}</h1> : null}
      </div>
      <div className={styles.content}>{children}</div>
    </main>
  );
}
