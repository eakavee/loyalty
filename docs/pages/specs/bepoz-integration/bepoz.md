# POS Integration - Bepoz

## Background

Currently our Loyalty system has built membership system for OOLIO POS, however, when it connects with other POS systems, it is incompatible due to different member structure or flow. To mitigate this issue, we are introducing a new feature called POS Integration. This integration will be specifically built for Bepoz first (and later, it will support other POS systems as well).

## Prerequisites

- Bepoz configuration (which will be retrieved via OOM location API)

## Goal

- Able to communicate with Bepoz System
- Able to do CRU (Create-Read-Update) member in Bepoz via Loyalty

## Non-Goal

- Delete membership from Bepoz will not be covered at this stage
- Earning Rules, earning-point calculation and rewards will not be covered at this stage

## Challenges

1. **Handling any changes to Stored Member**:

   - Bepoz regularly updates their member infos. It means the changes must reflect in Loyalty  System. e.q: every time Bepoz proceed transactions, it updates points on member accordingly.

2. **Designing a Scalable Solution**:

   - The design should be scalable enough to support new POS Brand in the future without requiring major changes.

## Proposed Approach

To begin with, retrieve POS information from OOM service. Once we get the information (e.g Bepoz), use Bepoz stored config from OOM response and create connection to Bepoz

1. when creating member, member info will be passed to Bepoz and create it via Bepoz Account Create API.
2. when updating member, the changes will be passed to Bepoz and update it via Bepoz Account Update API.
3. when retrieving member, the changes will be retrieved via Bepoz Account Get API

## Scalable Solution

1. We provide adapter system in loyalty system. If they use 'Bepoz', we switch adapter to 'Bepoz' mode, and all existing API should work as expected.

## Trigger Events

### Guest Mode / Continue without SignUp

Since our system allowed to have a guest checkout, we need to provide a way where Loyalty system is able to create Guest Bepoz account (create account using GuestGroupId),

User flow:

1. Someone adds items
2. Proceed to checkout
3. Ask for OTP
   1. (newly join): add OTP code, email, name
   2. (existing): add OTP code
4. Proceed the payment WITHOUT pressing 'enroll' button,
5. Ordering-app will call loyalty API to check info in BEPOZ first, create account using 'Guest' group and return AccID
6. the AccountID from API above will be used for exporting

### Normal Mode / Continue with SignUp

These API will be called from Ordering APP and only trigger when user has been enrolled to loyalty system. The enroll button will be displayed when the user was not registered as a member in Bepoz before.

User flow:

1. Someone adds items
2. Proceed to checkout
3. Ask for OTP
   1. (newly join): add OTP code, email, name
   2. (existing): add OTP code
4. Press 'enroll' button before Proceed the payment (call 'Enroll API')
5. Ordering-app will call 'Enroll API (POST)' to move them to 'Normal' member group and return AccID
6. the AccountID from API above will be used for exporting

## API Logic Flow

Background: for those using Bepoz System, a member are allowed to change his / her info from his mobile phone or from POS machine via staff. In order to make data updated in both system, we need to support both ways (revise from mobile and revise from Bepoz)

Affected APIs and behaviors:

1. Retrieve API: (GET) /organization/{orgId}/members/{id}
   - Check whether they have member cache information in loyalty DB
   - if yes, next, check 'mode' from parameter
     - if mode: 'latest', continue to next step >> Get config first from OOM API
     - if mode: 'empty' OR null OR not-exist, return member EOF
   - if no, Get config first from OOM API
   - Call AccountFind Bepoz API (get latest info)
   - AccountFind NotFound: Create Account in Bepoz using Guest Group ID EOF
   - AccountFind Found: continue to next step
   - Call AccBalance API to get latest point balance from Bepoz
   - Map it and return member object

2. Enroll API: (POST) /organization/{orgId}/members/{memberId}/enroll
   - Get config first from OOM API
   - Call AccountFind Bepoz API,
   - AccountFind NotFound: return error EOF
   - AccountFind Found: check what current group ID is
   - if the current group id is Guest group ID, then updateAccount with memberGroupId
   - if not, return error
   - Map it and return member object

