---
title: 'Generate and Validate TOTP'
description: 'Generate and validate the totp with go service'
icon: 'description'
date: '2024-12-11T00:00:00+11:00'
lastmod: '2024-12-11T00:00:00+11:00'
draft: true
weight: 9999
---

## Summary

Generate totp with UTF8 string created from mobile number, store ID and a secret from secret manager. Applications that consume this service should send the passcode generated to the customers. Validate the totp with the UTF8 string similar to the otp generation step.

## Plan

```mermaid
sequenceDiagram
    Customer->>+Client App: Enters mobile number
    Client App->>+Loyalty: Generate TOTP using customer phone, and store ID
    Loyalty->>+TOTP Library: Gerernate TOTP with UTF8 string = phone + store ID + secret
    TOTP Library-->>-Loyalty: TOTP
    Loyalty-->>-Client App: Send TOTP passcode through SMS and send SMS acknowledgement
    Client App-->>-Customer: Await customer to enter OTP
    Customer-->>+Client App: Enters OTP
    Client App->>+Loyalty: Validate TOTP using OTP passcode, customer phone, and store ID
    Loyalty->>+TOTP Library: Validate TOTP with UTF8 string = phone + store ID + secret, passcode, and current time
    TOTP Library-->>-Loyalty: Validation resule - true | false
    Loyalty-->>-Client App: IsValid - true | false
    Client App-->>-Customer: Display the validation result
```

### Generate OTP

- Use GeneratePassCode function to generate OTP using utf8string.
- Secret - utf8string is created by merging secret from secrets manager, store ID and the customer mobile number
- Store ID is used to make sure otp generated for a store can not be used for validation in different store
- OTP generated is valid for 1minute with skew of 1minute to cover any sms delays
- Send the OTP passcode through SMS service

### Validate OTP

- Use ValidateCustom function to validate OTP passcode
- Recreate the UTF8 string using the secret from secret manager, store ID and mobile number.
- ValidateCustom function on the totp library uses passcode, secret, and current time for validation.
- On successful validation, login the user to place order.
- If validation fails, let the customer to renter code or request new OTP

## Measuring Impact

Generate and validate totp
