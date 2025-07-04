# @oolio/loyalty-event-handler

## 0.0.6

### Patch Changes

- [#561](https://github.com/oolio-group/loyalty/pull/561) [`f23fe5e`](https://github.com/oolio-group/loyalty/commit/f23fe5ef988ecc0e1938b55feccdb07fe7c59c28) Thanks [@tai-le-oolio](https://github.com/tai-le-oolio)! - - feat(event-handler): find and process `ON_ACCOUNT` events, others event early exist
  - feat(service): add audit log for `ON_ACCOUNT` events
  - feat(service): mark `SIGN_UP` rewards as claimed with `orderClaimedId` when `ON_ACCOUNT`, add `activities`
  - feat(service): retrieve marked claimed rewards calculate points when `ORDER_COMPLETED`

## 0.0.5

### Patch Changes

- [#558](https://github.com/oolio-group/loyalty/pull/558) [`ca13a8e`](https://github.com/oolio-group/loyalty/commit/ca13a8e2d87c9b3f4715f9f7ea8b5ec3f5399c7a) Thanks [@tai-le-oolio](https://github.com/tai-le-oolio)! - - Add on account event handle
  - Claim member reward when meet condition

## 0.0.4

### Patch Changes

- [#123](https://github.com/oolio-group/loyalty/pull/123) [`cebf922`](https://github.com/oolio-group/loyalty/commit/cebf9226a757967e8842522b8f91b0f89f3ae230) Thanks [@theoxtillpos](https://github.com/theoxtillpos)! - feat: allow the service to shutdown gracefully

## 0.0.3

### Patch Changes

- [#19](https://github.com/oolio-group/loyalty/pull/19) [`dd0dd40`](https://github.com/oolio-group/loyalty/commit/dd0dd40eb71f47993f2bcffb9e1434960e0a1c14) Thanks [@theoxtillpos](https://github.com/theoxtillpos)! - chore: sync and update go deps

## 0.0.2

### Patch Changes

- [#2755](https://github.com/oolio-group/oolio/pull/2755) [`d23596f0`](https://github.com/oolio-group/oolio/commit/d23596f07b3984f17567bc9497f5a9fe3aece66d) Thanks [@theoxtillpos](https://github.com/theoxtillpos)! - feat: implement event filtering and forwarding logic for OOM handler

## 0.0.1

### Patch Changes

- [#2670](https://github.com/oolio-group/oolio/pull/2670) [`89b931d3`](https://github.com/oolio-group/oolio/commit/89b931d3f096d21979d2a4dcac63b417a553f0dc) Thanks [@theoxtillpos](https://github.com/theoxtillpos)! - chore: init loyalty event handler service