3. Update API: (PATCH) /organization/{orgId}/members/{id}
   - Get config first from OOM API
   - call AccountFind Bepoz API
   - AccountFind NotFound: Create Account in Bepoz, map it and return member object EOF
   - AccountFind Found: get AccountFull object
   - Call UpdateAccount API with latest infos from Loyalty
   - Map it and return member object

4. Create API: (POST)/organization/{orgId}/members/
   - Get config first from OOM API
   - call AccountFind Bepoz API
   - AccountFind NotFound: call createAccount API in Bepoz, map it and return member object EOF
   - AccountFind Found: get AccountFull object
   - Map it and return member object

5. Look up API: (POST)/organization/{orgId}/members/
   - Get config first from OOM API
   - call AccountFind Bepoz API
   - AccountFind NotFound: EOF
   - AccountFind Found: get AccountFull object
   - Map it and return member object

6. Retrieve Balance API: (GET) /organization/{orgId}/members/{id}/balance
   - Get config first from OOM API
   - call AccountFind Bepoz API
   - AccountFind NotFound: EOF
   - AccountFind Found: get AccountFull object
   - Call AccBalanceGet API with latest balance from Bepoz
   - Map it and return member object

## Diagrams

Bepoz Account Creation Flow (if Multi Venue)

```mermaid
sequenceDiagram
    Loyalty ->>+ Bepoz (Venue): POST AccountCreate

    Bepoz (Venue)->>+Bepoz (HO): checkAccount()
    alt not exist
        Bepoz (HO)->>Bepoz (HO): createAccount()
    else exist
         Bepoz (HO)->>Bepoz (HO): returnError()

    end

    Bepoz (HO)-->>-Bepoz (Venue): AccountFull | Error
    Bepoz (Venue)-->>-Loyalty: AccountFull | Error
```

High Level Diagram: User Flow Design with Loyalty + Bepoz

```mermaid
flowchart TD
    D[Start] --> D1{User has Loyalty account?}
    D1 --> |NO| D2(Find or Create Loyalty account)
    D2 --> D12{Acc found in Bepoz?}
    D5 --> D4(Retrieve AccID)
    D4 --> D10(End)

    D1 --> |YES| D4(Get AccID for mapped Object)
    D12 --> |NO| D13(Create Bepoz Acc with GuestGroupID)
    D12 --> |YES| D5(return mapped Object)
    D13 --> D5(return mapped Object)
```

Retrieve Member API: (GET)

```mermaid

sequenceDiagram
    OrderingApp ->>+ Loyalty: GET member(memberId, locationId, mode)

    Loyalty->>+Loyalty: checkMode(mode)
    alt mode is empty
        Loyalty->>+Loyalty: loadFromCache(memberId)
        Loyalty-->>-OrderingApp: mappedMember
     end

    Loyalty->>+OOM: GET Locations(orgID)
    OOM-->>-Loyalty: Locations

    Loyalty->>+Loyalty: getPosConfig(Locations)

    Loyalty->>+Bepoz: POST AccountFind(details)
    alt is empty
        Loyalty->>+Loyalty: loadFromCache(memberId)
        Loyalty-->>-OrderingApp: mappedMember
    end

    Bepoz-->>-Loyalty: AccountFull
    Loyalty->>+Loyalty: checkAccountGroupId(AccountFull)
    alt current groupID is member groupID
        Loyalty->>+Bepoz: POST AccountBalanceGet()
        Bepoz-->>-Loyalty: AccountBalance
    end

    Loyalty->>+Loyalty: map(AccountFull + AccountBalance (if exist))
    Loyalty-->>-OrderingApp: mappedMember

```

Retrieve Balance API: (GET)

