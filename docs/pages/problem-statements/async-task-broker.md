# Loyalty Event Handler and Async Task Broker

## Problem Statement

To start out, here's a simplified version of the current Loyalty Architecture, where the most important procedures are being handled within a single webhook endpoint:

![Overview](/images/loyalty_async_tasks_problem_statement.jpg)

The event handler started very simple, with just some basic operations revolve around member's balance and rewards management.
Over time, the number of operations gradually increase and get more complicated with new futures being added, especially ones that include external integration with probable failures.
This leads to some forseeable problems for the webhook endpoint:

- A downgrade in the webhook performance, due to having to process many more operations.
- An increased rate of failure, due to the complixities of different tasks, some of the tasks might fail (either by internal or external factors) from time to time, that requires a proper machanism for retry.
  - This can potentially produce unwanted data during failed attempts (can be mitigated if use [Dynamo Transact Write Items](https://docs.aws.amazon.com/amazondynamodb/latest/APIReference/API_TransactWriteItems.html) correctly).
  _Eg. During an event trigger, an operation successfully persist data into the DB, but another operation fail to execute. This results in an overall event failure and everything has to be retried one more time (by SVIX), with some unwanted stuff already persisted in the DB._

In such setup, **it's quite critical to have a reliable mechanism to breakdown the workforce into several, separatedly retryable, asynchronous tasks**. So that one task failure does not lead to one big impactful chain of reactions.

## Introducing event streamer as a task broker

To solve the overall performance of the webhook endpoint, as well as the "**separatedly retryable tasks**" issues, the proposed solution is to introduce an event streamer in between, to distribute tasks from the publisher (webhook endpoint) to several consumers (task handlers) asynchronously, in a non-blocking fashion. ([NATS JetStream](https://docs.nats.io/nats-concepts/jetstream) is suggested to consistent up, as well as leveraging existing resources, with other stack in the platform)

![Proposal](/images/loyalty_async_tasks_proposal.jpg)

A task that is published through the event streaming will be handled by a correspondent consumer, where it can retry multiple times to a certain threshold should it is needed, and won't block the overall performance of the webhook endpoint.

### Notable Tradeoffs

While it can solve some problems for us, a few complexities/tradeoffs should also be noted:

- The overall architecture gets more complex (unavoidably?), and harder for beginners to catch up/onboarded
- Since the tasks become async, they will also become harder to debug
- It takes greater effort to see what is happening to a particular stream and understand what goes wrong
  - Stream observability. Eg. dashboard for stream status ([NATS dashboard](https://natsdashboard.com/jetstream))
  - Ability to replay events and recover from failures

### Cheap and simple alternative

Introducing event-streaming is not a very straight-forward thing to do to the stack, so in the meantime, as a simple alternative, we can always spawn a [Go routine](https://go.dev/tour/concurrency/1) every time we need something to run asynchronously.\
But also be noted that this wouldn't support any retry mechanism out-of-the-box, and is somewhat stateful in its nature, so we should always consider scaling and the rate of probable failure when applying this method.
