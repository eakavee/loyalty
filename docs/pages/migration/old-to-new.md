# Migrate Till POS customers to Loyalty

We have created migration script for migration old customers to the new customers source. You can view the script (here)[https://github.com/oolio-group/loyalty/tree/main/common/scripts/migrateCustomerToLoyalty]

## Script to migrate customers to loyalty db

1. Export relevant environment variables (example for `development`):

```bash
  export AWS_PROFILE="till-x-dev"
  export AWS_REGION="ap-south-1"
  export DYNAMODB_TABLE_NAME="till-x-test-in"
```

2. Update the variables in `workers/src/scripts/migrateCustomersToLoyaltyDatabase/dataConnector.ts`

```bash
// BO dynamo variable
  export const BO_DB_NAME = 'till-x-test-in';
  export const BO_AWS_REGION = 'ap-southeast-1';
// Loyalty dynamo variable
  export const LOY_DB_NAME = 'oolio-loyalty-dev';
  export const LOY_AWS_REGION = 'ap-southeast-2';
```

and in ORG_IDS inside `workers/src/scripts/migrateCustomersToLoyaltyDatabase/getEntries.ts` to be filled only when we want to perform the operation on selected orgs, else it can be left as an empty []

3. Run locally:

> Can be run directly using `ts-node`.

```bash
npx ts-node common/scripts/migrateCustomerToLoyalty/getEntries.ts
```

The above script get's the customers and stores the mapped customer data in accordance to loyalty member and balance as JSON files.

```bash
npx ts-node workers/src/scripts/migrateCustomersToLoyaltyDatabase/createEntries.ts
```

The above scripts takes the data from the JSON files and creates entires in loyalty database.
