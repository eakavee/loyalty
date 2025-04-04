---
title: 'Integrate Bepoz Account API with Loyalty API'
description: 'Create and/or Update account in Bepoz and store information in Loyalty DB'
icon: 'description'
date: '2024-12-03T10:00:00+10:00'
draft: true
weight: 999
---

## Summary

Integrate Bepoz Account API with the online store to create and/or update account in Bepoz and map it to loyalty DB.

## Background

Bepoz is a POS system that manages their own memberships and does not have direct integration with Oolio online ordering system v2.0. Loyalty system behaves likewise, so this new online ordering will unite membership system from both environment.

Here is the Bepoz API to be used in this project.
AccountFind: This API will be used for searching when AccountID is unknown
AccountFullGet: This API can be used when AccountID is known
AccBalanceGet: A dedicated API for retrieving latest point / account-charge balance. (for Gaming system, please use this api to point retrieval)
CreateAccount: For creating account, it has specific few configurations (please check details below)
UpdateAccount: For updating account, it has specific few configurations (please check details below)

## Goals

- Implementing Bepoz membership logic via OOM.
- Implementing loyalty membership logic with bepoz information.
- Implementing Bepoz Guest mode

## Non-Goals

- [out-of-scope] Gaming Points related information
- [out-of-scope] Guest mode
- [out-of-scope] bepoz failure to create / update account

## Questions

- Storing Bepoz settings in store level?
- How Loyalty communicate to Bepoz from oom?

## Overview

- Verify mobile number first via Auth0
- Once verified, call Loyalty api, check Loyalty Account exist
  - loyalty Account not found: then check Bepoz Account
    - Bepoz Account not found: then create Bepoz Account
    - Bepoz Account found: update Loyalty Account with Bepoz Account ID
  - Loyalty Account found: then check Bepoz Account ID in Loyalty object
    - Bepoz ID not found: check Bepoz Account
      - Bepoz Account found: update Loyalty Account with Bepoz Account ID
      - Bepoz Account not found: create Bepoz Account, and update Loyalty Account with Bepoz Account ID
- Place order

### Bepoz User Flow

- Find Bepoz account using AccountFind by email
  - Account-Found: retrieve using AccountFullGet API for more details + (if needed: call updateAccount API)
  - Account-Not-Found: Find Bepoz account using AccountFind by mobile
    - Account-Found: retrieve using AccountFullGet API for more details + (if needed: call updateAccount API)
    - Account-Not-Found: create Account by using CreateAccount API
- Get latest point balance using AccBalanceGet

### Bepoz Guest User Flow

- if user prefers guest mode in Bepoz
- check service type first
  - dine-in | room-service:
    - AccountID not required for sending transaction
  - pickup:
    - auto-close ON: if fallback-account ID exists, use that ID instead
    - auto-close OFF: must create guest account in Bepoz, and use account ID from it
  - delivery:
    - auto-close ON: if fallback-account ID exists, use that ID instead
    - auto-close OFF: must create guest account in Bepoz, and use account ID from it

### Loyalty User Flow

- Find Loyalty account using /members/search by mobile
  - Account-Found: update member info using API Patch: /members
  - Account-Not-Found: call API Post: /members to create member

## Dev Steps

```mermaid
flowchart TD
    D[Start] --> D1(verify OTP)
    D1 --> D2{OTP verified?}
    D2 --> |NO| D3(End)

    D2 --> |YES| D6{Acc found in loyalty?}
    D6 --> |NO| D5{Acc found in Bepoz?}
    D5 --> |NO| D14(Create Bepoz Acc and Loyalty Acc)
    D14 --> D8(Place Order)

    D6 --> |YES| D7{Loyalty Acc has Bepoz ID?}
    D7 --> |NO| D10{Acc found in Bepoz?}
    D10 --> |NO| D11(Create Bepoz Acc & Update Loyalty Acc with Bepoz ID)

    D11 --> D8(Place Order)
    D7 --> |YES| D8(Place Order)

    D10 --> |YES| D12(Update Loyalty Acc with Bepoz ID)

    D12 --> D8(Place Order)
    D8 --> D3(End)
    D5 --> |YES| D13(Create Loyalty Acc with Bepoz ID)
    D13 --> D8(Place Order)
```

