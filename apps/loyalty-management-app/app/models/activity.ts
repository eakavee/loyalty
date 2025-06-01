import { RewardRule } from './reward-rules';

export enum MemberActivityAction {
  ENROLLED = 'ENROLLED',
  DELISTED = 'DELISTED',
  ADJUSTED = 'ADJUSTED',
  EARNED_POINTS = 'EARNED_POINTS',
  REFUNDED_POINTS = 'REFUNDED_POINTS',
  REDEEMED_REWARDS = 'REDEEMED_REWARDS',
  REFUNDED_REWARDS = 'REFUNDED_REWARDS',
  UNLOCK_REWARD = 'UNLOCK_REWARD',
}

export type AppliedReward = {
  reward: RewardRule;
  appliedRewardQuantity: number;
};

export type RewardPayload = {
  appliedReward: AppliedReward;
};

export type BaseActivity = {
  id: string;
  action: MemberActivityAction;
  orgId: string;
  locationId: string;
  memberId: string;
  timestamp: number;
};

interface BalanceAdjustmentActivity extends BaseActivity {
  action: MemberActivityAction.ADJUSTED;
  balanceChange: number;
}

interface RewardActivity extends BaseActivity {
  action:
    | MemberActivityAction.REDEEMED_REWARDS
    | MemberActivityAction.REFUNDED_REWARDS
    | MemberActivityAction.UNLOCK_REWARD;
  balanceChange: number;
  payload: RewardPayload;
}

interface PointsActivity extends BaseActivity {
  action:
    | MemberActivityAction.EARNED_POINTS
    | MemberActivityAction.REFUNDED_POINTS;
  balanceChange: number;
}

interface CommonActivity extends BaseActivity {
  action: Exclude<
    MemberActivityAction,
    | MemberActivityAction.ADJUSTED
    | MemberActivityAction.REDEEMED_REWARDS
    | MemberActivityAction.EARNED_POINTS
    | MemberActivityAction.REFUNDED_POINTS
    | MemberActivityAction.REFUNDED_REWARDS
    | MemberActivityAction.UNLOCK_REWARD
  >;
}

export type Activity =
  | CommonActivity
  | RewardActivity
  | PointsActivity
  | BalanceAdjustmentActivity;
