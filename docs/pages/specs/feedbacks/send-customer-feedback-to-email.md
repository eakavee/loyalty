## Feedback Customer Notification

### Requirements

Once feedback collection is enabled, the system will send a standalone email titled "Share Your Experience" 15 minutes after the order is marked as fulfilled. (Research indicates that other tools usually send it within 30 minutes, but a shorter time is considered better.)

The purpose of this document is to illustrate the flow of sending feedback to customers through email.

**Target POSes:** This applies to all POS branches using OOM, including OOLIO and BEPOZ, as long as they have enabled feedback for that location in the feedback settings.

## Approach

We will introduce a webhook in the feedback service that receives order notifications when an order is completed. The webhook will be subscribed to in the Svix application.

**New API Endpoint:** `https://feedback.oolio.dev/api/v0/management/webhooks/order/notification`

**Event Listener:** `order.complete` in Svix

### Logic inside `order/notification`

1. **Step 1:** Check if the location of the order has feedback enabled.
2. **Step 2:** Get order information from OOM
3. **Step 3:** Checking the customer inside of order is a valid which has email.
4. **Step 4:** Construct template with given UI and send the email to the customer.

### Discussion: Implementing a 15-Minute Delay

To implement a 15-minute delay before sending the feedback email to the customer, we can consider the following approaches:

1. **Cron Job Approach:**

- Use a cron job that runs every minute to check the queue list for any pending feedback emails that need to be sent.

2. **Scheduled Task with Redis Queue:**

- Use a scheduled task along with a Redis queue to handle the delay. The task will schedule the email to be sent 15 minutes after the request is received.