```mermaid
flowchart TD
    E[Start] --> E1(Find Account by Email)
    E1 --> E2{Acc Found in Bepoz?}

    E2 --> |YES|E3(Update Acc if needed)
    E2 --> |NO|E4(Find Account by Mobile)

    E4 --> E5{Acc Found in Bepoz?}

    E5 --> |NO| E6(Create Bepoz Account)
    E6 --> E7(Grab Account ID)
    E5 --> |YES| E3(Update Acc if needed)

    E3 --> E7(Grab Account ID)
    E7 --> E8(Fetch Point Info)

    E8 --> E9(End)
```

## Measuring Impact

- Able to communicate with Bepoz via OOM, retrieve the information, and update loyalty Acc via Loyalty DB

## Requirement Changes

Add support for storing this information in loyalty:

- POS Account ID: string
- POS Platform: [Bepoz | Oolio | Ordermate | Idealpos | etc]
- POS Card number: string
- POS account number: string
- Point earn flag: boolean
- Point redeem flag: boolean
- Account Status: [Active, Inactive, on hold | etc]
- Point Account Balance: number
- Account charge Balance: number
- Tier Account Group ID number: string
- Account Charge Stop Credit: boolean
- Account Charge credit limit: number
- Bepoz CALInk flag: boolean

## Appendix

- Loyalty Member structure

```json
{
  "id": "…",
  "firstName": "…",
  "lastName": "…",
  "phone": "…",
  "email": "hello@example.com",
  "dob": "2024-12-05",
  "code": "…",
  "balance": {
    "availableBalance": 1,
    "lifetimeBalance": 1
  },
  "externalId": "…",
  "status": "…",
  "enrolledThrough": "Online Store",
  "enrolledAt": "…",
  "createdAt": "…",
  "updatedAt": "…",
  "preferredAddress": {
    "line1": "…",
    "line2": "…",
    "city": "…",
    "suburb": "…",
    "state": "…",
    "postalCode": "…",
    "country": "…",
    "isoCountryCode": "…"
  },
  "enrolled": true,
  "preferences": {
    "marketingEmails": true
  }
}
```

- AccountFullGet structure

```xml
<?xml version="1.0" encoding="utf-8"?>
<Header>
  <ReqType>AccountFullGet</ReqType>
  <ClassName>AccountFull</ClassName>
  <XMLData>﻿<?xml version="1.0" encoding="utf-8"?>
<AccountFull>
  <AccountID>15217</AccountID>
  <AccNumber>99000044</AccNumber>
  <CardNumber>99000044</CardNumber>
  <GroupID>15325</GroupID>
  <IsGroup>false</IsGroup>
  <AccountType>0</AccountType>
  <Title>Mr</Title>
  <FirstName>Chris</FirstName>
  <LastName>Tip</LastName>
  <Status>0</Status>
  <DateTimeCreated>2018-04-10T16:59:32</DateTimeCreated>
  <DateTimeExpiry>0001-01-01T00:00:00</DateTimeExpiry>
  <DateUpdated>2024-09-30T11:05:03</DateUpdated>
  <DateBirth>0001-01-01T00:00:00</DateBirth>
  <DateTimeJoined>0001-01-01T00:00:00</DateTimeJoined>
  <DateTimeNextRenewal>0001-01-01T00:00:00</DateTimeNextRenewal>
  <DateTimeLastRenewed>0001-01-01T00:00:00</DateTimeLastRenewed>
  <Gender>0</Gender>
  <DoNotPost>false</DoNotPost>
  <DoNotEmail>false</DoNotEmail>
  <DoNotSMS>false</DoNotSMS>
  <DoNotPhone>false</DoNotPhone>
  <ExportCode1 />
  <ExportCode2 />
  <CreditLimit>0</CreditLimit>
  <DiscountLimit>0</DiscountLimit>
  <StopCredit>false</StopCredit>
  <CashOnly>false</CashOnly>
  <ChargeOnly>false</ChargeOnly>
  <UseCaLinkPoints>false</UseCaLinkPoints>
  <UseCaLinkBalance>false</UseCaLinkBalance>
  <UseGroupSettings>true</UseGroupSettings>
  <Comment />
  <OtherName />
  <Street1>8 Collins Street</Street1>
  <Street2 />
  <Street3 />
  <City>Melbourne</City>
  <State>vic</State>
  <Country />
  <PCode>3000</PCode>
  <PhoneHome />
  <PhoneWork />
  <Fax />
  <Mobile>0421255225222</Mobile>
  <Email1st>cris.tip@ymail.com</Email1st>
  <Email2nd />
  <FaceBook />
  <PostalStreet1 />
  <PostalStreet2 />
  <PostalStreet3 />
  <PostalCity />
  <PostalState />
  <PostalCountry />
  <PostalPCode />
  <PointsEarned>38249953</PointsEarned>
  <PointsRedeemed>360000</PointsRedeemed>
  <PointsExpired>500000</PointsExpired>
  <AccountBalance>0</AccountBalance>
  <GrossTurnover>38078</GrossTurnover>
  <NettTurnover>38078</NettTurnover>
  <CurrentDisc>0</CurrentDisc>
  <CountVisits>5</CountVisits>
  <DateTimePOSUsed>2021-01-28T11:06:08</DateTimePOSUsed>
  <PointsEarn>true</PointsEarn>
  <PointsRedeem>true</PointsRedeem>
  <PricingPercent>5000</PricingPercent>
  <PointsPercent>10000</PointsPercent>
  <RedeemPercent>10000</RedeemPercent>
  <TaxTypePlusOne>0</TaxTypePlusOne>
  <MembershipID>0</MembershipID>
  <AddressID d2p1:nil="true" xmlns:d2p1="http://www.w3.org/2001/XMLSchema-instance" />
  <CommentID d2p1:nil="true" xmlns:d2p1="http://www.w3.org/2001/XMLSchema-instance" />
</AccountFull></XMLData>
</Header>
```

