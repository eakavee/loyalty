# Loyalty Insights

## Overview

This document outlines the functionality and data structure for the reward transaction system. The system focuses on storing transactional data while providing comprehensive filtering and reporting capabilities.

## Data Collection

For Snowflake implementation approach, I would suggest creating a new service layer specifically for data warehousing operations. This service would abstract away the Data-specific logic and could be called asynchronously to avoid adding latency to your main request path.

The data storage could run in parallel with your point processing operations. We might want to implement a approach with reliable retry mechanisms using NATS.

We will be leveraging NATS because:

- Decouples the event handling from data persistence
- Provides natural retry capabilities
- Can add multiple consumers if needed
- Allows for event replay if needed
- Reduces direct system coupling

Here's how we could structure it:

`Events Handler -> NATS Publisher -> NATS Subscriber -> S3 bucket -> Snowflake Pipe`

![flow-dragram-for-workflow](/images/data-lake-pipeline.png)

## Introduction to Loyalty Rewards Data Flow

The Loyalty Rewards Data Flow outlines a streamlined process for ingesting, transforming, and loading loyalty rewards data into Snowflake for backend analysis and reporting. This process ensures that raw JSON data is systematically captured, processed, and prepared for querying by analytics tools such as Cube.js or other backend systems.

### Workflow Overview

