export type { Order } from '@oolio-group/oom-types';

export type ErrorResponse = {
  status: string;
  message: string;
};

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
  pointsRequired: number;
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
  enabled: boolean;
  name: string;
  description?: string;
  singularTerm: string;
  pluralTerm: string;
};

export type EstimatedSnapshot = {
  pointsEarned: number;
  availableBalance: number;
  availableRewards: Array<RewardRule>;
};

export enum EnrollmentSource {
  POS = 'POS',
  MPOS = 'MPOS',
  KIOSK = 'Kiosk',
  CDS = 'CDS',
  ONLINE_STORE = 'Online Store',
  LOYALTY_APP = 'Loyalty App',
}
