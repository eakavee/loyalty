---
'@oolio/loyalty-management-service': patch
'@oolio/loyalty-event-handler': patch
---

- feat(event-handler): find and process `ON_ACCOUNT` events, others event early exist
- feat(service): add audit log for `ON_ACCOUNT` events
- feat(service): mark `SIGN_UP` rewards as claimed with `orderClaimedId` when `ON_ACCOUNT`, add `activities`
- feat(service): retrieve marked claimed rewards calculate points when `ORDER_COMPLETED`
