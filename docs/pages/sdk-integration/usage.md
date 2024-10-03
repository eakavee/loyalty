# Integration cheatsheet

## Program

### Get Loyalty Program

This gets the loyalty program for a given organization. The function below will return program of type Program.

```ts
const program = getLoyaltyProgram();
```

## Members

### Get Member by ID

Allows you to get member by id. This function below will return member of type Member.

```ts
const member = loyaltyApi.getMember(memberId: string);
```

### Get Member Balance by ID

```ts
const balance = loyaltyApi.getMemberBalance(memberId: string);
```

### Get Member Available Rewards

```ts
const availableRewards = loyaltyApi.getMemberAvailableRewards(
  memberId: string,
  locationId?: string,
);
```

### Enroll Member

```ts
const enrolledMember = loyaltyApi.enrollMember(memberId: string, enroll: boolean, sources?: EnrollmentSource)
```

### Get Member Activity

```ts
const activities = loyaltyApi.getMemberActivity(memberId: string, limit?: number, cursor?: string)
```

### Search Members

Allows you to perform search on members using their email, first name, last name, code, phone number. This function below will return a pageable type having type of Member.

```ts
const membersSearched = loyaltyApi.searchMembers(query: string, limit?: number, cursor?: string)
```

### Create Member

Allows you to create member. Ťhis function below will return member of type Member.

```ts
const createMember = loyaltyApi.createMember();
```

### Update Member

Allows you to update member using their member id. This function below will return member of type Member.

```ts
const updatedMember = loyaltyApi.updateMember(memberId: string, member: Partial<Member>)
```

### Send Reward Summary

This will trigger an email/sms that get's sent to the customer. **identifier** can either be an email or memberId.

```ts
loyaltyApi.sendRewardSummary(identifier: string)
```

## Earning Rules

### Get Earning Rules

Allows you to fetch all the earning rules for a organization. This function below will return a pageable type having type of EarningRules.

```ts
const earningRules = loyaltyApi.getEarningRules(limit?: number, cursor?: string)
```

## Point Processing

### Estimate Earning Points

Allows you to quickly check the estimated value of the balance changed after an order will be completed. It takes into account all the applicable earning rules and returns the calculated points on the order. This function below will return a type of EstimatedResult.

```ts
const estimateEarningPoints = loyaltyApi.estimateEarningPoints(memberId: string, order: Order)
```

### Estimate Redemptions

Allows you to quickly check the estimated value of the balance changed after an order will be completed. It takes into account the rewards applied in the order and returns the caculated points that will be redeemed on the order. This function below will return a type of EstimatedResult.

```ts
const estimateRedemptions = loyaltyApi.estimateRedemptions(memberId: string, order: Order)
```

### Estimate Snapshot

Allows you to quickly check the estimated value of points earned, available balance and available rewards if an order were to be completed. This is specially useful if you want to display the estimate snapshot in the UI or email receipts. This function below will return a type of EstimatedSnapshot.

```ts
const estimateSnapshot = loyaltyApi.estimateSnapshot(memberId: string, currentBalance: number, order: Order)
```
