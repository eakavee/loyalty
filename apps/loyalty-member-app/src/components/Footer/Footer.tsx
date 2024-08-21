'use client';

import { Attribution } from '@oolio-group/design-ui-react';
import styles from './Footer.module.css';

export const Footer: React.FC = () => {
  return (
    <div className={styles.container}>
      <Attribution />
      <a
        target="_blank"
        href="https://www.oolio.com/legal/oolio-platform/privacy-policy"
      >
        Privacy Policy
      </a>
    </div>
  );
};
