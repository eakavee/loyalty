import { useEffect, useState } from 'react';
import Image from 'next/image';
import styles from './Wallets.module.css';

export const Wallets: React.FC = () => {
  const [deviceType, setDeviceType] = useState<'android' | 'ios' | null>(null);

  useEffect(() => {
    const userAgent = navigator.userAgent.toLowerCase();

    if (userAgent.includes('android')) {
      setDeviceType('android');
    } else if (/iphone|ipad|ipod/.test(userAgent)) {
      setDeviceType('ios');
    } else {
      setDeviceType(null);
    }
  }, []);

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
