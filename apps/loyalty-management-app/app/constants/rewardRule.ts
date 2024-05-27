import { RedemptionType, RewardType } from '~/models/reward-rules';

export const redemptionTypeMap: { [key in RewardType]: string } = {
  [RewardType.DISCOUNT_PRODUCT]: RedemptionType.PRODUCT,
  [RewardType.DISCOUNT_CATEGORY]: RedemptionType.CATEGORY,
  [RewardType.DISCOUNT_FREE_ITEM]: RedemptionType.FREE_ITEM,
  [RewardType.DISCOUNT_ENTIRE_SALE]: '',
};
