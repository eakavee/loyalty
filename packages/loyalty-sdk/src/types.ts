export type { Order } from '@oolio-group/oom-types';

export interface Pageable<T> {
  nextCursor: string;
  limit: number;
  items: Array<T>;
}

export type ErrorResponse = {
  status: string;
  message: string;
  code?: string;
  data?: unknown;
};

export interface DateRange {
  startDate?: number;
  endDate?: number;
}

export type Member = {
  id: string;
  firstName: string;
  lastName: string;
  dob?: number;
  email: string;
  phone: string;
  preferredAddress?: Address;
  code: string;
  enrolledThrough: EnrollmentSource;
  enrolledAt: number;
  status: string;
  balance?: MemberBalance;
  createdAt: number;
  updatedAt: number;
  externalId?: string;
  enrolled: boolean;
  preferences?: Preferences;
  groupIds?: string[];
};

export type Address = {
  line1: string;
  line2: string;
  city: string;
  state: string;
  suburb: string;
  postalCode: string;
  country: string;
  isoCountryCode: string;
  extraAddressInfo: string;
};

export type Preferences = {
  marketingEmails?: boolean;
};

export enum RewardType {
  DISCOUNT_ENTIRE_SALE = 'DISCOUNT_ENTIRE_SALE',
  DISCOUNT_PRODUCT = 'DISCOUNT_PRODUCT',
  DISCOUNT_CATEGORY = 'DISCOUNT_CATEGORY',
  FREE_ITEM = 'FREE_ITEM',
}

export enum DiscountType {
  PERCENTAGE = 'PERCENTAGE',
  FLAT = 'FLAT',
}

export type DiscountAmount = {
  type: DiscountType;
  amount: number;
};

export type DiscountEntireSalePayload = {
  discountAmount: DiscountAmount;
};

export enum RewardItemType {
  PRODUCT = 'PRODUCT',
  CATEGORY = 'CATEGORY',
}

export enum EventType {
  SIGN_UP = 'SIGN_UP',
  BIRTHDAY = 'BIRTHDAY',
  NONE = 'NONE',
}

export type RewardItem = {
  refId: string;
  type: RewardItemType;
  discountAmount?: DiscountAmount;
};

export type ApplicableItemsPayload = {
  applicableItems: Array<RewardItem>;
  discountAmount: DiscountAmount;
};

interface BaseRewardRule {
  id: string;
  name: string;
  rewardType: RewardType;
  locations: Array<string>;
  maximumDiscount?: number;
  pointsRequired?: number;
  description: string;
  isActive: boolean;
  eventType: EventType;
  maxRedemptionPerOrder?: number;
  minimumSpend?: number;
  expiry?: DateRange;
  salesChannel?: Array<string>;
}

interface DiscountEntireSaleRule extends BaseRewardRule {
  rewardType: RewardType.DISCOUNT_ENTIRE_SALE;
  payload: DiscountEntireSalePayload;
}

interface ApplicableItemsRule extends BaseRewardRule {
  rewardType:
    | RewardType.DISCOUNT_CATEGORY
    | RewardType.DISCOUNT_PRODUCT
    | RewardType.FREE_ITEM;
  payload: ApplicableItemsPayload;
}

export type RewardRule = DiscountEntireSaleRule | ApplicableItemsRule;

export type MemberBalance = {
  availableBalance: number;
  lifeTimeBalance: number;
};

export type EstimatedResult = {
  balanceChange: number;
};

export type AvailableRewards = {
  availableBalance: number;
  availableRewards: Array<RewardRule>;
};

export type LoyaltyProgram = {
  orgId: string;
  enabled: boolean;
  name: string;
  description?: string;
  pageSlug?: string;
  logo?: string;
  singularTerm: string;
  pluralTerm: string;
  brandColor?: string;
};

export type EstimatedSnapshot = {
  pointsEarned: number;
  availableBalance: number;
  availableRewards: Array<RewardRule>;
};

export enum EnrollmentSource {
  BACK_OFFICE = 'BACK_OFFICE',
  POS = 'POS',
  MPOS = 'MPOS',
  KIOSK = 'Kiosk',
  CDS = 'CDS',
  ONLINE_STORE = 'Online Store',
  LOYALTY_APP = 'Loyalty App',
}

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

export enum EarnBy {
  AMOUNT_SPENT = 'AMOUNT_SPENT',
  PRODUCT_PURCHASE = 'PRODUCT_PURCHASE',
  CATEGORY_PURCHASE = 'CATEGORY_PURCHASE',
}

interface BaseEarningRule {
  id: string;
  name: string;
  pointsEarned?: number;
  locations: string[];
}

export type AmountSpentPayload = {
  amountSpent: number;
  includeTaxInAmountSpent: boolean;
};

type EarnableItem = {
  refId: string;
  type: RewardItemType;
  pointsEarned?: number;
};

export type ApplicableItemsEarningRulePayload = {
  applicableItems: Array<EarnableItem>;
};

interface AmountSpentEarningRule extends BaseEarningRule {
  earnBy: EarnBy.AMOUNT_SPENT;
  payload: AmountSpentPayload;
}

interface ApplicableItemsEarningRule extends BaseEarningRule {
  earnBy: EarnBy.PRODUCT_PURCHASE | EarnBy.CATEGORY_PURCHASE;
  payload: ApplicableItemsEarningRulePayload;
}

export type EarningRule = AmountSpentEarningRule | ApplicableItemsEarningRule;

export type Group = {
  id: string;
  name: string;
  description?: string;
  createdAt: number;
  updatedAt: number;
};
