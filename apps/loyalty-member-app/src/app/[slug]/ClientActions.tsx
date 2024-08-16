'use client';

import { useRouter } from 'next/navigation';
import { ButtonText } from '@oolio-group/design-ui-react';

import { useProgramContext } from '@/components/program';
import styles from './page.module.css';
// ----------------------------------------------------------------------

export const ClientActions = () => {
  const router = useRouter();
  const { slug } = useProgramContext();

  return (
    <div className={styles.actions}>
      <ButtonText
        id="btn-enrol"
        height={50}
        label="Enrol Now"
        onClick={() => router.push(`${slug}/enrol`)}
      />
    </div>
  );
};
