---
title: LOY369 Birthday Rewards
---

# Birthday Rewards Notification

## Problem Statement

Our goal is to implement a system that sends timely notifications for birthday rewards to members across different organizations. Each organization may have unique configurations for birthday rewards. The system must handle the following notifications:

1. **End-of-Month Notification**: A notification sent at the end of each month to members whose birthdays fall in the upcoming month.
2. **Birthday Notification**: A notification sent to the member on their actual birthday.
3. **Expiration Reminder**: A reminder sent to the member before their birthday reward expires.

## DynamoDB as Task Persistence Layer

---

- Each task is stored as a record in a DynamoDB table with the schema:
  - `pk`: Partition Key, which groups tasks (e.g., TASKS for all tasks).
  - `sk`: Sort Key, which indicates the task's scheduled execution time. The format usually includes the task status and a timestamp or unique identifier to order tasks.
  - `gs1pk`: Global Secondary Index Partition Key, used to enable queries on a secondary attribute (e.g., organization ID). This key allows you to perform lookups based on organization-specific contexts.
  - `gs1sk`: Global Secondary Index Sort Key, used alongside `gs1pk` to allow detailed querying within the context of the global secondary index. It often combines additional attributes, such as event type, org ID or member ID.
  - `status`: Represents the current state of the task. Possible values include PENDING, IN_PROGRESS, CANCELLED, COMPLETED, and FAILED, indicating where the task stands in its lifecycle.
  - `data`: Encapsulates metadata necessary for processing the task, such as information related to specific events or conditions (e.g., birthday_range for birthday-related tasks). This field is typically serialized in JSON format to structure complex data.

| pk    | sk                     | gs1pk        | gs1sk                              | status      | data                                                                                                                             |
| ----- | ---------------------- | ------------ | ---------------------------------- | ----------- | -------------------------------------------------------------------------------------------------------------------------------- |
| TASKS | PENDING#1733106052     | org#<org_id> | MEMBER_BIRTHDAY#org#<org_id>       | PENDING     | {"type": "ORG_BIRTHDAY_REWARDS", "organization_id": "<org_id>", "birthday_range": { "start": "2024-01-01", "end": "2024-12-31"}} |
| TASKS | CANCELLED#1733106052   | org#<org_id> | MEMBER_BIRTHDAY#org#<org_id>       | CANCELLED   | {"type": "ORG_BIRTHDAY_REWARDS", "organization_id": "<org_id>", "birthday_range": { "start": "2024-01-01", "end": "2024-12-31"}} |
| TASKS | FAILED#1733106052      | org#<org_id> | MEMBER_BIRTHDAY#member#<member_id> | FAILED      | {"type": "MEMBER_BIRTHDAY", "organization_id": "<org_id>", "member_id": "<member_id>"}                                           |
| TASKS | IN_PROGRESS#1733106052 | org#<org_id> | MEMBER_BIRTHDAY#member#<member_id> | IN_PROGRESS | {"type": "MEMBER_BIRTHDAY_UNLOCK_REWARDS", "organization_id": "<org_id>", "member_id": "<member_id>"}                            |
| TASKS | COMPLETED#1733106052   | org#<org_id> | MEMBER_BIRTHDAY#member#<member_id> | COMPLETED   | {"type": "MEMBER_BIRTHDAY_REMINDER_REWARDS", "organization_id": "<org_id>", "member_id": "<member_id>"}                          |

## Organization Scan Cron

**Purpose**: At the end of each month, create organization-level tasks for all eligible organizations with the birthday reward feature enabled.

**Process**:

- **Cron Job:**
  - Runs at a fixed time on the last day of each month.
  - Fetches a list of organizations where the birthday reward feature is enabled.
- **For Each Organization:**
  - Add a record in DynamoDB table.

_Note_: Only member-level events for eligible birthdays are queued. Member notifications are handled independently of the organization-level cron job.

---

## Mid-Month Feature Enablement

**Situation**: The birthday reward feature is enabled for an organization in the middle of the month.

**Process**:

- **Task Generation**:
  - Upon enabling the feature, an organization-level task is immediately added a record to DynamoDB.
- **Cronjob Processing**:
  - Use Periodic Task cron job to process.
- **Notification Dispatch**:
  - Member-level events trigger notifications for birthdays within the current month and beyond.

---

## High-Level Design

```mermaid
flowchart TD
    subgraph DynamoDB["DynamoDB (Tasks Table)"]
        OrgLevelTasks["Org-Level Tasks"]
        MemberLevelTasks["Member-Level Tasks"]
    end

    subgraph JetStream["NATS JetStream"]
        MemberStream["Member-Level Event Stream"]
        OrgStream["Org-Level Event Stream"]
    end



    MidMonth[Mid-Month Feature Enablement] --> AddOrgTask["Add Org-Level Task"] --> OrgLevelTasks

    OrgCronJob[Org Scan Cron] --> CreateOrgTasks["Create Org-Level Tasks (End-of-Month)"] --> OrgLevelTasks


    OrgStream --> OrgWorker[Org-Level Worker Process]
    OrgWorker --> |Create Member-Level Tasks| MemberLevelTasks
    OrgWorker --> |Update to COMPLETED| OrgLevelTasks

    PeriodicCronJob[Periodic Task Cron] --> FetchDueTasks["Fetch Tasks Due"]
    FetchDueTasks --> PublishToNATS["Publish Member Tasks to NATS"] --> MemberStream
    FetchDueTasks --> PublishOrgTasksToNATS["Publish Org Tasks to NATS"] --> OrgStream

    MemberStream --> MemberWorker[Member-Level Worker Process]
    MemberWorker --> |Send Notifications| NotificationTask["Notification Task"]
    MemberWorker --> |Update to COMPLETED| MemberLevelTasks

```

## Event Message Structure

**Organization-Level Event**

_Upon received, the worker will query out all the members that has birthday within the month, grant their birthday reward, and schedule tasks (notifications) for the `PeriodicCronJob` to handle._

```json
{
  "organization_id": "919599ae-2ff5-4ba8-9f02-da2878ed9597",
  "event_type": "OrgBirthdayRewards",
  "birthday_range": {
    "start": "2024-12-01",
    "end": "2024-12-31"
  }
}
```

**Member-Level Event**

- Birthday

_Represents a task to handle birthday for an individual member and send a notification to their birthday, such as: Happy birthday letter,..._

```json
{
  "member_id": "7a782709-0232-4401-9a93-44eab10618fc",
  "organization_id": "919599ae-2ff5-4ba8-9f02-da2878ed9597",
  "event_type": "BirthdayMemberRewards"
}
```

- Birthday Unlock Rewards

_Represents a task to unlock additional birthday rewards for a member._

```json
{
  "member_id": "7a782709-0232-4401-9a93-44eab10618fc",
  "organization_id": "919599ae-2ff5-4ba8-9f02-da2878ed9597",
  "event_type": "BirthdayMemberUnlockRewards"
}
```

- Birthday Reminder Rewards

_Represents a task to send reminders to members about unclaimed birthday rewards before the reward expires._

```json
{
  "member_id": "7a782709-0232-4401-9a93-44eab10618fc",
  "organization_id": "919599ae-2ff5-4ba8-9f02-da2878ed9597",
  "event_type": "BirthdayMemberReminderRewards"
}
```
