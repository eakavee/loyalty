# Oolio Loyalty

## Introduction

Oolio Loyalty is a streamlined service designed to help merchants effectively manage and enhance their customer relationships. It employs a simple balance-based approach to offer rewards to loyal customers.

## Architecture Overview

Oolio Loyalty is built as an extension of the Oolio Orders Management (OOM) service. It processes events generated during the main POS ordering cycle, which are then consumed and handled by the core Loyalty logic. The architecture is illustrated in the figure below:

![Overview](/images/architecture-overview.jpg)
[See Figma for details](https://www.figma.com/board/WyxsyX0iOcUdL68bUOuqlp/Loyalty-Architecture-Overview?node-id=0-1&t=H8iTd3bIcobHP2Ty-1)

At a high level, the system consists of two integrated services that collectively handle all loyalty-related procedures and logic. Below is a breakdown of each service's responsibilities:

### Loyalty-event-handler (1)

This service processes all events emitted by OOM. Currently, it is configured to listen exclusively to the `order.complete` event type, which is triggered after an order is completed and paid for.

All orders, regardless of their integration with Loyalty, are delivered to `loyalty-event-handler`. The service identifies loyalty-integrated orders based on the `loyalty` section of the payload:

```ts
{ // webhook event payload
  type: "order.complete",
  location_id: "location-ABC",
  timestamp: 1745471739189,
  data: {
    id: "order-123",
    // ... other order properties
    loyalty: {
      memberId: "member-1", // indicates the order is integrated with Loyalty
      redeemedRewards: []
    }
  }
}
```

If a loyalty-integrated order is detected, the event is forwarded to the main `loyalty-management-service` for processing. This filtering mechanism reduces irrelevant traffic, preventing unnecessary load on the main API and improving the overall performance and scalability of the loyalty system.

_Since this service primarily handles serialization and deserialization, it is lightweight and is not expected to require significant maintenance._

### Loyalty-management-service (2)

This service contains the core business logic and is currently implemented as a monolith. At its heart is the core event listener, which handles the following responsibilities:

- **Point Allocation**: Based on the earning rules configured by the merchant in their back office, customers earn points for each transaction. The system iterates through these rules to allocate points accordingly.
- **Point Redemption**: During a transaction, customers can redeem accumulated points for rewards. The system deducts the redeemed points based on the reward configuration in the merchant's back office.
- **Digital Wallet Updates**: Customers can access their current balance and other information via the `loyalty-member-app`. They can also download digital passes (iOS/Android). After a transaction, the downloaded pass is updated by integrating with Apple and Google to ensure the latest data is reflected on the user's device.
- **Notifications**: Customers are notified when they unlock new redeemable rewards. This is achieved by sending a request to Novu to trigger an email notification.
- **Data Lake Uploads**: All transactions, including earning, unlocking, and redeeming activities, are acknowledged and uploaded to an S3 bucket as JSON files. These files are stored in the loyalty data lake for analytics and reporting purposes. Since this is a resource-intensive operation, it is handled by an asynchronous worker to ensure non-blocking, isolated, and retryable processing, thereby maintaining the performance of the webhook endpoint. (See [Async Task Broker](#async-task-broker))

#### Async Task Broker

As mentioned earlier, the async task broker is designed to handle resource-intensive workloads in isolation, ensuring they do not impact the performance or response time of critical system components. In case of failures, retry attempts are made to maintain system integrity.
Currently, the worker processes operate as part of the main `loyalty-management-service`, functioning as a long-running host.

This mechanism has been applied to recent features such as Birthday Rewards and Data Lake uploads. While additional features could benefit from this approach, further implementation is planned as part of future enhancements.

## References

Useful resources for understanding feature design, implementation, and other relevant information:

- Async Task Broker: [Problem statement](/problem-statements/async-task-broker)
- Digital Wallets: [Apple](/specs/digital-wallets/apple) and [Google](/specs/digital-wallets/google)
- [Birthday Reward](/specs/LOY369-birthday-rewards)
- [Loyalty Insights](/specs/loyalty-insights)
- [Tech Debt Board](https://oolio.atlassian.net/browse/LOY-492)
