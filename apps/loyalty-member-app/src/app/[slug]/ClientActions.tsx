'use client';

import { useRouter } from 'next/navigation';
import { ButtonText } from '@oolio-group/design-ui-react';

import { useProgramContext } from '@/components/program';
import styles from './page.module.css';
import { getButtonTextStyles } from '../../../utils/color';
// ----------------------------------------------------------------------

export const ClientActions = () => {
  const router = useRouter();
  const { program, slug } = useProgramContext();

  return (
    <div className={styles.actions}>
      <ButtonText
        id="btn-enrol"
        height={50}
        label="Enrol Now"
        onClick={() => router.push(`${slug}/enrol`)}
        containerStyles={getButtonTextStyles(program?.brandColor)}
      />
      <ButtonText
        id="btn-summary"
        height={50}
        label="View Rewards Summary"
        buttonStyle="interface"
        onClick={() => router.push(`${slug}/view-summary`)}
        containerStyles={styles.btnHome}
      />
    </div>
  );
};
