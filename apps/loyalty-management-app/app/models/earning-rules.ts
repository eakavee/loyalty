import { BaseModel } from './base';
import { Pageable } from './common';

export enum EarnBy {
  AMOUNT_SPENT = 'AMOUNT_SPENT',
  PRODUCT_PURCHASE = 'PRODUCT_PURCHASE',
  CATEGORY_PURCHASE = 'CATEGORY_PURCHASE',
}

export enum PurchaseType {
  PRODUCT = 'PRODUCT',
  CATEGORY = 'CATEGORY',
}

export type AmountSpentPayload = {
  amountSpent: number;
  includeTaxInAmountSpent: boolean;
};

export type EarnableItem = {
  refId: string;
  type: PurchaseType;
  pointsEarned: number;
};

export type ApplicableItem = {
  applicableItems: EarnableItem[];
};

export type EarningRule = BaseModel & {
  name: string;
  earnBy: EarnBy;
  pointsEarned?: number;
  locations: Array<string>;
  payload: AmountSpentPayload | ApplicableItem;
};

export type EarningRules = Pageable<EarningRule>;
