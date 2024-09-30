'use client';

import { useMemo, useState } from 'react';
import Image from 'next/image';
import { showNotification } from '@oolio-group/design-ui-react';

import styles from './Wallets.module.css';

interface Props {
  orgId: string;
  memberId: string;
}

export const Wallets: React.FC<Props> = ({ orgId, memberId }) => {
  const [loading, setLoading] = useState(false);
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

  const addToAppleWallet = async () => {
    try {
      setLoading(true);
      const response = await fetch(`/api/${orgId}/${memberId}/apple-pass`);

      if (response.ok) {
        const blob = await response.blob();
        const urlObject = window.URL.createObjectURL(blob);
        // Create download link
        const link = document.createElement('a');
        link.href = urlObject;
        link.setAttribute('download', 'pass.pkpass');
        document.body.appendChild(link);
        link.click();
        link.parentNode?.removeChild(link);
        window.URL.revokeObjectURL(urlObject);
      } else {
        const errorData = await response.json();
        showNotification({
          message: errorData.message || 'Error',
          type: 'toast',
          style: 'negative',
        });
      }
    } catch (error) {
      showNotification({
        message: 'Error',
        type: 'toast',
        style: 'negative',
      });
    } finally {
      setLoading(false);
    }
  };

  return (
    <div className={styles.container}>
      {/* {deviceType === 'android' && (
        <button onClick={() => console.log('Add to Google Wallet')}>
          <Image
            src="/google-wallet.webp"
            alt="Add to Goggle Wallet"
            width={125}
            height={34}
          />
        </button>
      )} */}
      {deviceType === 'ios' && (
        <button onClick={addToAppleWallet} disabled={loading}>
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
