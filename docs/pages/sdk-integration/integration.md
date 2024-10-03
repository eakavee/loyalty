# Integration

## End To End Integration

Before we begin, we your applicable uses the old loyalty and you are trying to integrate new one with it, there are some important things to keep in mind. We are slowly rolling out loyalty, and we maintain a posthog flag. So you will have to use the flag `OolioLoyalty` to decide which loyalty information do you want to use and display.

To integrate end-to-end integration for loyalty there are a couple of tools we will be using from our Loyalty SDK. So the first thing we will want is to get the program details for a given organization. This is very important because this allows us to about the organization's program details. This is specially needed because we want to know if the organization has loyalty enabled or not. We can get the program details by using [Get Loyalty Program](/sdk-integration/usage#get-loyalty-program).

To get the all the members for a given organization we can use [Search Member](/sdk-integration/usage#search-members). If we do not pass the function anything it will return all the members in a pageable model. But this also unables to use server-side pagination, perform search operations and get customers by using limits. Loyalty SDK also allows you to [Create New Member](/sdk-integration/usage#search-members) and [Update Members](/sdk-integration/usage#search-members).

> When creating members there are some validations that we perform that you need to keep in mind, Either one of the fields is required: First Name, Last Name, Phone or Email

To add the ability to enrol existing customer we make use of [Enrol Member](/sdk-integration/usage#enroll-member). To get a member by their ID you can make use of [Get Member By ID](/sdk-integration/usage#get-member-by-id-1) and you can also get [Member Balance By ID](/sdk-integration/usage#get-member-balance-by-id). To display member's available reward
s based on their̉ balance you can make use of [Get Member Available Rewards](/sdk-integration/usage#get-member-available-rewards). This is specially useful if you want to show the member their redeemable rewards or the available rewards they have after the order is completed. But you will have to handle the cart update logic in the UI.

> One thing to note when redeeming rewards for products with variants. Just like OOM we do not want to treat the variant's of a product as separate entities. For example, Coffee has three variations: Small, Medium and Large. They all will fall under same earning/reward rule. This is different from old loyalty.

## Integration with OOM:

Wherever the order is published to OOM, the way it's been pushed determines how we receive the order-paid event. You don't need to separately handle the logic for earning, redeeming and point balance updation. We have event handlers that listen to `order.completed` event and performs the required business logic.

We expect that when pushing the order to OOM, the order object should have a key named `loyalty`. This is a code block from `@oolio-group/integrations` that adds the loyalty key-value to the existing order object.

```ts
export function mapLoyalty(order: Order) {
  if (!order.customer || !order.customer.loyaltyMember) {
    return undefined;
  }

  const orderRewards =
    order.adjustments?.filter(
      adj => adj.adjustmentType === AdjustmentType.REWARD,
    ) || [];
  const orderItemRewards = order.orderItems
    .map(
      item =>
        item.adjustments?.filter(
          adj => adj.adjustmentType === AdjustmentType.REWARD,
        ) || [],
    )
    .flat();

  const allRedemptions = orderRewards.concat(orderItemRewards).map(reward => ({
    rewardId: reward.id,
    quantity: reward.itemQuantity || reward.quantity,
  }));

  return {
    loyalty: {
      memberId: order.customer.id,
      redeemedRewards: allRedemptions,
    },
  };
}
```

## Workflow Diagram

![Integration with OOM](/images/workflow.png)

So all that needs to be done is show the correct data in the front end using the correct set of functions from Loyalty SDK.
