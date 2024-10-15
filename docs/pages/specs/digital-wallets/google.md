# Google Wallet

## Prerequisites

- Google Pass Certificate file (json)
- Google Pass Issuer ID

**Steps**:

1. Create a service account from [Google Console](https://console.cloud.google.com/iam-admin/serviceaccounts?project=tough-mechanic-438201-u2), a new email will be created with format: `{name}@{project_id}.iam.gserviceaccount.com`.
2. Grant permission to the service account we just added.
3. Create a new key (JSON) and store it on local/secret manager.
4. Invite user who is created (1) in [Pay & Wallet Console](https://pay.google.com/business/console/users/BCR2DN4T7TN2XWS2) with access level `Developer`.

## Pass Design

![Google Wallet Pass Class](/images/wallets/google-generic-pass-class.png)

| **Field**               | **Use to Provide…**                                                                   |
| ----------------------- | ------------------------------------------------------------------------------------- |
| **Logo**                | The organization's logo, used for branding and visual identity of the pass.           |
| **Card Title**          | The main title of the pass, typically summarizing the purpose of the pass.            |
| **Subheader**           | Supporting information below the main title, offering additional context or details.  |
| **Header**              | Key information that is prominently displayed to summarize the pass’s purpose.        |
| **Barcode**             | A scannable barcode or QR code for entry, identification, or redemption.              |
| **Hero Image**          | A large image that visually represents the pass, enhancing the branding.              |
| **Class Template Info** | Information related to the class of the pass, defining attributes like type or value. |
| **Secondary Fields**    | Optional fields for extra information that users may find helpful.                    |

### Overview

![Google Overview](/images/wallets/google-wallet-overview.png)

### Build the pass

Building a pass consist of some important steps:

- Building a Pass Class: this class represents the pass most basic and general information, like: Pass name, logo, image,...
- Building a Pass Object: this is the important piece that holds the user's actual pass data, like: Loyalty balance, rewards,...
- And a link to the created pass: this helps the device to fulfill it's pass preview and add process, by pointing it to the correct pass that was created on Google cloud service

And to do the above, we can leverage on Google provided SDK, with more references and samples can be found here:

- [Wallet objects API](https://github.com/googleapis/google-api-go-client/tree/main/walletobjects/v1)
- [Simple integration sample](https://github.com/google-wallet/rest-samples/blob/main/go/README.md)

#### Create a Pass Class

A Passes Class defines a set of properties that are common across multiple passes, similar to a template in JSON format.

We can use the [GenericclassInsertCall](https://pkg.go.dev/google.golang.org/api/walletobjects/v1#GenericclassInsertCall) method on the Go library for creating a class.

If we need to update an existing Pass Class, we can use the [GenericclassUpdateCall](https://pkg.go.dev/google.golang.org/api/walletobjects/v1#GenericclassUpdateCall) method.

<details>
  <summary>Show example Pass Class</summary>

```json
{
  "id": "ISSUER_ID.EVENT_CLASS_ID",
  "issuerName": "[TEST ONLY] Heraldic Event",
  "localizedIssuerName": {
    "defaultValue": {
      "language": "en-US",
      "value": "[TEST ONLY] Heraldic Event"
    }
  },
  "logo": {
    "sourceUri": {
      "uri": "https://images.unsplash.com/photo-1475721027785-f74eccf877e2?ixlib=rb-4.0.3&ixid=MnwxMjA3fDB8MHxwaG90by1wYWdlfHx8fGVufDB8fHx8&auto=format&fit=crop&w=660&h=660"
    },
    "contentDescription": {
      "defaultValue": {
        "language": "en-US",
        "value": "LOGO_IMAGE_DESCRIPTION"
      }
    }
  },
  "eventName": {
    "defaultValue": {
      "language": "en-US",
      "value": "Google Live"
    }
  },
  "venue": {
    "name": {
      "defaultValue": {
        "language": "en-US",
        "value": "Shoreline Amphitheater"
      }
    },
    "address": {
      "defaultValue": {
        "language": "en-US",
        "value": "ADDRESS_OF_THE_VENUE"
      }
    }
  },
  "dateTime": {
    "start": "2023-04-12T11:30"
  },
  "reviewStatus": "UNDER_REVIEW",
  "hexBackgroundColor": "#264750",
  "heroImage": {
    "sourceUri": {
      "uri": "https://images.unsplash.com/photo-1501281668745-f7f57925c3b4?ixlib=rb-4.0.3&ixid=MnwxMjA3fDB8MHxwaG90by1wYWdlfHx8fGVufDB8fHx8&auto=format&fit=crop&w=1032&h=336"
    },
    "contentDescription": {
      "defaultValue": {
        "language": "en-US",
        "value": "HERO_IMAGE_DESCRIPTION"
      }
    }
  }
}
```

</details>

#### Create a Pass Object

A Passes Object defines the properties of a unique pass that will be issued to a specific user.

When a Passes Object is created, the Google Wallet API stores a new pass and associates it with our Issuer account. This stored pass is a combination of the unique properties of the Passes Object and the template properties of the associated Passes Class.

We must also assign each Passes Object a unique ID, which is used to reference it when issuing a pass.

**Reference**:

We can use method [GenericobjectInsertCall](https://pkg.go.dev/google.golang.org/api/walletobjects/v1#GenericobjectInsertCall) on the Go library for creating an object.

And [GenericobjectUpdateCall](https://pkg.go.dev/google.golang.org/api/walletobjects/v1#GenericobjectUpdateCall) for updating an object.

<details>
  <summary>Show example Pass Object</summary>

```json
{
  "id": "ISSUER_ID.OBJECT_ID",
  "classId": "ISSUER_ID.EVENT_CLASS_ID",
  "state": "ACTIVE",
  "seatInfo": {
    "seat": {
      "defaultValue": {
        "language": "en-us",
        "value": "5"
      }
    },
    "row": {
      "defaultValue": {
        "language": "en-us",
        "value": "G"
      }
    },
    "section": {
      "defaultValue": {
        "language": "en-us",
        "value": "40"
      }
    },
    "gate": {
      "defaultValue": {
        "language": "en-us",
        "value": "3A"
      }
    }
  },
  "barcode": {
    "type": "QR_CODE",
    "value": "BARCODE_VALUE",
    "alternateText": ""
  }
}
```

</details>

#### Link the pass to user's device

With the pass class and object now created, the remaining part is to link it from the cloud to user's device, by:

Create an `Add to Google Wallet` link with JWT Token (`https://pay.google.com/gp/v/save/${token}`)

- **Endpoint**: `GET /google-wallet/{orgId}/member/{memberId}/pass` (could be a redirect?)
- **Purpose**: When user clicks the 'Add to Google Wallet' button, it will take user to the in-device pass preview and add flow.

### Add and delete callback

- **Endpoint**: `POST /google-wallet/organization/{orgId}/members/{memberId}/callback`
- **Purpose**: Add/Remove the pass from the Google Wallet and stop sending updates.
- **Steps**:

  1. The user can manually add/remove the pass to/from Google Wallet on their device.
  2. When the pass is removed/added, this endpoint is called so that we can acknowledge the add/remove procedures.
  3. Based on the payload, we can proceed to store/update/delete devices' information accordingly

## Store Information

### Member's Pass

| **Attribute** | **Value**                                                         | **Usage**                                                                                                                                           |
| ------------- | ----------------------------------------------------------------- | --------------------------------------------------------------------------------------------------------------------------------------------------- |
| `pk`          | `org#{orgId}`                                                     | Query all passes by organization                                                                                                                    |
| `sk`          | `member#{memberId}#googlepass#membercard`                         | Query member pass                                                                                                                                   |
| `gs1pk`       | `googleissuer#{issuerId}`                                         | Get all passes by issuer (cross orgs)                                                                                                               |
| `gs1sk`       | `org#{orgId}#member#{memberId}#class#{classId}#object#{objectId}` | Get pass by class and object                                                                                                                        |
| `classId`     | `{generated unique string}`                                       | A unique identifier for the class template, which defines the pass’s type and the attributes associated with that type.                             |
| `objectId`    | `{generated unique string}`                                       | A unique identifier for the specific instance of the pass, combining the issuer ID with an object ID to ensure each pass is distinct and trackable. |
| `createdAt`   | `{unix timestamp of creation}`                                    | The Unix timestamp of when the device was created (for debugging purposes)                                                                          |
| `updatedAt`   | `{unix timestamp of updation}`                                    | The Unix timestamp of when the device was updated (for debugging purposes)                                                                          |

## Reference

- [Google Wallet Codelabs](https://g.co/wallet/web-codelab)
- [Google Pass Builder](https://developers.google.com/wallet/generic/resources/pass-builder)
