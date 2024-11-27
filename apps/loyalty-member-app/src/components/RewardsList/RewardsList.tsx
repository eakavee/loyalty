import { Empty } from '@oolio-group/design-ui-react';
import { LoyaltyProgram } from '@oolio-group/loyalty-sdk';

import { getMemberRewards } from '@/actions/reward';
import styles from './RewardsList.module.css';
import { RewardRow } from './RewardRow/RewardRow';
import { getProgramUnit } from '@/lib/program';

interface Props {
  program: LoyaltyProgram;
  memberId: string;
}

export const RewardsList: React.FC<Props> = async ({ program, memberId }) => {
  const rewards = await getMemberRewards(program.orgId, memberId);

  return (
    <div className={styles.container}>
      {rewards && rewards.availableRewards?.length > 0 ? (
        rewards.availableRewards.map(reward => {
          return (
            <RewardRow
              key={reward.id}
              title={reward.name}
              subtitle={
                reward.pointsRequired != undefined
                  ? `${reward.pointsRequired} ${getProgramUnit(
                      reward.pointsRequired,
                      program,
                    )}`
                  : undefined
              }
              expiryDate={reward?.expiry?.endDate}
            />
          );
        })
      ) : (
        <Empty
          label={
            rewards
              ? 'No rewards available at this time.'
              : 'An error occurred while fetching your rewards. Try again later.'
          }
        />
      )}
    </div>
  );
};
