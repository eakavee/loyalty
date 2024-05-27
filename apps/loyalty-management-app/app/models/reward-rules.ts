import { BaseModel } from './base';
import { Pageable } from './common';

export enum RewardType {
  DISCOUNT_ENTIRE_SALE = 'DISCOUNT_ENTIRE_SALE',
  DISCOUNT_FREE_ITEM = 'FREE_ITEM',
  DISCOUNT_PRODUCT = 'DISCOUNT_PRODUCT',
  DISCOUNT_CATEGORY = 'DISCOUNT_CATEGORY',
}

export enum RedemptionType {
  PRODUCT = 'PRODUCT',
  CATEGORY = 'CATEGORY',
  FREE_ITEM = 'FREE_ITEM',
}

export enum AmountType {
  PERCENTAGE = 'PERCENTAGE',
  AMOUNT = 'AMOUNT',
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
};

export type RewardRules = Pageable<RewardRule>;
