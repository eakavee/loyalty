# loyalty-sdk

Reusable SDK for loyalty integration, focusing on providing API integration for ordering flow, including:

- Get Loyalty Program details
- Get Member's Balance
- Get Member's available rewards
- Point estimation
- Redemption estimation
- ...TBD

## Usage

Sample code for getting a loyalty member's balance

```typescript
  import { LoyaltyApi } from 'loyalty-sdk';

  const loyaltyApi = new LoyaltyApi({token: 'valid-sso-token', baseUrl: 'https://loyalty.oolio.dev/api/v0', organization: 'test-cafe'});

  // Get the current balance of a member
  const balance = loyaltyApi.getMemberBalance('member-id');
  console.log('Current members balance:', balance.availableBalance);
```

Or using the SDK with a dynamic token store

```typescript
  import { TokenStore, LoyaltyApi } from 'loyalty-sdk';

  const tokenStore: TokenStore = {
    getToken() {
      // return the latest token from the local storage, this allow the SDK to use the latest token everytime the API is used, instead of a static token
      return localStorage.getItem('token');
    }
  }

  const loyaltyApi = new LoyaltyApi({tokenStore: tokenStore, baseUrl: 'https://loyalty.oolio.dev/api/v0', organization: 'test-cafe'});

  // Get the current balance of a member
  const balance = loyaltyApi.getMemberBalance('member-id');
  console.log('Current members balance:', balance.availableBalance);
```
