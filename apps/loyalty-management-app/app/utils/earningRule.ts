import {
  EarnBy,
  EarningRule,
  AmountSpentPayload,
  ApplicableItem,
} from '~/models/earning-rules';
import { Product } from '~/models/products';

export const generateEarningRuleDescription = (
  earningRule: EarningRule,
  products?: Product[],
) => {
  let payload: AmountSpentPayload | ApplicableItem;
  let names: string[] = [];
  switch (earningRule.earnBy) {
    case EarnBy.AMOUNT_SPENT:
      payload = earningRule.payload as AmountSpentPayload;
      return `${earningRule.pointsEarned} points for $${payload.amountSpent}`;
    case EarnBy.PRODUCT_PURCHASE:
      payload = earningRule.payload as ApplicableItem;
      names = payload.applicableItems
        .map(item => {
          const matchingProduct = products?.find(
            product => product.posId === item.refId,
          );
          return matchingProduct ? matchingProduct.name : null;
        })
        .filter((name): name is string => typeof name === 'string');

      return `Earn ${earningRule.pointsEarned || ''} points on ${names.join(
        ', ',
      )} purchase`;
  }
};
