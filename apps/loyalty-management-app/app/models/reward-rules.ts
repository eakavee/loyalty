import { BaseModel } from './base';
import { ExpiryOption, Pageable } from './common';

export enum RewardType {
  DISCOUNT_ENTIRE_SALE = 'DISCOUNT_ENTIRE_SALE',
  DISCOUNT_FREE_ITEM = 'FREE_ITEM',
  DISCOUNT_PRODUCT = 'DISCOUNT_PRODUCT',
  DISCOUNT_CATEGORY = 'DISCOUNT_CATEGORY',
}

export enum EventType {
  SIGN_UP = 'SIGN_UP',
  BIRTHDAY = 'BIRTHDAY',
  NONE = 'NONE',
}

export enum RedemptionType {
  PRODUCT = 'PRODUCT',
  CATEGORY = 'CATEGORY',
  FREE_ITEM = 'FREE_ITEM',
}

export enum AmountType {
  PERCENTAGE = 'PERCENTAGE',
  FLAT = 'FLAT',
  ENTIRE_SALE = 'ENTIRE_SALE',
}

export type DiscountAmount = {
  type: AmountType;
  amount: number;
};

export type DiscountEntireSalePayload = {
  discountAmount: DiscountAmount;
};

export type RedeemableItem = {
  refId: string;
  type: RedemptionType;
};

export type ApplicableItemPayload = {
  applicableItems: Array<RedeemableItem>;
  discountAmount: DiscountAmount;
};

export type RewardRule = BaseModel & {
  name: string;
  rewardType: RewardType;
  locations: Array<string>;
  pointsRequired: number;
  maximumDiscount: number;
  payload: DiscountEntireSalePayload | ApplicableItemPayload;
  description?: string;
  eventType: string;
  isActive: boolean;
  maxRedemptionPerOrder?: number;
  minimumSpend?: number;
  expiry?: ExpiryOption;
};

export type RewardRuleList = {
  availableRewards: RewardRule[];
  availableBalance: number;
};

export type RewardRules = Pageable<RewardRule>;
