'use client';

import { useRef } from 'react';
import { RewardRow } from './RewardRow/RewardRow';
import { LoyaltyReward } from '@oolio-group/design-ui-react';
import styles from './RewardsList.module.css';

interface ClientRewardRowProps {
  title: string;
  subtitle?: string;
  description?: string;
  expiry?: number;
}

export function ClientSideRewardRow({
  title,
  subtitle,
  description,
  expiry,
}: ClientRewardRowProps) {
  const dialogRef = useRef<HTMLDialogElement>(null);

  const handleCloseDialog = () => {
    dialogRef.current && dialogRef.current.close();
  };

  return (
    <>
      <RewardRow
        title={title}
        subtitle={subtitle}
        onClick={() => dialogRef.current && dialogRef.current.showModal()}
        expiryDate={expiry}
      />
      {description && (
        <dialog
          ref={dialogRef}
          onClose={handleCloseDialog}
          className={styles.rewardDialog}
        >
          <LoyaltyReward
            id="reward-details-modal"
            button={{
              label: 'Dismiss',
              onClick: handleCloseDialog,
            }}
            name={title}
            description={description}
            expiresOn={expiry ? new Date(expiry) : undefined}
            containerStyles={styles.rewardDialogContent}
          />
        </dialog>
      )}
    </>
  );
}