## Bepoz API Request Specs

### AccountBalanceGet

```xml
<?xml version="1.0" encoding="UTF-8"?>
<Header>
  <ReqType>AccountBalanceGet</ReqType>
  <Data1>AccountID</Data2>
  <Data6>Gaming Mode: true | false</Data2>
</Header>
```

### AccountFullGet

```xml
<?xml version="1.0" encoding="UTF-8"?>
<Header>
  <ReqType>AccountFullGet</ReqType>
  <Data1>AccountID</Data2>
  <Data2>Account Number</Data2>
  <Data3>Card Number</Data2>
  <Data4>Mobile Number</Data2>
  <Data5>Email</Data5>
</Header>
```

### AccountFind

```xml
<?xml version="1.0" encoding="UTF-8"?>
<Header>
  <ReqType>AccountFind</ReqType>
  <Data1>Email</Data2>
  <Data2>Mobile</Data2>
  <Data3>Card Number</Data2>
  <Data4>Account Number</Data2>
  <Data5></Data5>
</Header>
```

### CreateAccount

```xml
<?xml version="1.0" encoding="UTF-8"?>
<Header>
  <ReqType>CreateAccount</ReqType>
  <Data1>Template number</Data2>
  <Data2>Auto Generate: true | false</Data2>
  <Data3>Account length: between 1-8</Data2>
  <Data4>Account Range: (if length 8) 99000001 - 99999999</Data2>
  <Data5>Allow creating accounts with duplicate email: true | false</Data5>
  <Data6>Allow creating accounts with duplicate mobile: true | false</Data6>
  <ClassName>AccountFull</ClassName>
  <XMLData>
    AccountFull XML object
  </XMLData>
</Header>
```

### UpdateAccount

```xml
<?xml version="1.0" encoding="UTF-8"?>
<Header>
  <ReqType>UpdateAccount</ReqType>
  <Data2>0</Data2>
  <ClassName>AccountFull</ClassName>
  <XMLData>
    AccountFull XML object
  </XMLData>
<AccountFull>
```

## Bepoz API - Payload Examples

### AccountFind

```xml
<?xml version="1.0" encoding="UTF-8"?>
<Header>
  <ReqType>AccountFind</ReqType>
  <Data2>0491570118</Data2>
</Header>
```

### UpdateAccount

