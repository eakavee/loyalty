'use client';

import { Empty, LoadingIndicator } from '@oolio-group/design-ui-react';
import { AvailableRewards, LoyaltyProgram } from '@oolio-group/loyalty-sdk';

import styles from './RewardsList.module.css';
import { RewardRow } from './RewardRow/RewardRow';
import { getProgramUnit } from '@/lib/program';

interface Props {
  rewards: AvailableRewards | undefined;
  program: LoyaltyProgram;
  loading?: boolean;
  error?: boolean;
}

export const RewardsList: React.FC<Props> = ({
  program,
  rewards,
  loading,
  error,
}) => {
  return (
    <div className={styles.container}>
      <div className={styles.loading}>
        <LoadingIndicator loading={loading} />
      </div>
      {rewards && rewards.availableRewards?.length > 0
        ? rewards.availableRewards.map(reward => {
            return (
              <RewardRow
                key={reward.id}
                title={reward.name}
                subtitle={`${reward.pointsRequired} ${getProgramUnit(
                  reward.pointsRequired,
                  program,
                )}`}
                // onClick={() => handlePress(reward.id)}
              />
            );
          })
        : !loading && (
            <Empty
              label={
                error
                  ? 'An error occurred while fetching your rewards. Try again later.'
                  : 'No rewards available at this time.'
              }
            />
          )}
    </div>
  );
};
