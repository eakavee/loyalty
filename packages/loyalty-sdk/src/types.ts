export type { Order } from '@oolio-group/oom-types';

export type ErrorResponse = {
  status: string;
  message: string;
};

export enum RewardType {
  DISCOUNT_ENTIRE_SALE,
  DISCOUNT_PRODUCT,
  DISCOUNT_CATEGORY,
  FREE_ITEM,
}

export enum DiscountType {
  PERCENTAGE,
  AMOUNT,
}

export type DiscountAmount = {
  discountType: DiscountType;
  amount: number;
};

export type DiscountEntireSalePayload = {
  discountAmount: DiscountAmount;
};

export enum RewardItemType {
  PRODUCT,
  CATEGORY,
}

export type RewardItem = {
  refId: string;
  type: RewardItemType;
  discountAmount?: DiscountAmount;
};

export type ApplicableRewardItemsPayload = {
  applicableItems: Array<RewardItem>;
  discountAmount: DiscountAmount;
};

type GenericRewardRule<Types extends RewardType> = {
  id: string;
  name: string;
  rewardType: Types;
  locations: Array<string>;
  maximumDiscount?: number;
  pointsRequired: number;
  payload: Types extends RewardType.DISCOUNT_ENTIRE_SALE
    ? DiscountEntireSalePayload
    : ApplicableRewardItemsPayload;
};

export type RewardRule = GenericRewardRule<RewardType>;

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
  enabled: boolean;
  name: string;
  description?: string;
  singularTerm: string;
  pluralTerm: string;
};