```mermaid

sequenceDiagram
    OrderingApp ->>+ Loyalty: GET Balance(memberId, locationId)

    Loyalty->>+OOM: GET Locations(orgID)
    OOM-->>-Loyalty: Locations

    Loyalty->>+Loyalty: getPosConfig(Locations)
    Loyalty->>+Bepoz: POST AccountFind(details)

    alt is empty
        Loyalty-->>-OrderingApp: error
    end

    Bepoz-->>-Loyalty: AccountFull
        Loyalty->>+Loyalty: checkAccountGroupId(AccountFull)
    alt current groupID is Guest groupID
        Loyalty-->>-OrderingApp: error
    end

    Loyalty->>+Bepoz: POST AccountBalanceGet()
    Bepoz-->>-Loyalty: AccountBalance
    Loyalty->>+Loyalty: map(AccountFull + AccountBalance)

    Loyalty-->>-OrderingApp: mappedMember
```

Create Member API: (GET)

```mermaid

sequenceDiagram
    OrderingApp ->>+ Loyalty: POST member(info, locationId, mode)

    Loyalty->>+OOM: GET Locations(orgID)
    OOM-->>-Loyalty: Locations

    Loyalty->>+Loyalty: getPosConfig(Locations)

    Loyalty->>+Bepoz: POST AccountFind(details)
    alt is empty
        Loyalty->>+Bepoz: POST AccountCreate() with GuestGroupID
        Bepoz-->>-Loyalty: AccountFull
        Loyalty->>+Loyalty: map(AccountFull)
        Loyalty-->>-OrderingApp: mappedMember
    end

    Bepoz-->>-Loyalty: AccountFull
    Loyalty->>+Loyalty: checkAccountGroupId(AccountFull)
    alt current groupID is member groupID
        Loyalty->>+Bepoz: POST AccountBalanceGet()
        Bepoz-->>-Loyalty: AccountBalance
    end

    Loyalty->>+Loyalty: map(AccountFull + AccountBalance (if exist))
    Loyalty-->>-OrderingApp: mappedMember

```

Enroll API: (POST)

```mermaid

sequenceDiagram
    OrderingApp ->>+ Loyalty: POST enrol(memberId, locationId)

    Loyalty->>+OOM: GET Locations(orgID)
    OOM-->>-Loyalty: Locations

    Loyalty->>+Loyalty: getPosConfig(Locations)
    Loyalty->>+Bepoz: POST AccountFind(details)

    alt is empty
        Loyalty->>+Bepoz: POST AccountCreate() with MemberGroupID
        Bepoz-->>-Loyalty: AccountFull
        Loyalty->>+Loyalty: map(AccountFull)
        Loyalty-->>-OrderingApp: mappedMember
    end

    Bepoz-->>-Loyalty: AccountFull
        Loyalty->>+Loyalty: checkAccountGroupId(AccountFull)
    alt current groupID is Guest groupID
        Loyalty->>+Loyalty: applyMemberGroupId(AccountFull)
        Loyalty->>+Bepoz: POST UpdateAccount(details)
        Bepoz-->>-Loyalty: mappedMember
    end

    Loyalty->>+Bepoz: POST AccountBalanceGet()
    Bepoz-->>-Loyalty: AccountBalance
    Loyalty->>+Loyalty: map(AccountFull + AccountBalance)

    Loyalty-->>-OrderingApp: mappedMember

```

Update Member API (PATCH)

```mermaid

sequenceDiagram
    OrderingApp ->>+ Loyalty: PATCH memberId(locationId)

    Loyalty->>+OOM: GET Locations(orgID)
    OOM-->>-Loyalty: Locations

    Loyalty->>+Loyalty: getPosConfig(Locations)
    Loyalty->>+Bepoz: POST AccountFind(details)

    alt is empty
        Loyalty->>+Bepoz: POST AccountCreate() with MemberGroupID
        Bepoz-->>-Loyalty: AccountFull
        Loyalty->>+Loyalty: map(AccountFull)
        Loyalty-->>-OrderingApp: mappedMember
    end

    Bepoz-->>-Loyalty: AccountFull
    Loyalty->>+Loyalty: applyChanges(AccountFull)
    Loyalty->>+Bepoz: POST UpdateAccount(details)
        Bepoz-->>-Loyalty: AccountFull

    Loyalty-->>-OrderingApp: mappedMember

```

