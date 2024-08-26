'use client';

import { ReactNode } from 'react';
import styles from './layout.module.css';
import {
  NavigationBar,
  setPrimaryColorInStylesheet,
} from '@oolio-group/design-ui-react';
import type { LoyaltyProgram } from '@oolio-group/loyalty-sdk';
import { useRouter } from 'next/navigation';

export interface NavigationAction {
  id: string;
  icon: string;
  path: string;
}

interface Props {
  children: ReactNode;
  program: LoyaltyProgram;
  title: string;
  backAction?: NavigationAction;
  forwardAction?: NavigationAction;
}

export default function HomeLayout({
  children,
  program,
  title,
  backAction,
  forwardAction,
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
          actionLeft={
            backAction
              ? {
                  id: backAction.id,
                  icon: backAction.icon,
                  action: () => router.push(backAction.path),
                }
              : undefined
          }
          actionRight={
            forwardAction
              ? {
                  id: forwardAction.id,
                  icon: forwardAction.icon,
                  action: () => router.push(forwardAction.path),
                }
              : undefined
          }
        />
      </div>
      <div className={styles.content}>{children}</div>
    </main>
  );
}
