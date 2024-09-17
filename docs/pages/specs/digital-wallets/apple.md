# Apple Wallet

## Prerequisites

- Apple Pass Type Identifier
- Apple Team Identifier
- Apple Pass Certificate File (p12)
- Apple Pass Certificate password

## Pass Design

- On Mobile

![Apple Wallet Layout](/images/wallets/apple-pass-layout.png)

- On Apple Watch
  ![Apple Wallet Watch Layout](/images/wallets/apple-pass-watch-layout.png)

| **Field**                   | **Layout Area**           | **Use to Provide…**                                                                     |
| :-------------------------- | :------------------------ | :-------------------------------------------------------------------------------------- |
| **Header**                  | Essential                 | Critical information that needs to remain visible when the pass is collapsed in Wallet. |
| **Primary**                 | Primary                   | Important information that helps people use the pass.                                   |
| **Secondary and Auxiliary** | Secondary and Auxiliary   | Useful information that people might not need every time they use the pass.             |
| **Codes**                   | Codes and optional footer | Barcodes, QR codes... information used for scanning.                                    |
| **Back**                    | Not shown in diagram      | Supplemental details that don’t need to be on the pass front.                           |

## Flow

### Overview

![Apple Overview](/images/wallets/apple-wallet-overview.png)

### Build the pass

- **Endpoint**: `GET /{orgId}/member/{memberId}/wallet-passes/apple/generate`
- **Purpose**: Create an API that generates the `.pkpass` file.
- **Includes**:

  ```markdown
  /loyalty-example.pkpass
  ├── icon.png
  ├── logo.png
  ├── manifest.json
  ├── pass.json
  ├── strip.png
  ├── signature
  ```

  - `icon.png`: The pass icon that represents the pass in Apple Wallet ( 29x29 pixel).
  - `logo.png`: The program logo, typically 160x50 pixels, used for branding purposes.
  - `manifest.json`: Contains SHA-1 hashes of all files.
  - `pass.json`: The server generates with the provided information such as colors, barcode, and other essential fields.
    We need also put our `webServiceURL` and `authenticationToken` in here for authorizing request from Apple server.
  - `signature`: A cryptographic signature that verifies the integrity of the pass files. This is generated using your Pass Type Certificate and Apple’s WWDR certificate.
  - `strip.png`: The program banner.

Sign the `manifest.json` with the Pass Type Certificate and package everything into a `.pkpass` file.
Make sure to use the correct MIME type `application/vnd.apple.pkpass`

- **Steps**

  1. The member clicks `Add to Apple Wallet`
  2. The server generate the `.pkpass` file.
  3. The pass will be opened in preview mode to let member _Add_ the pass to their Apple Wallet or _Open_ the pass for more details.

### Register a Pass

- **Endpoint**: `POST /wallet-passes/passes/{passTypeIdentifier}/{serialNumber}`
- **Purpose**: Register the pass with Apple Wallet.
- **Steps**:

  1. In Preview mode, the member decide to _Add_ the pass.
  2. The pass is now associated with the device, and Apple’s servers register the device for future updates.

  ![Apple Overview](/images/wallets/apple-register-pass.png)

  | **Field**                   | **Type**     | **Description**                                                                                                                                            |
  | --------------------------- | ------------ | ---------------------------------------------------------------------------------------------------------------------------------------------------------- |
  | **deviceLibraryIdentifier** | String       | A unique identifier for the iOS device that is registering the pass. It is used to uniquely identify the device for future updates and push notifications. |
  | **passTypeIdentifier**      | String       | A string that identifies the pass type. It matches the `passTypeIdentifier` in the `pass.json` file (e.g., "pass.com.example.yourpass").                   |
  | **serialNumber**            | String       | The unique serial number of the pass. This matches the `serialNumber` field in the `pass.json` file.                                                       |
  | **pushToken**               | String       | The device's push notification token, which allows the server to send push notifications for pass updates.                                                 |
  | **authenticationToken**     | String       | A token that authenticates the registration request. This token was generated when the pass was created and is included in the `pass.json` file.           |
  | **webServiceURL**           | URL (String) | The URL to which registration, update, and unregistration requests are sent. This is specified in the `pass.json` file.                                    |

### Unregister a Pass

- **Endpoint**: `DELETE /wallet-passes/passes/{passTypeIdentifier}/{serialNumber}`
- **Purpose**: Remove the pass from the Apple Wallet and stop sending updates.
- **Steps**:
  1. The user can manually remove the pass from Apple Wallet on their device.
  2. When the pass is removed, the device is automatically unregistered from updates.

![Apple Overview](/images/wallets/apple-unregister-pass.png)

### Send a Push Notification

![Apple Overview](/images/wallets/apple-push-notification.png)

- **Endpoints**: `POST https://api.push.apple.com/3/device/{pushToken}`
- **Purpose**: Send a push notification to a registered device to indicate that there's an updated pass.
- **Steps**:

  - Find the registered devices for the updated pass.
  - Create and send a push notification for each registered device. The notification uses the same certificate and private key that the creator of the pass used to sign the original, the push token registered by the device, and an empty JSON dictionary for the payload.
  - Delete a device if the Apple Push Notification service (APNs) returns an error that the push token is invalid.

### Return the Updated Passes

- **Endpoints**: `GET /wallet-passes/devices/{deviceLibraryIdentifier}/registrations/{passTypeIdentifier}`
- **Purpose**: A device that receives the push notification requests a list of serial numbers for updated passes. The server sends the serial numbers for updated passes.

![Apple Overview](/images/wallets/apple-return-and-update-pass.png)

### Update a Pass

- **Endpoint**: `GET /wallet-passes/passes/{passTypeIdentifier}/{serialNumber}`
- **Purpose**: Updating the pass involves several steps for both your server and the client device that contains the pass:
  - The server sends a push notification to the device.
  - The device requests the serial numbers for updated passes.
  - The server sends the serial numbers for the updated passes.
  - The device requests a specific pass.
  - The server sends the updated pass.

## Reference

- [Create, distribute, and update passes for the Wallet app.](https://developer.apple.com/documentation/walletpasses)
- [Contactless experiences](https://developer.apple.com/wallet/loyalty-passes/#contactless-experiences)
