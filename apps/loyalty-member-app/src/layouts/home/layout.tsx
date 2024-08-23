'use client';

import { ReactNode } from 'react';
import styles from './layout.module.css';
import {
  NavigationBar,
  setPrimaryColorInStylesheet,
} from '@oolio-group/design-ui-react';
import type { LoyaltyProgram, Member } from '@oolio-group/loyalty-sdk';
import { useRouter } from 'next/navigation';
import { paths } from '@/routes/paths';

interface Props {
  children: ReactNode;
  program: LoyaltyProgram;
  member: Member;
  title: string;
}

export default function HomeLayout({
  children,
  program,
  member,
  title,
}: Props) {
  if (program?.brandColor && typeof document !== 'undefined') {
    setPrimaryColorInStylesheet(program.brandColor);
  }
  const router = useRouter();

  return (
    <main className={styles.screen}>
      <div className={styles.navigation}>
        <NavigationBar
          title={title}
          bgColor={program?.brandColor ? program.brandColor : '#673AB6'}
          actionLeft={{
            id: 'btn-logout',
            icon: 'lock-alt',
            action: () => router.push(paths.home(program.pageSlug!)),
          }}
          actionRight={{
            id: 'btn-profile',
            icon: 'user-circle',
            action: () =>
              router.push(paths.profile(program.pageSlug!, member.id)),
          }}
        />
      </div>
      <div className={styles.content}>{children}</div>
    </main>
  );
}