```xml
<?xml version="1.0" encoding="UTF-8"?>
<Header>
  <ReqType>UpdateAccount</ReqType>
  <Data2>0</Data2>
  <ClassName>AccountFull</ClassName>
  <XMLData><?xml version="1.0" encoding="UTF-8"?>
<AccountFull>
  <AccountID>23325</AccountID>
  <AccNumber>987456124</AccNumber>
  <CardNumber>987456124</CardNumber>
  <GroupID>23287</GroupID>
  <IsGroup>false</IsGroup>
  <AccountType>0</AccountType>
  <Title></Title>
  <FirstName>Jacky 2</FirstName>
  <LastName>Willy</LastName>
  <Status>0</Status>
  <DateTimeCreated>2024-12-04T11:12:27</DateTimeCreated>
  <DateTimeExpiry>0001-01-01T00:00:00</DateTimeExpiry>
  <DateUpdated>2024-12-04T11:13:15</DateUpdated>
  <DateBirth>0001-01-01T00:00:00</DateBirth>
  <DateTimeJoined>0001-01-01T00:00:00</DateTimeJoined>
  <DateTimeNextRenewal>0001-01-01T00:00:00</DateTimeNextRenewal>
  <DateTimeLastRenewed>0001-01-01T00:00:00</DateTimeLastRenewed>
  <Gender>0</Gender>
  <DoNotPost>true</DoNotPost>
  <DoNotEmail>false</DoNotEmail>
  <DoNotSMS>false</DoNotSMS>
  <DoNotPhone>false</DoNotPhone>
  <ExportCode1></ExportCode1>
  <ExportCode2></ExportCode2>
  <CreditLimit>0</CreditLimit>
  <StopCredit>false</StopCredit>
  <CashOnly>false</CashOnly>
  <ChargeOnly>false</ChargeOnly>
  <UseCALinkPoints>true</UseCALinkPoints>
  <UseCALinkBalance>false</UseCALinkBalance>
  <UseGroupSettings>true</UseGroupSettings>
  <OtherName></OtherName>
  <Street1></Street1>
  <Street2></Street2>
  <Street3></Street3>
  <City></City>
  <State></State>
  <Country></Country>
  <PCode></PCode>
  <PhoneHome></PhoneHome>
  <PhoneWork></PhoneWork>
  <Fax></Fax>
  <Mobile>0491570118</Mobile>
  <Email1st>jacky+Willy2@vectron.com.au</Email1st>
  <Guestmode>false</Guestmode>
  <Email2nd></Email2nd>
  <PostalStreet1></PostalStreet1>
  <PostalStreet2></PostalStreet2>
  <PostalStreet3></PostalStreet3>
  <PostalCity></PostalCity>
  <PostalState></PostalState>
  <PostalCountry></PostalCountry>
  <PostalPCode></PostalPCode>
  <PointsEarned>0</PointsEarned>
  <PointsRedeemed>0</PointsRedeemed>
  <PointsExpired>0</PointsExpired>
  <AccountBalance>0</AccountBalance>
  <GrossTurnover>0</GrossTurnover>
  <NettTurnover>0</NettTurnover>
  <CurrentDisc>0</CurrentDisc>
  <CountVisits>0</CountVisits>
  <DateTimePOSUsed>0001-01-01T00:00:00</DateTimePOSUsed>
  <PointsEarn>true</PointsEarn>
  <PointsRedeem>true</PointsRedeem>
  <PricingPercent>0</PricingPercent>
  <PointsPercent>10000</PointsPercent>
  <RedeemPercent>0</RedeemPercent>
  <TaxTypePlusOne>0</TaxTypePlusOne>
  <MembershipID>0</MembershipID>
</AccountFull>
</XMLData>
</Header>
```

### CreateAccount

```xml
<?xml version="1.0" encoding="UTF-8"?>
<Header>
  <ReqType>CreateAccount</ReqType>
  <Data1>12345</Data1>
  <Data2>1</Data2>
  <Data3>8</Data3>
  <Data4>99000000,99999999</Data4>
  <Data6>1</Data6>
  <ClassName>AccountFull</ClassName>
  <XMLData><?xml version="1.0" encoding="UTF-8"?>
<AccountFull>
  <FirstName>jacky</FirstName>
  <LastName></LastName>
  <Email1st>guest+1733448877795@vectron.com.au</Email1st>
  <Guestmode>true</Guestmode>
  <Mobile>0433175448</Mobile>
  <GroupID>15325</GroupID>
  <UseGroupSettings>1</UseGroupSettings>
  <DoNotEmail>true</DoNotEmail>
  <DoNotSMS>true</DoNotSMS>
  <AccountID>0</AccountID>
</AccountFull>
</XMLData>
</Header>
```

