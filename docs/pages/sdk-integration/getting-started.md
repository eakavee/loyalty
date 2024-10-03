# Getting Started

Welcome to the Loyalty SDK for developer guide. This guide provides you the general information about setting up and configuring the Loyalty SDK for Javascript. It also walks you through examples and tutorials for integrating the SDK into your application.

## Downloading and installing the SDK

```bash
yarn install @oolio-group/loyalty-sdk
```

### Initialization

Before using the SDK, you need to initialize it with the appropriate configuration. The initialization process varies depending on your environment and authentication method.

#### Key Configuration Parameters

- **baseUrl (Required):** The base URL of the Loyalty API. This varies depending on the environment you're working in.
- **organization (Required):** Your organization ID.
- **token or authorizationHeader or tokenStore (Required):** Authentication credentials (see below for usage).

### Working internally

If you're working within the internal loyalty environment, you can initialize the SDK without additional tokens:

```ts
const loyaltyApi = new LoyaltyApi({
  token: '', // Empty string for internal use
  baseUrl: CONFIG.site.loyaltyServiceHost,
  organization: orgId,
});
```

### Working with M2Ms

When working in M2M scenarios (for instance: workers), you can using `authorizationHeader` to initiate the SDK.

```ts
const loyaltyApi = new LoyaltyApi({
  authorizationHeader:
    'Basic <base64 encoded value of "clientId:clientSecrets">',
  baseUrl: CONFIG.site.loyaltyServiceHost,
  organization: orgId,
});
```

### Working without M2Ms

When working with non M2M scenarios, you can initialize the SDK as:

#### token store

A token store involves storing tokens that are dynamically generated and usually have a limited lifespan. These tokens are often generated in response to a specific request and can be refreshed or replaced after expiration. The store itself is responsible for managing these tokens and ensuring they are kept up-to-date.

```ts
const loyaltyApi = new LoyaltyApi({
  baseUrl: process.env.REACT_APP_LOYALTY_API_URL as string,
  organization: session.currentOrganization?.id as string,
  tokenStore,
});
```

#### token

A token is generated once and does not change over time unless explicitly regenerated. It remains the same throughout its lifespan. These tokens are often manually created and stored as a constant, hardcoded value, or in a database.

```ts
const loyaltyApi = new LoyaltyApi({
  baseUrl: process.env.REACT_APP_LOYALTY_API_URL as string,
  organization: session.currentOrganization?.id as string,
  token: '',
});
```
