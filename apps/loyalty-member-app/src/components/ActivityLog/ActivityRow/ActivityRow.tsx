'use client';

import { useCallback } from 'react';
import dayjs from 'dayjs';
import {
  Activity,
  LoyaltyProgram,
  MemberActivityAction,
} from '@oolio-group/loyalty-sdk';

import styles from './ActivityRow.module.css';
import { formatPoints, getProgramUnit } from '@/lib/program';

interface Props {
  activity: Activity;
  program: LoyaltyProgram;
}

export const ActivityRow: React.FC<Props> = ({ activity, program }) => {
  const activityActionMap: Partial<
    Record<keyof typeof MemberActivityAction, string>
  > = {
    [MemberActivityAction.EARNED_POINTS]: 'Earned points',
    [MemberActivityAction.REDEEMED_REWARDS]: 'Redeemed Reward',
    [MemberActivityAction.ENROLLED]: 'Enrolled',
    [MemberActivityAction.DELISTED]: 'De-listed',
    [MemberActivityAction.ADJUSTED]: 'Adjustment',
    [MemberActivityAction.REFUNDED_POINTS]: 'Refunded points',
    [MemberActivityAction.REFUNDED_REWARDS]: 'Refunded reward',
    [MemberActivityAction.UNLOCK_REWARD]: 'Unlocked Reward',
  };

  const formatActivityDetail = useCallback(
    (activity: Activity) => {
      switch (activity.action) {
        case MemberActivityAction.ADJUSTED:
        case MemberActivityAction.EARNED_POINTS:
        case MemberActivityAction.REFUNDED_POINTS:
          return (
            formatPoints(activity.balanceChange) +
            ' ' +
            getProgramUnit(activity.balanceChange!, program)
          );
        case MemberActivityAction.REDEEMED_REWARDS:
        case MemberActivityAction.UNLOCK_REWARD:
          return activity.payload.appliedReward.reward.name;
      }
    },
    [program],
  );

  return (
    <div className={styles.container}>
      <p>
        {activityActionMap[activity.action] || activity.action}
        <span>{formatActivityDetail(activity)}</span>
      </p>
      <p>
        <span>{dayjs(activity.timestamp).format('DD MMM YYYY, HH:mm')}</span>
      </p>
    </div>
  );
};