### AccBalanceGet

```xml
<?xml version="1.0" encoding="utf-8"?>
<Header>
  <ReqType>AccBalanceGet</ReqType>
  <ClassName>AccBalance</ClassName>
  <XMLData>﻿<?xml version="1.0" encoding="utf-8"?>
<AccBalance>
  <AccountID>15160</AccountID>
  <AccNumber>99000003</AccNumber>
  <CardNumber />
  <Title />
  <FirstName>Jeremy</FirstName>
  <LastName>Van Ryn</LastName>
  <PointBalance>21200000</PointBalance>
  <AccountBalance>0</AccountBalance>
</AccBalance></XMLData>
</Header>
```

### AccountFind

```xml
<?xml version="1.0" encoding="utf-8"?>
<Header>
  <ReqType>AccountFind</ReqType>
  <Data1>1</Data1>
  <TimeStamp>2024-12-04T11:16:01</TimeStamp>
  <Execution>6</Execution>
  <ClassName>AccountFull</ClassName>
  <XMLData><?xml version="1.0" encoding="utf-8"?>
<AccountFull>
  <AccountID>23325</AccountID>
  <AccNumber>987456124</AccNumber>
  <CardNumber>987456124</CardNumber>
  <GroupID>23287</GroupID>
  <IsGroup>false</IsGroup>
  <AccountType>0</AccountType>
  <Title />
  <FirstName>Jacky 2</FirstName>
  <LastName>Willy</LastName>
  <Status>0</Status>
  <AddressID>9520</AddressID>
  <CommentID>10367</CommentID>
  <DateTimeCreated>2024-12-04T11:12:27</DateTimeCreated>
  <DateTimeExpiry>0001-01-01T00:00:00</DateTimeExpiry>
  <DateUpdated>2024-12-04T11:13:15</DateUpdated>
  <DateBirth>0001-01-01T00:00:00</DateBirth>
  <DateTimeJoined>0001-01-01T00:00:00</DateTimeJoined>
  <DateTimeLastRenewed>0001-01-01T00:00:00</DateTimeLastRenewed>
  <DateTimeNextRenewal>0001-01-01T00:00:00</DateTimeNextRenewal>
  <Gender>0</Gender>
  <DoNotPost>true</DoNotPost>
  <DoNotEmail>false</DoNotEmail>
  <DoNotSMS>false</DoNotSMS>
  <DoNotPhone>false</DoNotPhone>
  <ExportCode1 />
  <ExportCode2 />
  <CreditLimit>0</CreditLimit>
  <StopCredit>false</StopCredit>
  <CashOnly>false</CashOnly>
  <ChargeOnly>false</ChargeOnly>
  <UseCaLinkPoints>true</UseCaLinkPoints>
  <UseCaLinkBalance>false</UseCaLinkBalance>
  <UseGroupSettings>true</UseGroupSettings>
  <OtherName />
  <Street1 />
  <Street2 />
  <Street3 />
  <City />
  <State />
  <Country />
  <PCode />
  <PhoneHome />
  <PhoneWork />
  <Fax />
  <Mobile>0491570118</Mobile>
  <Email1st />
  <Email2nd />
  <FaceBook />
  <PostalStreet1 />
  <PostalStreet2 />
  <PostalStreet3 />
  <PostalCity />
  <PostalState />
  <PostalCountry />
  <PostalPCode />
  <PointsEarned>0</PointsEarned>
  <PointsRedeemed>0</PointsRedeemed>
  <PointsExpired>0</PointsExpired>
  <AccountBalance>0</AccountBalance>
  <GrossTurnover>0</GrossTurnover>
  <NettTurnover>0</NettTurnover>
  <CurrentDisc>0</CurrentDisc>
  <CountVisits>0</CountVisits>
  <DateTimePOSUsed>0001-01-01T00:00:00</DateTimePOSUsed>
  <PointsEarn>true</PointsEarn>
  <PointsRedeem>true</PointsRedeem>
  <PricingPercent>0</PricingPercent>
  <PointsPercent>10000</PointsPercent>
  <RedeemPercent>0</RedeemPercent>
  <TaxTypePlusOne>0</TaxTypePlusOne>
  <MembershipID>0</MembershipID>
  <ImageDataID>0</ImageDataID>
</AccountFull></XMLData>
</Header>

```