Lookup Member API (GET)

```mermaid

sequenceDiagram
    OrderingApp ->>+ Loyalty: GET lookup(info, locationId)

    Loyalty->>+OOM: GET Locations(orgID)
    OOM-->>-Loyalty: Locations

    Loyalty->>+Loyalty: getPosConfig(Locations)

    Loyalty->>+Bepoz: POST AccountFind(mobile)
    alt accountfind by mobile is empty
    Loyalty->>+Bepoz: POST AccountFind(email)
        alt accountfind by email exists
            Bepoz-->>-Loyalty: AccountFull found by Email
            Loyalty->>+Loyalty: map(AccountFull)
            Loyalty-->>-OrderingApp: mappedMember from AccountFull by Email
        end
        Bepoz-->>-Loyalty: AccountFull found by Mobile
    end

    Loyalty->>+Bepoz: POST AccountFind(email)
    alt accountfind by email  is empty
        Loyalty-->>-OrderingApp: mappedMember from AccountFull by Mobile
    end

    Bepoz-->>-Loyalty: AccountFull
    Loyalty->>+Loyalty: compare(AccountFullByEmail,AccountFullByPhone)
    Loyalty-->>-OrderingApp: mappedMember
```

## Blueprint

```golang

// API (GET): To retrieve member
r.Get("/{memberId}", getMember)

// API (GET): To lookup member
r.Get("/lookup", lookupMember)

// API (GET): To retrieve member balance
r.Get("/{memberId}/balance", getMemberBalance)

// API (POST): To create member
r.Post("/", createAndEnrollMember)

// API (POST): To enroll member
r.Post("/{memberId}/enroll", enrollMember)

// API (PATCH): To update member
r.Patch("/{memberId}", updateMember)


```

```js

export enum EnrollmentSource {
  ...
  BEPOZ = 'Bepoz',
}

```

```golang

// ADAPTER sample

func main() {
	// Initialize sources
	loyaltyDB := &LoyaltyDBSource{}
	externalSystem := &ExternalSystemSource{}

	// Create adapter with primary as LoyaltyDB and backup as External System
	adapter := &MemberAdapter{
		primarySource:   loyaltyDB,
		backupSource:    externalSystem,
		useExternalData: true, // Toggle to switch between sources
	}

	// Simulate API Resolver fetching member data
	member := adapter.GetMember("12345")
	fmt.Printf("Member Data: %+v\n", member)
}

// MemberAdapter decides which data source to use
type MemberAdapter struct {
	primarySource   MemberDataSource
	backupSource    MemberDataSource
	useExternalData bool
}

func (m *MemberAdapter) GetMember(id string) LoyaltyMember {
	if m.useExternalData {
		return m.backupSource.GetMember(id)
	}
	return m.primarySource.GetMember(id)
}

```


## Potential Cases + Solution

1. What happened if they have existing Bepoz accounts, no loyalty account?

   - if they have same account details e.g: firstname, lastname, mobile and email; we grab the other information from bepoz e.g: account id, account number, card number, balance and store it in loyalty db
   - if they have mismatched details: then we let customer to confirm whether they want to update information or rewrite information

2. What happened if there is an error from Bepoz?

   - if no bepoz connection, syncing will not be possible, return cache instead.
   - if error occurs during accountCreate / accountUpdate due incorrect config, syncing will not be possible
   - we need to log any error.

3. what if many bepoz sources connected to single loyalty? (different HO)

   - Currently not supported. They need to setup different loyalty system

## Known Issues

1. Bepoz connectivity will affect the core performance (e.g takes 300ms ~ 5sec)
2. No webhook solution for loyalty + Bepoz
3. For Schedule Order, earning Point calculation is pending.
