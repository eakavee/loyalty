# Google Wallet

## Prerequisites

- Google Pass Certificate file (json)
- Google Pass Issuer ID

## Pass Design

![Google Wallet Pass Class](/images/wallets/google-generic-pass-class.png)

## Technical specs - TBD

- Create an `Add to Google Wallet` link with JWT Token (`https://pay.google.com/gp/v/save/${token}`)
- Setup callback

## Reference

- https://developers.google.com/wallet/reference/rest/v1/eventticketclass
- [Google Wallet Codelabs](https://g.co/wallet/web-codelab)
- [Google Pass Builder](https://developers.google.com/wallet/generic/resources/pass-builder)