- Source raw data is currently storing in AWS S3 Bucket [`oolio-loyalty-data-lake-test`](https://ap-southeast-2.console.aws.amazon.com/s3/buckets/oolio-loyalty-data-lake-test?region=ap-southeast-2&bucketType=general&tab=objects) includes rewards and orders raw data separately.
- use S3 snowflake intergration to automate data pipeline
  ![s3_snowflake intergration](/images/loyalty-snowpipe.png)
  The provided SQL scripts define the structure of two tables, two stages, two pipes and four Materialised View within the `ZHEN_DB.PUBLIC` schema in Snowflake.
  **Table**: `LOYALTY_TXS_RAW` `REWARDS_RAW`
  **Stage**: `STAGE_S3_LOYALTY_TXS_RAW` `STAGE_S3_REWARDS_RAW`
  **Pipe**: `PIPE_S3_LOYALTY_TXS_RAW` `PIPE_S3_REWARDS_RAW`
  **Materialized Views**: `MAT_VIEW_LOYALTY_TXS` `MAT_VIEW_REDEMPTIONS` `MAT_VIEW_REWARDS` `MAT_VIEW_REWARDS_UNLOCKED`

Below is an overview of each snowflake component, including its purpose and the significance of its columns to server the base query for `loyalty rewards report`.

#### `LOYALTY_TXS_RAW`

This table stores raw order data. The data is stored in the `SCR` column in JSON format (VARIANT), along with a timestamp of the import.

```sql
create or replace TABLE ZHEN_DB.PUBLIC.LOYALTY_TXS_RAW (
	SCR VARIANT,
	IMPORT_DATE_TIME TIMESTAMP_TZ(9) DEFAULT CURRENT_TIMESTAMP()
);
```

#### `REWARDS_RAW`

This table stores raw reward data. The data is stored in the `SCR` column in JSON format (VARIANT), along with a timestamp of the import.

```
create or replace TABLE ZHEN_DB.PUBLIC.REWARDS_RAW (
	SCR VARIANT,
	IMPORT_DATE_TIME TIMESTAMP_TZ(9) DEFAULT CURRENT_TIMESTAMP()
);
```

#### `STAGE_S3_LOYALTY_TXS_RAW`

This stage is used to store raw transaction data from an S3 bucket. It connects to the `oolio-loyalty-data-lake-test` storage integration and uses a JSON file format. The data from this stage will be ingested into the `LOYALTY_TXS_RAW` table.

```sql
CREATE or replace STAGE stage_s3_loyalty_txs_raw
STORAGE_INTEGRATION = oolio_loyalty_storage_test
URL = 's3://oolio-loyalty-data-lake-test/raw_transactions/'
FILE_FORMAT = (TYPE = JSON)
COMMENT = 'Stage for loading raw transaction data from S3';
```

#### `STAGE_S3_REWARDS_RAW`

This stage is used to store raw rewards data from an S3 bucket. It also connects to the `oolio-loyalty-data-lake-test` storage integration, with a JSON file format. The data from this stage will be ingested into the `REWARDS_RAW` table.

```sql
CREATE or replace STAGE stage_s3_rewards_raw
STORAGE_INTEGRATION = oolio_loyalty_storage_test
URL = 's3://oolio-loyalty-data-lake-test/rewards/'
FILE_FORMAT = (TYPE = JSON)
COMMENT = 'Stage for loading raw rewards data from S3';
```

#### `PIPE_S3_LOYALTY_TXS_RAW`

This pipe automatically ingests raw order data from the `stage_s3_loyalty_txs_raw` stage into the `LOYALTY_TXS_RAW` table. The pipe is set to auto-ingest, meaning it will continuously copy data from the stage as new files are added. Each record in the `SCR` column is a JSON file, and a timestamp is inserted to track when the data was imported.

```sql
create or replace pipe ZHEN_DB.PUBLIC.PIPE_S3_LOYALTY_TXS_RAW auto_ingest=true as COPY INTO loyalty_txs_raw (SCR, IMPORT_DATE_TIME)
FROM (
    SELECT
        $1,
        CURRENT_TIMESTAMP
    FROM @stage_s3_loyalty_txs_raw
)
FILE_FORMAT = (TYPE = JSON);
```

This pipe automatically ingests raw rewards data from the `stage_s3_rewards_raw` stage into the `REWARDS_RAW` table. It is set to auto-ingest, so new files added to the stage are automatically copied into the table. Each record in the `SCR` column is a JSON file, and a timestamp is added to track when the data was imported.

#### `PIPE_S3_REWARDS_RAW`

```sql
create or replace pipe ZHEN_DB.PUBLIC.PIPE_S3_REWARDS_RAW auto_ingest=true as COPY INTO rewards_raw (SCR, IMPORT_DATE_TIME)
FROM (
    SELECT
        $1,  -- First column from JSON file goes into SCR (variant column)
        CURRENT_TIMESTAMP  -- Inserts current timestamp
    FROM @stage_s3_rewards_raw
)
FILE_FORMAT = (TYPE = JSON);
```

#### `MAT_VIEW_REWARDS`

To store each reward set by store manager.
This table stores information about rewards, including details such as discount amounts, required points, and event types.

| Column Name          | Data Type         | Description                                                                       |
| -------------------- | ----------------- | --------------------------------------------------------------------------------- |
| REWARD_ID            | VARCHAR(16777216) | A unique identifier for each reward.                                              |
| REWARD_NAME          | VARCHAR(16777216) | The name of the reward.                                                           |
| REWARD_TYPE          | VARCHAR(16777216) | The type of the reward.                                                           |
| EVENT_TYPE           | VARCHAR(16777216) | The event type associated with the reward (e.g., promotion, seasonal offer).      |
| ORG_ID               | VARCHAR(16777216) | The identifier of the organization offering the reward.                           |
| STORE_ID             | VARCHAR(16777216) | The identifier of the store offering the reward.                                  |
| MAXIMUMDISCOUNT      | NUMBER(38,0)      | The maximum discount value associated with the reward.                            |
| MINIMUMSPEND         | NUMBER(38,0)      | The minimum spending required to avail the reward.                                |
| DISCOUNT_AMOUNT      | NUMBER(38,0)      | The discount amount provided by the reward (can be a percentage or fixed amount). |
| DISCOUNT_AMOUNT_TYPE | VARCHAR(16777216) | The type of discount (e.g., percentage or fixed amount).                          |
| POINTS_REQUIRED      | NUMBER(38,0)      | The number of points needed to redeem the reward.                                 |
| IS_DELETED           | BOOLEAN           | A boolean flag indicating whether the reward has been deleted.                    |
| CREATED_AT           | TIMESTAMP_NTZ(9)  | The timestamp when the reward was created.                                        |
| UPDATED_AT           | TIMESTAMP_NTZ(9)  | The timestamp when the reward was last updated.                                   |

```sql
create or replace materialized view ZHEN_DB.PUBLIC.MAT_VIEW_REWARDS(
	REWARD_ID,
	REWARD_NAME,
	REWARD_TYPE,
	EVENT_TYPE,
	ORG_ID,
	STORE_ID,
	MAXIMUMDISCOUNT,
	MINIMUMSPEND,
	DISCOUNT_AMOUNT,
	DISCOUNT_AMOUNT_TYPE,
	POINTS_REQUIRED,
	IS_DELETED,
	CREATED_AT,
	UPDATED_AT
) as
SELECT
    r.SCR:id::VARCHAR AS REWARD_ID,
    r.SCR:name::VARCHAR AS REWARD_NAME,
    r.SCR:rewardType::VARCHAR AS REWARD_TYPE,
    r.SCR:eventType::VARCHAR AS EVENT_TYPE,
    r.SCR:organizationId::VARCHAR AS ORG_ID,
    loc.value::VARCHAR AS STORE_ID,  -- Expanding locations array
    r.SCR:maximumDiscount::NUMBER AS MAXIMUMDISCOUNT,
    r.SCR:minimumSpend::NUMBER AS MINIMUMSPEND,
    r.SCR:payload.discountAmount.amount::NUMBER AS DISCOUNT_AMOUNT,
    r.SCR:payload.discountAmount.type::VARCHAR AS DISCOUNT_AMOUNT_TYPE,
    r.SCR:pointsRequired::NUMBER AS POINTS_REQUIRED,
    r.SCR:isDeleted::BOOLEAN AS IS_DELETED,  -- Assuming `isActive = false` means deleted
    r.import_date_time AS CREATED_AT,
    r.import_date_time AS UPDATED_AT
FROM rewards_raw r,
LATERAL FLATTEN(INPUT => r.SCR:locations) loc;
```

#### `MAT_VIEW_LOYALTY_TXS`

To store each order transactions occured in each store.

| Column Name            | Data Type         | Description                                                         |
| ---------------------- | ----------------- | ------------------------------------------------------------------- |
| ORDER_ID               | VARCHAR(16777216) | A unique order identifier for each order.                           |
| STORE_ID               | VARCHAR(16777216) | The identifier of the store where the transaction occurred.         |
| ORG_ID                 | VARCHAR(16777216) | The identifier of the organization associated with the transaction. |
| MEMBER_ID              | VARCHAR(16777216) | The identifier of the member who made the purchase.                 |
| ACCEPTED_AT            | TIMESTAMP_NTZ(9)  | The timestamp when the transaction was accepted.                    |
| CREATED_AT             | TIMESTAMP_NTZ(9)  | The timestamp when the transaction was created.                     |
| UPDATED_AT             | TIMESTAMP_NTZ(9)  | The timestamp when the transaction was last updated.                |
| DUE_AT                 | TIMESTAMP_NTZ(9)  | The timestamp when the transaction is due.                          |
| STARTING_POINTS        | NUMBER(38,0)      | The number of points the member had before the transaction.         |
| REDEEM_POINTS          | NUMBER(38,0)      | The number of points redeemed during the transaction.               |
| EARNED_POINTS          | NUMBER(38,0)      | The number of points earned from the transaction.                   |
| REMAINING_POINTS       | NUMBER(38,0)      | The number of points remaining after the transaction.               |
| DEVICE_ID              | VARCHAR(16777216) | The identifier of the device used for the transaction.              |
| TOTAL_SALES            | NUMBER(38,2)      | The total sales amount for the transaction.                         |
| TOTAL_REDEMPTION_VALUE | NUMBER(38,2)      | The total value of points redeemed in the transaction.              |
| TOTAL_REDEMPTION_COUNT | NUMBER(38,0)      | The total number of redemptions in the transaction.                 |
| SOURCES                | VARCHAR(16777216) | The source of the order.                                            |

```sql
create or replace materialized view ZHEN_DB.PUBLIC.MAT_VIEW_LOYALTY_TXS(
	ORDER_ID,
	STORE_ID,
	ORG_ID,
	MEMBER_ID,
	ACCEPTED_AT,
	CREATED_AT,
	UPDATED_AT,
	DUE_AT,
	STATING_POINTS,
	REDEEMED_POINTS,
	EARNED_POINTS,
	REMAINING_POINTS,
	DEVICE_ID,
	TOTAL_SALES,
	TOTAL_REDEMPTION_VALUE,
	TOTAL_REDEMPTION_COUNT,
	SOURCE
) as
SELECT
    SCR:orderId::VARCHAR AS ORDER_ID,
    SCR:storeId::VARCHAR AS STORE_ID,
    SCR:organizationId::VARCHAR AS ORG_ID,
    SCR:memberId::VARCHAR AS MEMBER_ID,
    NULLIF(SCR:acceptedAt, '')::TIMESTAMP_NTZ(9) AS ACCEPTED_AT,
    NULLIF(SCR:createdAt, '')::TIMESTAMP_NTZ(9) AS CREATED_AT,
    NULLIF(SCR:updatedAt, '')::TIMESTAMP_NTZ(9) AS UPDATED_AT,
    NULLIF(SCR:dueAt, '')::TIMESTAMP_NTZ(9) AS DUE_AT,
    SCR:startingPoints::INT AS STATING_POINTS,
    SCR:redeemedPoints::INT AS REDEEMED_POINTS,
    SCR:earnedPoints::INT AS EARNED_POINTS,
    SCR:remainingPoints::INT AS REMAINING_POINTS,
    SCR:deviceId::VARCHAR AS DEVICE_ID,
    SCR:totalSales::NUMBER AS TOTAL_SALES,
    SCR:totalRedemptionValue::NUMBER AS TOTAL_REDEMPTION_VALUE,
    SCR:totalRedemptionCount::INT AS TOTAL_REDEMPTION_COUNT,
    SCR:source::VARCHAR AS SOURCE
FROM
    ZHEN_DB.PUBLIC.LOYALTY_TXS_RAW;
```

#### `MAT_VIEW_REDEMPTIONS`

To store each redemption occured within transactions occured in each store.
This table stores information about reward redemptions, including transaction details, discount values, and points used.

| Column Name            | Data Type         | Description                                                                  |
| ---------------------- | ----------------- | ---------------------------------------------------------------------------- |
| ORDER_ID               | VARCHAR(16777216) | A unique identifier for each redemption order.                               |
| ORG_ID                 | VARCHAR(16777216) | The identifier of the organization offering the reward.                      |
| STORE_ID               | VARCHAR(16777216) | The identifier of the store where the redemption occurred.                   |
| MEMBER_ID              | VARCHAR(16777216) | The identifier of the member redeeming the reward.                           |
| CREATED_AT             | TIMESTAMP_NTZ(9)  | The timestamp when the redemption was created.                               |
| UPDATED_AT             | TIMESTAMP_NTZ(9)  | The timestamp when the redemption was last updated.                          |
| REWARD_ID              | VARCHAR(16777216) | The identifier of the reward being redeemed.                                 |
| REWARD_TYPE            | VARCHAR(16777216) | The type of reward being redeemed.                                           |
| REWARD_NAME            | VARCHAR(16777216) | The name of the reward being redeemed.                                       |
| EVENT_TYPE             | VARCHAR(16777216) | The type of event associated with the redemption.                            |
| QUANTITY               | NUMBER(38,0)      | The number of rewards redeemed in the transaction.                           |
| TOTAL_POINTS_REDEEMED  | NUMBER(38,0)      | The total number of points redeemed for the reward.                          |
| TOTAL_SALES            | NUMBER(38,2)      | The total sales value associated with the redemption transaction.            |
| REDEMPTION_VALUE       | NUMBER(38,0)      | The value of the individual redemption transaction.                          |
| TOTAL_REDEMPTION_VALUE | NUMBER(38,2)      | The cumulative value of all redemptions within the transaction.              |
| POINTS_REQUIRED        | NUMBER(38,0)      | The number of points required to redeem the reward.                          |
| MAXIMUM_DISCOUNT       | NUMBER(38,0)      | The maximum discount value that can be applied to the reward.                |
| MINIMUM_SPEND          | NUMBER(38,0)      | The minimum spending required to be eligible for the reward.                 |
| DISCOUNT_AMOUNT        | NUMBER(38,0)      | The discount amount applied to the transaction, which can be a fixed amount. |
| DISCOUNT_AMOUNT_TYPE   | VARCHAR(16777216) | The type of discount applied (e.g., percentage or fixed amount).             |
| DEVICE_ID              | VARCHAR(16777216) | The identifier of the device used for the redemption transaction.            |

```sql
create or replace materialized view ZHEN_DB.PUBLIC.MAT_VIEW_REDEMPTIONS(
	ORDER_ID,
	ORG_ID,
	STORE_ID,
	MEMBER_ID,
	CREATED_AT,
	UPDATED_AT,
	REWARD_ID,
	REWARD_TYPE,
	REWARD_NAME,
	EVENT_TYPE,
	QUANTITY,
	TOTAL_POINTS_REDEEMED,
	TOTAL_SALES,
	REDEMPTION_VALUE,
	TOTAL_REDEMPTION_VALUE,
	POINTS_REQUIRED,
	MAXIMUM_DISCOUNT,
	MINIMUM_SPEND,
	DISCOUNT_AMOUNT,
	DISCOUNT_AMOUNT_TYPE,
	DEVICE_ID
) as
SELECT
    r.value:orderId::VARCHAR AS ORDER_ID,
    r.value:organizationId::VARCHAR AS ORG_ID,
    r.value:storeId::VARCHAR AS STORE_ID,
    r.value:memberId::VARCHAR AS MEMBER_ID,
    r.value:createdAt::TIMESTAMP_NTZ(9) AS CREATED_AT,
    r.value:updatedAt::TIMESTAMP_NTZ(9) AS UPDATED_AT,
    r.value:rewardId::VARCHAR AS REWARD_ID,
    r.value:rewardType::VARCHAR AS REWARD_TYPE,
    r.value:rewardName::VARCHAR AS REWARD_NAME,
    r.value:eventType::VARCHAR AS EVENT_TYPE,
    r.value:quantity::NUMBER(38,0) AS QUANTITY,
    r.value:totalPointsRedeemed::NUMBER(38,0) AS TOTAL_POINTS_REDEEMED,
    r.value:totalSales::NUMBER(38,2) AS TOTAL_SALES,
    r.value:redemptionValue::NUMBER(38,0) AS REDEMPTION_VALUE,
    r.value:totalRedemptionValue::NUMBER(38,2) AS TOTAL_REDEMPTION_VALUE,
    r.value:pointsRequired::NUMBER(38,0) AS POINTS_REQUIRED,
    r.value:maximumDiscount::NUMBER(38,0) AS MAXIMUM_DISCOUNT,
    r.value:minimumSpend::NUMBER(38,0) AS MINIMUM_SPEND,
    r.value:discountAmount::NUMBER(38,0) AS DISCOUNT_AMOUNT,
    r.value:discountAmountType::VARCHAR AS DISCOUNT_AMOUNT_TYPE,
    o.SCR:deviceId::VARCHAR AS DEVICE_ID
FROM
    zhen_db.public.loyalty_txs_raw o,
    LATERAL FLATTEN(INPUT => o.SCR:redemptions) r;
```

#### MAT_VIEW_REWARDS_UNLOCKED

| Column Name | Data Type         | Description                                                     |
| ----------- | ----------------- | --------------------------------------------------------------- |
| UNLOCK_ID   | VARCHAR(16777216) | A unique identifier for each unlock record.                     |
| MEMBER_ID   | VARCHAR(16777216) | The identifier of the member who unlocked the reward.           |
| REWARD_ID   | VARCHAR(16777216) | The identifier of the reward that was unlocked.                 |
| REWARD_NAME | VARCHAR(16777216) | The name of the reward that was unlocked.                       |
| REWARD_TYPE | VARCHAR(16777216) | The type of the reward that was unlocked.                       |
| EVENT_TYPE  | VARCHAR(16777216) | The type of event that triggered the unlocking of the reward.   |
| ORG_ID      | VARCHAR(16777216) | The identifier of the organization to which the member belongs. |
| STORE_ID    | VARCHAR(16777216) | The store where the reward was unlocked.                        |
| UNLOCKED_AT | TIMESTAMP_NTZ(9)  | Timestamp indicating when the reward was unlocked.              |

```sql
create or replace materialized view ZHEN_DB.PUBLIC.MAT_VIEW_REWARDS_UNLOCKED(
	UNLOCK_ID,
	MEMBER_ID,
	REWARD_ID,
	REWARD_NAME,
	REWARD_TYPE,
	EVENT_TYPE,
	ORG_ID,
	STORE_ID,
	UNLOCKED_AT
) as
SELECT
    u.value:unlockId::VARCHAR AS UNLOCK_ID,
    u.value:memberId::VARCHAR AS MEMBER_ID,
    u.value:rewardId::VARCHAR AS REWARD_ID,
    u.value:rewardName::VARCHAR AS REWARD_NAME,
    u.value:rewardType::VARCHAR AS REWARD_TYPE,
    u.value:eventType::VARCHAR AS EVENT_TYPE,
    u.value:organizationId::VARCHAR AS ORG_ID,
    u.value:storeId::VARCHAR AS STORE_ID,
    u.value:unlockedAt::TIMESTAMP_NTZ(9) AS UNLOCKED_AT
FROM
    zhen_db.public.loyalty_txs_raw o,
    LATERAL FLATTEN(INPUT => o.SCR:unlockedRewards) u;
```

## Schema Management Guide

This guide outlines the schema management process for our loyalty system database using schemachange. The system consists of three main tables: REWARDS, TRANSACTIONS, and REDEMPTION, which handle reward definitions, transaction records, and reward redemptions respectively.

### Project Structure

```

schema/
├── config.yml
└── migrations/
├── V1.1.1**initial_tables.sql
├── V1.1.2**add_indexes.sql
└── V1.1.3\*\*add_audit_columns.sql

```

### Configuration

Create a config.yml file:

```

snowflake_account: your_account
snowflake_user: your_username
snowflake_role: SYSADMIN
snowflake_warehouse: COMPUTE_WH
snowflake_database: ZHEN_DB
change_history_table: SCHEMA_CHANGE_HISTORY
vars:
environment: development

```

#### Migration Commands

- **Deploy changes:**
  `schemachange deploy -f migrations -c config.yml`

- **Check status:**
  `schemachange status -f migrations -c config.yml`

#### Migration File Naming Convention

Format: `V<version>\*\*<description>.sql`.

Example: V1.1.1\_\_initial_tables.sql

#### Best Practices

- Version Control:

  - Always store migration scripts in version control
  - Never modify existing migration files
  - Create new migration files for changes
  - Document changes in commit messages

- Schema Changes:
  - Use explicit column types and sizes
  - Include rollback scripts when possible
  - Test migrations in development first
  - Add appropriate indexes for common queries
  - Maintain audit columns for tracking changes
