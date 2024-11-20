# Birthday Rewards Notification System

## Problem Statement

Our goal is to implement a system that sends timely notifications for birthday rewards to members across different organizations. Each organization may have unique configurations for birthday rewards. The system must handle the following notifications:

1. **End-of-Month Notification**: A notification sent at the end of each month to members whose birthdays fall in the upcoming month.
2. **Birthday Notification**: A notification sent to the member on their actual birthday.
3. **Expiration Reminder**: A reminder sent to the member before their birthday reward expires.

The solution must be scalable to accommodate multiple organizations with varying requirements while maintaining reliability and efficiency.

## Ideation and Possible Solutions

### 1. **All-in-One Cron Job**

This approach involves a single cron job that processes all organizations and their members in a sequential loop.

```mermaid
flowchart TD
    CronJob["All-in-One Cron Job"] -->|Iterate through Organizations| OrgLoop["For each Organization"]
    OrgLoop -->|Iterate through Members| MemberLoop["For each Member"]
    MemberLoop -->|Grant Reward| GrantReward["Grant Birthday Reward"]
    MemberLoop -->|Send Notification| SendEmail["Send Email Notification"]
```

- **Process Flow**:

  1. Iterate through all organizations that have enabled birthday rewards.
  2. For each organization, iterate through all eligible members.
     - Grant the birthday reward to each eligible member.
     - Send the appropriate notification (email content to be defined).

- **Pros**:

  - Simple implementation.
  - Easy to monitor a single cron job.

- **Cons**:
  - Limited to vertical scaling (e.g., increasing server resources).
  - Potential performance bottlenecks for organizations with a large number of members.
  - Risk of exceeding execution time limits for larger datasets.

---

### 2. **Scheduler with Cron Job as Event Facilitator**

This approach separates scheduling and execution, enabling horizontal scaling and better fault tolerance.

```mermaid
flowchart TD
    CronJob["Cron Job"] -->|Queue Events| EventQueue["Event Queue"]
    EventQueue -->|Dispatch Events| Scheduler["Scheduler"]
    Scheduler -->|Execute Event| Worker["Worker Process"]
    Worker -->|Grant Reward| GrantReward["Grant Birthday Reward"]
    Worker -->|Send Notification| SendEmail["Send Email Notification"]
```

- **Process Flow**:

  1. A cron job queues up events based on the scheduling logic (e.g., end-of-month, birthday, expiration).
  2. A scheduler executes the queued events at the specified times.
  3. Events are added to a centralized event queue, ready to be processed by worker services.

- **Advantages**:

  - Scalable: Supports horizontal scaling by adding more workers.
  - Fault Tolerance: Failed events can be retried without affecting the entire system.
  - Flexibility: Easily integrates with cloud-based or self-hosted solutions.

- **Considerations**:
  - **Cloud Provider Solutions**: Options like AWS EventBridge, Google Cloud Scheduler, or Azure Scheduler.
  - **Self-Hosting**: Tools like NATS JetStream, Celery or Quartz Scheduler.
  - **Functionalities**: Event queue management, retries, and monitoring tools.

---

### 3. **Scheduler-Only Approach**

This solution relies solely on a robust scheduling system to handle all aspects of event creation, management, and execution.

```mermaid
flowchart TD
    Scheduler["Scheduler"] -->|Trigger Event| EventQueue["Event Queue"]
    EventQueue -->|Dispatch to Worker| Worker["Worker Process"]
    Worker -->|Grant Reward| GrantReward["Grant Birthday Reward"]
    Worker -->|Send Notification| SendEmail["Send Email Notification"]
```

- **Process Flow**:

  1. The scheduler triggers events directly without a cron job.
  2. Each organization’s unique configuration is handled within the scheduler’s logic.

- **Pros**:

  - Centralized control over scheduling.
  - Simplifies infrastructure by eliminating the need for a cron job.

- **Cons**:
  - Potentially higher complexity in configuring and managing the scheduler.
  - May require significant customization for different organizational setups.

---

## Conclusion

The choice of solution depends on factors such as scalability, fault tolerance, and infrastructure preferences. A combination of a scheduler and cron job (Solution 2) provides a balanced approach, leveraging the strengths of both systems to achieve scalability, flexibility, and reliability.
