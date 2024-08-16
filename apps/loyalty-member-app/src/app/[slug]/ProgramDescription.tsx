'use client';

import { useProgramContext } from '@/components/program';
import styles from './page.module.css';
// ----------------------------------------------------------------------

export const ProgramDescription = () => {
  const { program } = useProgramContext();
  return (
    <div className={styles.desc}>
      <h2>{program?.description}</h2>
    </div>
  );
};
