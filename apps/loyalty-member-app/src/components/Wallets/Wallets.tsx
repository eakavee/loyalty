'use client';

import { useMemo } from 'react';
import Image from 'next/image';
import styles from './Wallets.module.css';

export const Wallets: React.FC = () => {
  const agent =
    typeof navigator !== 'undefined' ? navigator.userAgent.toLowerCase() : '';

  const deviceType = useMemo(() => {
    if (agent.includes('android')) {
      return 'android';
    } else if (/iphone|ipad|ipod/.test(agent)) {
      return 'ios';
    }
    return null;
  }, [agent]);

  if (!deviceType) {
    return <></>;
  }

  return (
    <div className={styles.container}>
      {deviceType === 'android' && (
        <button onClick={() => console.log('Add to Google Wallet')}>
          <Image
            src="/google-wallet.webp"
            alt="Add to Goggle Wallet"
            width={125}
            height={34}
          />
        </button>
      )}
      {deviceType === 'ios' && (
        <button onClick={() => console.log('Add to Apple Wallet')}>
          <Image
            src="/apple-wallet.webp"
            alt="Add to Apple Wallet"
            width={110}
            height={34}
          />
        </button>
      )}
    </div>
  );
};
