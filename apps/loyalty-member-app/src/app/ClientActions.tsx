'use client';

import { useRouter } from 'next/navigation';
import styles from './page.module.css';
import { ButtonText } from '@oolio-group/design-ui-react';

export const ClientActions = () => {
  const router = useRouter();
  return (
    <div className={styles.actions}>
      <ButtonText
        id="btn-enrol"
        height={50}
        label="Enrol"
        onClick={() => router.push('/enrol')}
      />
      <ButtonText
        id="btn-login"
        height={50}
        label="Login"
        buttonStyle="interface"
        onClick={() => router.push('/enrol')}
        containerStyles={styles.btnLogin}
      />
    </div>
  );
};
