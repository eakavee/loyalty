# @oolio/loyalty-management-service

## 0.3.48

### Patch Changes

- [#561](https://github.com/oolio-group/loyalty/pull/561) [`f23fe5e`](https://github.com/oolio-group/loyalty/commit/f23fe5ef988ecc0e1938b55feccdb07fe7c59c28) Thanks [@tai-le-oolio](https://github.com/tai-le-oolio)! - - feat(event-handler): find and process `ON_ACCOUNT` events, others event early exist
  - feat(service): add audit log for `ON_ACCOUNT` events
  - feat(service): mark `SIGN_UP` rewards as claimed with `orderClaimedId` when `ON_ACCOUNT`, add `activities`
  - feat(service): retrieve marked claimed rewards calculate points when `ORDER_COMPLETED`

## 0.3.47

### Patch Changes

- [#560](https://github.com/oolio-group/loyalty/pull/560) [`49f1cf8`](https://github.com/oolio-group/loyalty/commit/49f1cf8f7075845e7171b5de552118cee40ed6a9) Thanks [@adityanagar10](https://github.com/adityanagar10)! - feat: add support to earn points on variant products

## 0.3.46

### Patch Changes

- [#558](https://github.com/oolio-group/loyalty/pull/558) [`ca13a8e`](https://github.com/oolio-group/loyalty/commit/ca13a8e2d87c9b3f4715f9f7ea8b5ec3f5399c7a) Thanks [@tai-le-oolio](https://github.com/tai-le-oolio)! - - Add on account event handle
  - Claim member reward when meet condition

## 0.3.45

### Patch Changes

- [#556](https://github.com/oolio-group/loyalty/pull/556) [`742d19a`](https://github.com/oolio-group/loyalty/commit/742d19a930d6469fe83dc8fb9fe796b7930f5e34) Thanks [@Santosh1608](https://github.com/Santosh1608)! - chore: bulk members api to fix on-account issue

## 0.3.44

### Patch Changes

- [#550](https://github.com/oolio-group/loyalty/pull/550) [`af89d5b`](https://github.com/oolio-group/loyalty/commit/af89d5b3df1ffe04ddd8a94bb0abe61b167f24fe) Thanks [@tai-le-oolio](https://github.com/tai-le-oolio)! - fix: redemption not return saved items after save

## 0.3.43

### Patch Changes

- [#547](https://github.com/oolio-group/loyalty/pull/547) [`8ed8e90`](https://github.com/oolio-group/loyalty/commit/8ed8e900d14049009bf5b81cd794fbd443f03998) Thanks [@tai-le-oolio](https://github.com/tai-le-oolio)! - Fix: fetch correct org redeem rules
  Fix: get redemtions after save to DB

## 0.3.42

### Patch Changes

- [#545](https://github.com/oolio-group/loyalty/pull/545) [`3cbd43e`](https://github.com/oolio-group/loyalty/commit/3cbd43eacf711f2583bedc09a633fb82d9aa5373) Thanks [@tai-le-oolio](https://github.com/tai-le-oolio)! - Add all redemption items in LoyaltyRules
  Add redeemed items details to Outcome

## 0.3.41

### Patch Changes

- [#543](https://github.com/oolio-group/loyalty/pull/543) [`06c2e4c`](https://github.com/oolio-group/loyalty/commit/06c2e4cf433a761c3265878cdb5a4443e863ca80) Thanks [@tai-le-oolio](https://github.com/tai-le-oolio)! - Add loyalty earned rules that apply to org and location to audit entry

## 0.3.40

### Patch Changes

- [#540](https://github.com/oolio-group/loyalty/pull/540) [`3f6b553`](https://github.com/oolio-group/loyalty/commit/3f6b553aab639489d1e24d86f7dbaa3b9bfc5586) Thanks [@tai-le-oolio](https://github.com/tai-le-oolio)! - Changed PK and SK string formats to use "#" instead of "/" as delimiter

## 0.3.39

### Patch Changes

- [#537](https://github.com/oolio-group/loyalty/pull/537) [`5b43d3b`](https://github.com/oolio-group/loyalty/commit/5b43d3b61d92dc65c56abe7cd87d881e15e8e14e) Thanks [@tai-le-oolio](https://github.com/tai-le-oolio)! - Add tracking reward details

## 0.3.38

### Patch Changes

- [#532](https://github.com/oolio-group/loyalty/pull/532) [`c921b91`](https://github.com/oolio-group/loyalty/commit/c921b917c544a096380613304a34eac2895aa228) Thanks [@adityanagar10](https://github.com/adityanagar10)! - chore: remove stray logs

- [#534](https://github.com/oolio-group/loyalty/pull/534) [`bf62254`](https://github.com/oolio-group/loyalty/commit/bf62254cb8f775d5c15cdb45046907593e10d105) Thanks [@adityanagar10](https://github.com/adityanagar10)! - feat: add support for lookup using member code

## 0.3.37

### Patch Changes

- [#530](https://github.com/oolio-group/loyalty/pull/530) [`0f578a4`](https://github.com/oolio-group/loyalty/commit/0f578a4e74e1450a59cd1f3c05c3208508f31e4e) Thanks [@adityanagar10](https://github.com/adityanagar10)! - feat: return groups on update

## 0.3.36

### Patch Changes

- [#523](https://github.com/oolio-group/loyalty/pull/523) [`67f32a8`](https://github.com/oolio-group/loyalty/commit/67f32a83237538c3083433b3b93d1a7a370aeeb7) Thanks [@ls-rajan-rauniyar](https://github.com/ls-rajan-rauniyar)! - added logging

## 0.3.35

### Patch Changes

- [#512](https://github.com/oolio-group/loyalty/pull/512) [`6ee1c95`](https://github.com/oolio-group/loyalty/commit/6ee1c95361981cde7ba43d923ebc50d88f64a640) Thanks [@adityanagar10](https://github.com/adityanagar10)! - feat: customer directory

## 0.3.34

### Patch Changes

- [#513](https://github.com/oolio-group/loyalty/pull/513) [`df5fb2a`](https://github.com/oolio-group/loyalty/commit/df5fb2ad92e741fcbf6e2bdbae3ef1af04f7a98b) Thanks [@wllm-alx](https://github.com/wllm-alx)! - feat: [OSO-1003] Account verification for Bepoz Integration with Online order

## 0.3.33

### Patch Changes

- [#510](https://github.com/oolio-group/loyalty/pull/510) [`c4a4620`](https://github.com/oolio-group/loyalty/commit/c4a4620995d3353114b315aca57af8a87326f0af) Thanks [@theoxtillpos](https://github.com/theoxtillpos)! - fix: nil pointer reference on zero points earned

  - Add mechanism to rollback balance on panic

## 0.3.32

### Patch Changes

- [#507](https://github.com/oolio-group/loyalty/pull/507) [`b797b31`](https://github.com/oolio-group/loyalty/commit/b797b310d88b33bdecebc1265bc58432186fab96) Thanks [@theoxtillpos](https://github.com/theoxtillpos)! - chore: get rid of empty slice error in bulkGetMembersBalance

## 0.3.31

### Patch Changes

- [#505](https://github.com/oolio-group/loyalty/pull/505) [`3400759`](https://github.com/oolio-group/loyalty/commit/340075973a6f96dd18eb8c50c00cc5497e104080) Thanks [@theoxtillpos](https://github.com/theoxtillpos)! - chore: enhance logging for data lake workflow processing

## 0.3.30

### Patch Changes

- [#502](https://github.com/oolio-group/loyalty/pull/502) [`0a97424`](https://github.com/oolio-group/loyalty/commit/0a9742462c9853e7f7d28ea0fdad8319b4f5029f) Thanks [@theoxtillpos](https://github.com/theoxtillpos)! - feat: decompose data collector pipeline from main event handler logic

## 0.3.29

### Patch Changes

- [#500](https://github.com/oolio-group/loyalty/pull/500) [`fb083f8`](https://github.com/oolio-group/loyalty/commit/fb083f8b6b32ede2127830af26174675874bca23) Thanks [@theoxtillpos](https://github.com/theoxtillpos)! - fix: nil pointer reference for event type, causing missing activities

## 0.3.28

### Patch Changes

- [#493](https://github.com/oolio-group/loyalty/pull/493) [`17cdcdd`](https://github.com/oolio-group/loyalty/commit/17cdcddde86362b2b5f0ee9bba3f936b8e05c1b3) Thanks [@wllm-alx](https://github.com/wllm-alx)! - refactor: [Bepoz] add phone sanitize before creating, updating, searching

## 0.3.27

### Patch Changes

- [#491](https://github.com/oolio-group/loyalty/pull/491) [`402d7a4`](https://github.com/oolio-group/loyalty/commit/402d7a40353fd1e28fa22a2fa362fc8380a86156) Thanks [@wllm-alx](https://github.com/wllm-alx)! - fix: remove unnecessary error return in getProvider method

## 0.3.26

### Patch Changes

- [`5e12dea`](https://github.com/oolio-group/loyalty/commit/5e12dead5053699a2b38f1a7e37b73dad308c253) Thanks [@theoxtillpos](https://github.com/theoxtillpos)! - chore: remove member-reward association for non-event-based rewards

## 0.3.25

### Patch Changes

- [#474](https://github.com/oolio-group/loyalty/pull/474) [`303e7fc`](https://github.com/oolio-group/loyalty/commit/303e7fc5177e71b6a21cf2ca8cdcb8ea12b51b68) Thanks [@theoxtillpos](https://github.com/theoxtillpos)! - feat(data-lake): collect unlock events for event-based reward (signup/birthday)

## 0.3.24

### Patch Changes

- [#385](https://github.com/oolio-group/loyalty/pull/385) [`ec69a57`](https://github.com/oolio-group/loyalty/commit/ec69a57de1ba75138171df6a9e84127b30dccd19) Thanks [@wllm-alx](https://github.com/wllm-alx)! - feat: add bepoz integration

## 0.3.23

### Patch Changes

- [#462](https://github.com/oolio-group/loyalty/pull/462) [`66a0a92`](https://github.com/oolio-group/loyalty/commit/66a0a926af325e04202e6d74d14ed8b23a9264c1) Thanks [@theoxtillpos](https://github.com/theoxtillpos)! - fix: total sales in order always return whole numbers

- [#459](https://github.com/oolio-group/loyalty/pull/459) [`b03e85a`](https://github.com/oolio-group/loyalty/commit/b03e85a0c461d8a79363ddad0dda6fe131864f88) Thanks [@vantruong1810](https://github.com/vantruong1810)! - fix: improve org task retrieval by updating gsi1sk with execution time for precise latest record

## 0.3.22

### Patch Changes

- [#456](https://github.com/oolio-group/loyalty/pull/456) [`5043920`](https://github.com/oolio-group/loyalty/commit/5043920a46ba91706206fe4195c4ff79ff998531) Thanks [@theoxtillpos](https://github.com/theoxtillpos)! - fix: null pointer reference in data lake upload

## 0.3.21

### Patch Changes

- [`d2cbaa8`](https://github.com/oolio-group/loyalty/commit/d2cbaa80bee780a6bd1fe88d85846c7cd5ccd259) Thanks [@theoxtillpos](https://github.com/theoxtillpos)! - chore(datalake): add order type to payload

## 0.3.20

### Patch Changes

- [#453](https://github.com/oolio-group/loyalty/pull/453) [`4d31e58`](https://github.com/oolio-group/loyalty/commit/4d31e581cce669ee3ce4cfaf7a34835b036a65ba) Thanks [@theoxtillpos](https://github.com/theoxtillpos)! - feat: enrich and add store name + partner name in datalake upload

## 0.3.19

### Patch Changes

- [#450](https://github.com/oolio-group/loyalty/pull/450) [`db9be1c`](https://github.com/oolio-group/loyalty/commit/db9be1ca5e913610ed458522bea84aa2c683c45c) Thanks [@vantruong1810](https://github.com/vantruong1810)! - fix: correct birthday reward period time use current year

## 0.3.18

### Patch Changes

- [#447](https://github.com/oolio-group/loyalty/pull/447) [`65f275e`](https://github.com/oolio-group/loyalty/commit/65f275eb919d4f77f1ebbb44c568ebd511dfe477) Thanks [@adityanagar10](https://github.com/adityanagar10)! - fix(loyalty-management-service): return member body for already enrolled members

## 0.3.17

### Patch Changes

- [#420](https://github.com/oolio-group/loyalty/pull/420) [`55717b7`](https://github.com/oolio-group/loyalty/commit/55717b7926177800958366543ee4dad637f0b32d) Thanks [@adityanagar10](https://github.com/adityanagar10)! - feat: loyalty insights data collector

## 0.3.16

### Patch Changes

- [#434](https://github.com/oolio-group/loyalty/pull/434) [`0807911`](https://github.com/oolio-group/loyalty/commit/0807911c8b4079f0c4be345b92316e2e24d3016a) Thanks [@vantruong1810](https://github.com/vantruong1810)! - feat: handle birthday reward limit options

- [#443](https://github.com/oolio-group/loyalty/pull/443) [`ea8d182`](https://github.com/oolio-group/loyalty/commit/ea8d1822dc113b5978f8518669b4b9b6c2e87b40) Thanks [@vantruong1810](https://github.com/vantruong1810)! - feat: add birthday reward unlock activity

## 0.3.15

### Patch Changes

- [`2811b53`](https://github.com/oolio-group/loyalty/commit/2811b53d32cd8bb4cf811e905b48ef1b5967e8aa) Thanks [@theoxtillpos](https://github.com/theoxtillpos)! - fix: programs are created with inactive reward

## 0.3.14

### Patch Changes

- [#436](https://github.com/oolio-group/loyalty/pull/436) [`6b77431`](https://github.com/oolio-group/loyalty/commit/6b77431104b6b657e8d448318262f0fbebf4396a) Thanks [@vantruong1810](https://github.com/vantruong1810)! - feat: add organizations keys during create program

## 0.3.13

### Patch Changes

- [#432](https://github.com/oolio-group/loyalty/pull/432) [`5aecf14`](https://github.com/oolio-group/loyalty/commit/5aecf146238a983a89992415d77216ccfc10b0ed) Thanks [@vantruong1810](https://github.com/vantruong1810)! - fix: do not send unlock signup reward email after dilisted and re-enroll member

## 0.3.12

### Patch Changes

- [#429](https://github.com/oolio-group/loyalty/pull/429) [`61d7b55`](https://github.com/oolio-group/loyalty/commit/61d7b55951f409bccb22cf710b86bba9fc5787ff) Thanks [@vantruong1810](https://github.com/vantruong1810)! - fix: do not return disable reward rules

## 0.3.11

### Patch Changes

- [#421](https://github.com/oolio-group/loyalty/pull/421) [`c562a94`](https://github.com/oolio-group/loyalty/commit/c562a9433a7fc441ef6ec578c48ba084e5ab4595) Thanks [@vantruong1810](https://github.com/vantruong1810)! - chore: add more logging to birthday worker

## 0.3.10

### Patch Changes

- [#423](https://github.com/oolio-group/loyalty/pull/423) [`87736ee`](https://github.com/oolio-group/loyalty/commit/87736eea4cbdefca9797e54fe9c29681195cdef6) Thanks [@vantruong1810](https://github.com/vantruong1810)! - feat: support optional expiry date for member rewards

## 0.3.9

### Patch Changes

- [#319](https://github.com/oolio-group/loyalty/pull/319) [`db36324`](https://github.com/oolio-group/loyalty/commit/db36324c3b82043cd829080f0609ec20d48d128d) Thanks [@vantruong1810](https://github.com/vantruong1810)! - feat: add birthday rewards settings

## 0.3.8

### Patch Changes

- [#406](https://github.com/oolio-group/loyalty/pull/406) [`6199c19`](https://github.com/oolio-group/loyalty/commit/6199c19fa22070537f34390a28b3bdd146fc235d) Thanks [@theoxtillpos](https://github.com/theoxtillpos)! - chore: gracefully shutdown event broker

## 0.3.7

### Patch Changes

- [#401](https://github.com/oolio-group/loyalty/pull/401) [`4388503`](https://github.com/oolio-group/loyalty/commit/4388503ee08606ba4dc8cca4e2ffa8aa716f693d) Thanks [@theoxtillpos](https://github.com/theoxtillpos)! - fix: handle the case where birthday is checked by eom cron

- [#402](https://github.com/oolio-group/loyalty/pull/402) [`10140c6`](https://github.com/oolio-group/loyalty/commit/10140c674e0a6dcf4b11bee283f85ce5dae38937) Thanks [@theoxtillpos](https://github.com/theoxtillpos)! - fix: exclude EventType.NONE from reward claim procedure

## 0.3.6

### Patch Changes

- [#395](https://github.com/oolio-group/loyalty/pull/395) [`4a87926`](https://github.com/oolio-group/loyalty/commit/4a87926304b98e87adebd22c08d721d1b4a7f00d) Thanks [@theoxtillpos](https://github.com/theoxtillpos)! - fix: mark birthday reward as claimed on redeemed

## 0.3.5

### Patch Changes

- [#391](https://github.com/oolio-group/loyalty/pull/391) [`df905d9`](https://github.com/oolio-group/loyalty/commit/df905d90265e3700dc108820d5b1f888f0bdcc6d) Thanks [@theoxtillpos](https://github.com/theoxtillpos)! - feat: add the ability to look up member by phone or email

- [#393](https://github.com/oolio-group/loyalty/pull/393) [`e63bcf9`](https://github.com/oolio-group/loyalty/commit/e63bcf9c132a9ccd41de865bab09d0177282c22b) Thanks [@theoxtillpos](https://github.com/theoxtillpos)! - fix: properly render status code for error responses

## 0.3.4

### Patch Changes

- [#381](https://github.com/oolio-group/loyalty/pull/381) [`117c5c3`](https://github.com/oolio-group/loyalty/commit/117c5c367649fe2ceb439c5f4459049bde642507) Thanks [@vantruong1810](https://github.com/vantruong1810)! - fix: correct unlocking birthday reward eligibility condition
  - feat: get member task within current month

## 0.3.3

### Patch Changes

- [#374](https://github.com/oolio-group/loyalty/pull/374) [`35bb157`](https://github.com/oolio-group/loyalty/commit/35bb15772c867851ac9ee020b631fd608834ae6b) Thanks [@vantruong1810](https://github.com/vantruong1810)! - feat: handle re-enabling birthday reward feature

## 0.3.2

### Patch Changes

- [#369](https://github.com/oolio-group/loyalty/pull/369) [`40ae545`](https://github.com/oolio-group/loyalty/commit/40ae5451c0cb53b2c739cc3e702ea95deb095efb) Thanks [@theoxtillpos](https://github.com/theoxtillpos)! - fix: handle expiration for birthday reward

- [#368](https://github.com/oolio-group/loyalty/pull/368) [`0588355`](https://github.com/oolio-group/loyalty/commit/0588355f95472fffab766e7fbd8d7e1caa14d1b0) Thanks [@vantruong1810](https://github.com/vantruong1810)! - feat: handle create/update birthday reward rule

## 0.3.1

### Patch Changes

- [#366](https://github.com/oolio-group/loyalty/pull/366) [`9342606`](https://github.com/oolio-group/loyalty/commit/93426067973659062e3def5edd6bf9ee9d169281) Thanks [@theoxtillpos](https://github.com/theoxtillpos)! - fix: rely on event streaming for retries

## 0.3.0

### Minor Changes

- [#355](https://github.com/oolio-group/loyalty/pull/355) [`9ac8398`](https://github.com/oolio-group/loyalty/commit/9ac83983c5e19f668454b8b069f4bc949ba116bf) Thanks [@adityanagar10](https://github.com/adityanagar10)! - feat(loyalty-management-service): exclude surcharges and tips from points earned calculation

## 0.2.13

### Patch Changes

- [#363](https://github.com/oolio-group/loyalty/pull/363) [`6fbe0c7`](https://github.com/oolio-group/loyalty/commit/6fbe0c70168af65c243ba4b9ea0133b77d3f67e6) Thanks [@vishnu-sridharan](https://github.com/vishnu-sridharan)! - fix(loyalty-management-service): added status message for otp generation

## 0.2.12

### Patch Changes

- [#359](https://github.com/oolio-group/loyalty/pull/359) [`15bb920`](https://github.com/oolio-group/loyalty/commit/15bb9209dc8e2fa8562b9ff79820e07d2db4a6fc) Thanks [@vishnu-sridharan](https://github.com/vishnu-sridharan)! - feat: generate and validate totp

## 0.2.11

### Patch Changes

- [#360](https://github.com/oolio-group/loyalty/pull/360) [`ba413bb`](https://github.com/oolio-group/loyalty/commit/ba413bb940ba68c9d860b62f160d6a88a02d20b4) Thanks [@theoxtillpos](https://github.com/theoxtillpos)! - feat: add EVENT_PREFIX to differentiate events from different environments

## 0.2.10

### Patch Changes

- [#333](https://github.com/oolio-group/loyalty/pull/333) [`ea5bcc4`](https://github.com/oolio-group/loyalty/commit/ea5bcc450491ccbbc1bf0e6f0af55f530abdafc9) Thanks [@vantruong1810](https://github.com/vantruong1810)! - feat: add birthday workers

  - feat(novu): add birthday workflow

## 0.2.9

### Patch Changes

- [#346](https://github.com/oolio-group/loyalty/pull/346) [`b06c89f`](https://github.com/oolio-group/loyalty/commit/b06c89fcbd6d6a1d4a309758e19d9cdac87c0ba7) Thanks [@adityanagar10](https://github.com/adityanagar10)! - feat: add metric tracking using posthog

## 0.2.8

### Patch Changes

- [#347](https://github.com/oolio-group/loyalty/pull/347) [`bc8f318`](https://github.com/oolio-group/loyalty/commit/bc8f3188d2024cfbbebbde0b455ec3aaf19be243) Thanks [@theoxtillpos](https://github.com/theoxtillpos)! - fix: unintentionally unlock other event based rewards on sign up

## 0.2.7

### Patch Changes

- [#322](https://github.com/oolio-group/loyalty/pull/322) [`f6d7d53`](https://github.com/oolio-group/loyalty/commit/f6d7d53a2b07a3589b26777124e43ff9f6f8e530) Thanks [@vantruong1810](https://github.com/vantruong1810)! - fix(apple-wallet): can not unregister device when member was deleted

## 0.2.6

### Patch Changes

- [#309](https://github.com/oolio-group/loyalty/pull/309) [`6b703fa`](https://github.com/oolio-group/loyalty/commit/6b703fa2b7e6a3986cf237db3015f9c8c71465eb) Thanks [@adityanagar10](https://github.com/adityanagar10)! - feat: add unlocked reward in activity log

## 0.2.5

### Patch Changes

- [#299](https://github.com/oolio-group/loyalty/pull/299) [`07813a4`](https://github.com/oolio-group/loyalty/commit/07813a4c15caa8a9fa38e3b3166efb74908886e2) Thanks [@adityanagar10](https://github.com/adityanagar10)! - feat: limits for rewards

## 0.2.4

### Patch Changes

- [#320](https://github.com/oolio-group/loyalty/pull/320) [`a2fcace`](https://github.com/oolio-group/loyalty/commit/a2fcace8921e5cd627406e5889966671e4e1e3cc) Thanks [@theoxtillpos](https://github.com/theoxtillpos)! - feat: enhance bulk members balance get

## 0.2.3

### Patch Changes

- [#317](https://github.com/oolio-group/loyalty/pull/317) [`cabd6a3`](https://github.com/oolio-group/loyalty/commit/cabd6a35f5d625b9dd253f39d813596c8c7ed81d) Thanks [@theoxtillpos](https://github.com/theoxtillpos)! - feat: integrate with OPA for authZ

- [#310](https://github.com/oolio-group/loyalty/pull/310) [`eb1cd05`](https://github.com/oolio-group/loyalty/commit/eb1cd05a3cd0ccfa044661ea007e6e30ce4973fd) Thanks [@theoxtillpos](https://github.com/theoxtillpos)! - feat: batch activities to single transaction using context

## 0.2.2

### Patch Changes

- [#314](https://github.com/oolio-group/loyalty/pull/314) [`1cc3765`](https://github.com/oolio-group/loyalty/commit/1cc3765fe16ca179107f5ea5b25b116fa2ca3e59) Thanks [@vantruong1810](https://github.com/vantruong1810)! - fix(google-wallet): handle nil program description

## 0.2.1

### Patch Changes

- [#311](https://github.com/oolio-group/loyalty/pull/311) [`371592d`](https://github.com/oolio-group/loyalty/commit/371592daa714217d1cf86aabf897adea2d42c203) Thanks [@vantruong1810](https://github.com/vantruong1810)! - fix: did not receive notification when point updated

## 0.2.0

### Minor Changes

- [#303](https://github.com/oolio-group/loyalty/pull/303) [`9caa250`](https://github.com/oolio-group/loyalty/commit/9caa2509ad9eba28bfdd4a2e71f423fc035319eb) Thanks [@theoxtillpos](https://github.com/theoxtillpos)! - fix: empty "Reward.EventType" causes incorrect filtering behavior

## 0.1.75

### Patch Changes

- [#301](https://github.com/oolio-group/loyalty/pull/301) [`19e5c5e`](https://github.com/oolio-group/loyalty/commit/19e5c5e6cadabeb1e84e60aa75bd326814e579f1) Thanks [@adityanagar10](https://github.com/adityanagar10)! - fix(loyalty-management-service) : reward goes missing from snapshot after order placement

## 0.1.74

### Patch Changes

- [#300](https://github.com/oolio-group/loyalty/pull/300) [`ac79257`](https://github.com/oolio-group/loyalty/commit/ac79257ddfd47fac9883b33657cd64230c691387) Thanks [@adityanagar10](https://github.com/adityanagar10)! - fix: nil pointer reference when reading event type

## 0.1.73

### Patch Changes

- [#294](https://github.com/oolio-group/loyalty/pull/294) [`5f9d2b5`](https://github.com/oolio-group/loyalty/commit/5f9d2b5a04530d0e3dcd45248a3675316b9800d9) Thanks [@adityanagar10](https://github.com/adityanagar10)! - chore: retrigger deployment

## 0.1.72

### Patch Changes

- [#272](https://github.com/oolio-group/loyalty/pull/272) [`3cd7209`](https://github.com/oolio-group/loyalty/commit/3cd720963826f23faa1ed958b46015e0e43c3927) Thanks [@adityanagar10](https://github.com/adityanagar10)! - feat: sign up reward

## 0.1.71

### Patch Changes

- [#290](https://github.com/oolio-group/loyalty/pull/290) [`ed90411`](https://github.com/oolio-group/loyalty/commit/ed904118af20d5c2131149b9fe91f03d18e6761c) Thanks [@vantruong1810](https://github.com/vantruong1810)! - fix: set unique message id for google wallet push notification

## 0.1.70

### Patch Changes

- [#285](https://github.com/oolio-group/loyalty/pull/285) [`83c2bc6`](https://github.com/oolio-group/loyalty/commit/83c2bc6e73c334bc66c6522db27003521362c4fe) Thanks [@vantruong1810](https://github.com/vantruong1810)! - feat: integrate Google Wallet Pass

## 0.1.69

### Patch Changes

- [#267](https://github.com/oolio-group/loyalty/pull/267) [`901ab67`](https://github.com/oolio-group/loyalty/commit/901ab67abac563b5451df19bcd5e8af85716d702) Thanks [@vantruong1810](https://github.com/vantruong1810)! - chore: remove rewards from back pass

## 0.1.68

### Patch Changes

- [#263](https://github.com/oolio-group/loyalty/pull/263) [`1970843`](https://github.com/oolio-group/loyalty/commit/197084375015f790e7aef792ebb3e45b0998b95f) Thanks [@vantruong1810](https://github.com/vantruong1810)! - chore: update alert message when update Apple Pass

## 0.1.67

### Patch Changes

- [#258](https://github.com/oolio-group/loyalty/pull/258) [`ad576df`](https://github.com/oolio-group/loyalty/commit/ad576df7297d51b5c139f240767f7cdd6da138d8) Thanks [@vantruong1810](https://github.com/vantruong1810)! - feat: add rewards in back field of pass

## 0.1.66

### Patch Changes

- [#253](https://github.com/oolio-group/loyalty/pull/253) [`1649485`](https://github.com/oolio-group/loyalty/commit/16494855c5665ca9f07a31f9ab86e3dac720e0b5) Thanks [@theoxtillpos](https://github.com/theoxtillpos)! - fix: unable to request to APNS for pass notification

## 0.1.65

### Patch Changes

- [#243](https://github.com/oolio-group/loyalty/pull/243) [`a4758e6`](https://github.com/oolio-group/loyalty/commit/a4758e689c147cb97612036b10356b51c69a5da9) Thanks [@adityanagar10](https://github.com/adityanagar10)! - fix: add location based filtering for earning rule

- [#251](https://github.com/oolio-group/loyalty/pull/251) [`f8faac8`](https://github.com/oolio-group/loyalty/commit/f8faac80dfb5f6b7d0df2254158caba70f89228e) Thanks [@vantruong1810](https://github.com/vantruong1810)! - feat: update push notification message when Pass Updates

## 0.1.64

### Patch Changes

- [#249](https://github.com/oolio-group/loyalty/pull/249) [`bced0e9`](https://github.com/oolio-group/loyalty/commit/bced0e9876f2d287382b0303979f92a73c761c96) Thanks [@vantruong1810](https://github.com/vantruong1810)! - feat: update message during push notifcation to update Apple pass

- [#248](https://github.com/oolio-group/loyalty/pull/248) [`8fdea3e`](https://github.com/oolio-group/loyalty/commit/8fdea3ea9d704dd8244478a6166437c51acc7c6c) Thanks [@theoxtillpos](https://github.com/theoxtillpos)! - fix: add last-modified header for returned pass

  - Fix Pass notification trigger for point adjustment action

## 0.1.63

### Patch Changes

- [#246](https://github.com/oolio-group/loyalty/pull/246) [`40e1e22`](https://github.com/oolio-group/loyalty/commit/40e1e223e6dc5bb8e438b16c1051d700a382826c) Thanks [@theoxtillpos](https://github.com/theoxtillpos)! - fix: add last-modified header for updated pass endpoint

## 0.1.62

### Patch Changes

- [#239](https://github.com/oolio-group/loyalty/pull/239) [`4dbeea7`](https://github.com/oolio-group/loyalty/commit/4dbeea7c8fa6d86954d5ba6179c28fb97888f50a) Thanks [@vantruong1810](https://github.com/vantruong1810)! - feat: push notifcation to update Apple pass

## 0.1.61

### Patch Changes

- [#242](https://github.com/oolio-group/loyalty/pull/242) [`df23ff4`](https://github.com/oolio-group/loyalty/commit/df23ff447ff85648d83c92552ed49e9cfe5945b5) Thanks [@vantruong1810](https://github.com/vantruong1810)! - feat: add loyalty service API URL

## 0.1.60

### Patch Changes

- [#236](https://github.com/oolio-group/loyalty/pull/236) [`6da0a9e`](https://github.com/oolio-group/loyalty/commit/6da0a9e38f45ec56870d7785adc209202a0a7c91) Thanks [@theoxtillpos](https://github.com/theoxtillpos)! - fix: embed assets at compile time instead of reading files

## 0.1.59

### Patch Changes

- [#224](https://github.com/oolio-group/loyalty/pull/224) [`8e76c35`](https://github.com/oolio-group/loyalty/commit/8e76c357a6eaa5e37e0976438a0a42df74c2b685) Thanks [@vantruong1810](https://github.com/vantruong1810)! - feat: generate apple wallet pass

## 0.1.58

### Patch Changes

- [#221](https://github.com/oolio-group/loyalty/pull/221) [`32a9d84`](https://github.com/oolio-group/loyalty/commit/32a9d84a4af8a07e6b68516dffc50f38046ab8da) Thanks [@theoxtillpos](https://github.com/theoxtillpos)! - fix: phone normalization pattern matching

## 0.1.57

### Patch Changes

- [#219](https://github.com/oolio-group/loyalty/pull/219) [`c5985d1`](https://github.com/oolio-group/loyalty/commit/c5985d15398534c28d3be36e9b40cb7991f91002) Thanks [@adityanagar10](https://github.com/adityanagar10)! - feat: add sms trigger for view summary if email is missing

## 0.1.56

### Patch Changes

- [#211](https://github.com/oolio-group/loyalty/pull/211) [`a1aeb8e`](https://github.com/oolio-group/loyalty/commit/a1aeb8e1258c0d530e28f9cd34c1a4e4c7fabb63) Thanks [@adityanagar10](https://github.com/adityanagar10)! - fix: update filter to get only non-deleted customers

## 0.1.55

### Patch Changes

- [#202](https://github.com/oolio-group/loyalty/pull/202) [`2b28a51`](https://github.com/oolio-group/loyalty/commit/2b28a51e37198d21cf1c96c86ed6512591c711d8) Thanks [@adityanagar10](https://github.com/adityanagar10)! - fix(loyalty-management-service): email with special characters not interpreted properly

## 0.1.54

### Patch Changes

- [#198](https://github.com/oolio-group/loyalty/pull/198) [`3ef6d78`](https://github.com/oolio-group/loyalty/commit/3ef6d78d83474f687b3f0760e4c6c9a218d566ce) Thanks [@adityanagar10](https://github.com/adityanagar10)! - feat: update logic for reward-summary endpoint

## 0.1.53

### Patch Changes

- [#195](https://github.com/oolio-group/loyalty/pull/195) [`2225544`](https://github.com/oolio-group/loyalty/commit/22255449759fc8f6ca8ee525a7e4ca92178d9b0e) Thanks [@adityanagar10](https://github.com/adityanagar10)! - feat(loyalty-management-service): get location names from OOM

- [#196](https://github.com/oolio-group/loyalty/pull/196) [`401e039`](https://github.com/oolio-group/loyalty/commit/401e03962a76afc9f7e4af1aadb2ae35510726ec) Thanks [@vantruong1810](https://github.com/vantruong1810)! - fix: should not send welcome email after delisted

## 0.1.52

### Patch Changes

- [#187](https://github.com/oolio-group/loyalty/pull/187) [`26c135a`](https://github.com/oolio-group/loyalty/commit/26c135aa330aea808040ab97ba0076d4752fea06) Thanks [@vantruong1810](https://github.com/vantruong1810)! - feat: retrieve member data when create an existing member

- [#191](https://github.com/oolio-group/loyalty/pull/191) [`15b3a2d`](https://github.com/oolio-group/loyalty/commit/15b3a2da0b73212b3c03f45a730b553342f7ea50) Thanks [@adityanagar10](https://github.com/adityanagar10)! - feat: backend changes for reward summary email

- [#193](https://github.com/oolio-group/loyalty/pull/193) [`971c287`](https://github.com/oolio-group/loyalty/commit/971c2872eb2ff29449112d77da6085af84bbe74c) Thanks [@theoxtillpos](https://github.com/theoxtillpos)! - feat: add the ability to filter available rewards by location

## 0.1.51

### Patch Changes

- [#189](https://github.com/oolio-group/loyalty/pull/189) [`045a3c4`](https://github.com/oolio-group/loyalty/commit/045a3c40ff37038472bd7bdd1eea6f42c566a0d1) Thanks [@theoxtillpos](https://github.com/theoxtillpos)! - fix: return activities record in desc order

- [#185](https://github.com/oolio-group/loyalty/pull/185) [`5ea7eae`](https://github.com/oolio-group/loyalty/commit/5ea7eae96d35890cd9611314c30aad1d77b2a5d6) Thanks [@adityanagar10](https://github.com/adityanagar10)! - feat: add functionality to recognize and send email for newly unlocked rewards

## 0.1.50

### Patch Changes

- [#184](https://github.com/oolio-group/loyalty/pull/184) [`09f28a3`](https://github.com/oolio-group/loyalty/commit/09f28a36358f2ba723422f6a365df2bb23432c00) Thanks [@vantruong1810](https://github.com/vantruong1810)! - feat: member phone number should be not duplicated

- [#183](https://github.com/oolio-group/loyalty/pull/183) [`8ab02aa`](https://github.com/oolio-group/loyalty/commit/8ab02aa711551cba830a78deae968bba0d8f35bf) Thanks [@vantruong1810](https://github.com/vantruong1810)! - fix: error with sending email without program logo

## 0.1.49

### Patch Changes

- [#176](https://github.com/oolio-group/loyalty/pull/176) [`962afd5`](https://github.com/oolio-group/loyalty/commit/962afd57450cde6d7585bbe1f78818f6924a76b4) Thanks [@adityanagar10](https://github.com/adityanagar10)! - fix(loyalty-management-service): no email to be sent if missing page slug

## 0.1.48

### Patch Changes

- [#172](https://github.com/oolio-group/loyalty/pull/172) [`2870e3b`](https://github.com/oolio-group/loyalty/commit/2870e3b84b6373fd03a9f65019a355e01d9d5231) Thanks [@adityanagar10](https://github.com/adityanagar10)! - chore: revert changes and remove routines

## 0.1.47

### Patch Changes

- [#170](https://github.com/oolio-group/loyalty/pull/170) [`d13deaa`](https://github.com/oolio-group/loyalty/commit/d13deaad4c87f31551a2b53df5e973dae289074e) Thanks [@tillpos-tony](https://github.com/tillpos-tony)! - fix: copy value from member pointer before passing to go routine

## 0.1.46

### Patch Changes

- [#161](https://github.com/oolio-group/loyalty/pull/161) [`cfb3fa3`](https://github.com/oolio-group/loyalty/commit/cfb3fa3ac3e0cda81e64f5442e9ff230e218170b) Thanks [@vantruong1810](https://github.com/vantruong1810)! - feat: add member marketing emails option

## 0.1.45

### Patch Changes

- [#147](https://github.com/oolio-group/loyalty/pull/147) [`815cabf`](https://github.com/oolio-group/loyalty/commit/815cabf4e9891305a21dbb340ae9ee3748ed92e2) Thanks [@theoxtillpos](https://github.com/theoxtillpos)! - feat: add ability to upload program logo and brand color

- [#146](https://github.com/oolio-group/loyalty/pull/146) [`27e42f9`](https://github.com/oolio-group/loyalty/commit/27e42f936c2b68acf8696ba36c6e954815c62f48) Thanks [@adityanagar10](https://github.com/adityanagar10)! - fix(loyalty-management-service): reduce free items quantity from order to correctly calculate points

## 0.1.44

### Patch Changes

- [#150](https://github.com/oolio-group/loyalty/pull/150) [`f19a6f8`](https://github.com/oolio-group/loyalty/commit/f19a6f852495de5108befcaa1b8649cc97386c3c) Thanks [@theoxtillpos](https://github.com/theoxtillpos)! - chore: add log for Novu debugging purpose

## 0.1.43

### Patch Changes

- [#138](https://github.com/oolio-group/loyalty/pull/138) [`fad93df`](https://github.com/oolio-group/loyalty/commit/fad93dfaec09ffd097e941b0f4bd520e958c2a27) Thanks [@theoxtillpos](https://github.com/theoxtillpos)! - feat: add triggers to send welcome email

## 0.1.42

### Patch Changes

- [#139](https://github.com/oolio-group/loyalty/pull/139) [`4d9bd76`](https://github.com/oolio-group/loyalty/commit/4d9bd76f1b2db1b8f6e1e279bc75a854e243ce3f) Thanks [@theoxtillpos](https://github.com/theoxtillpos)! - fix: normalize phone index for phone duplication check integrity

## 0.1.41

### Patch Changes

- [#133](https://github.com/oolio-group/loyalty/pull/133) [`bfd63d3`](https://github.com/oolio-group/loyalty/commit/bfd63d3f3e53536504447147ff4678c123f6c370) Thanks [@theoxtillpos](https://github.com/theoxtillpos)! - chore: performance improvement for member duplication check

## 0.1.40

### Patch Changes

- [#130](https://github.com/oolio-group/loyalty/pull/130) [`29f3972`](https://github.com/oolio-group/loyalty/commit/29f397229e6198f34e46d0d395fad68571112d1a) Thanks [@theoxtillpos](https://github.com/theoxtillpos)! - fix: query program by slug syntax error

## 0.1.39

### Patch Changes

- [#123](https://github.com/oolio-group/loyalty/pull/123) [`cebf922`](https://github.com/oolio-group/loyalty/commit/cebf9226a757967e8842522b8f91b0f89f3ae230) Thanks [@theoxtillpos](https://github.com/theoxtillpos)! - feat: allow the service to shutdown gracefully

- [#122](https://github.com/oolio-group/loyalty/pull/122) [`e2b4718`](https://github.com/oolio-group/loyalty/commit/e2b47188358b525fedea60b2f67b13801941010f) Thanks [@vantruong1810](https://github.com/vantruong1810)! - feat: show error code in error response

## 0.1.38

### Patch Changes

- [#119](https://github.com/oolio-group/loyalty/pull/119) [`ec5764f`](https://github.com/oolio-group/loyalty/commit/ec5764f7984124a6d8da5d8cd779a476e8084c8a) Thanks [@vantruong1810](https://github.com/vantruong1810)! - feat: able to get program by slug

- [#120](https://github.com/oolio-group/loyalty/pull/120) [`50a645d`](https://github.com/oolio-group/loyalty/commit/50a645d6d1bb9fa509a7b1f0aaa7f84a2977bcbf) Thanks [@theoxtillpos](https://github.com/theoxtillpos)! - feat: add ability to trigger Novu workflow

## 0.1.37

### Patch Changes

- [#112](https://github.com/oolio-group/loyalty/pull/112) [`a18f257`](https://github.com/oolio-group/loyalty/commit/a18f257423227cf119aac8ef8ed84c26cc324d95) Thanks [@vantruong1810](https://github.com/vantruong1810)! - feat: add enrollment page slug

## 0.1.36

### Patch Changes

- [#113](https://github.com/oolio-group/loyalty/pull/113) [`e72287f`](https://github.com/oolio-group/loyalty/commit/e72287f701452d5c9c73897952feea322acb47df) Thanks [@vantruong1810](https://github.com/vantruong1810)! - fix: error when customer has `isDeleted` nil

- [#110](https://github.com/oolio-group/loyalty/pull/110) [`606b45f`](https://github.com/oolio-group/loyalty/commit/606b45f9443caeb02b787fa216a1f1f2aaeaa9ed) Thanks [@theoxtillpos](https://github.com/theoxtillpos)! - fix: pad member code with zeros

## 0.1.35

### Patch Changes

- [#105](https://github.com/oolio-group/loyalty/pull/105) [`2135007`](https://github.com/oolio-group/loyalty/commit/21350070a38f5c1b889c3a7697ac172a9d21ef01) Thanks [@vantruong1810](https://github.com/vantruong1810)! - fix: not allow to access deleted customers

## 0.1.34

### Patch Changes

- [#102](https://github.com/oolio-group/loyalty/pull/102) [`d8977f6`](https://github.com/oolio-group/loyalty/commit/d8977f6145e5710c3096617df8a5901bddf8a243) Thanks [@theoxtillpos](https://github.com/theoxtillpos)! - feat: make external ID searchable

## 0.1.33

### Patch Changes

- [#98](https://github.com/oolio-group/loyalty/pull/98) [`d2b0819`](https://github.com/oolio-group/loyalty/commit/d2b08191e71ffea421e6af63f7c591d3a4466fc7) Thanks [@theoxtillpos](https://github.com/theoxtillpos)! - fix: potential duplication in activity sort keys

## 0.1.32

### Patch Changes

- [#91](https://github.com/oolio-group/loyalty/pull/91) [`7f5d2d5`](https://github.com/oolio-group/loyalty/commit/7f5d2d58326755b0d3048e37d7ff76fca6ac670b) Thanks [@theoxtillpos](https://github.com/theoxtillpos)! - fix: strip routes trailing slashes

## 0.1.31

### Patch Changes

- [#87](https://github.com/oolio-group/loyalty/pull/87) [`f65f4ec`](https://github.com/oolio-group/loyalty/commit/f65f4ec56f7ddea7d834d8eb8cbbc4579891cf65) Thanks [@adityanagar10](https://github.com/adityanagar10)! - fix: missing balance from get-all members API

## 0.1.30

### Patch Changes

- [#85](https://github.com/oolio-group/loyalty/pull/85) [`0eff2a5`](https://github.com/oolio-group/loyalty/commit/0eff2a57af4251f9d7bdae345f445146f9d1aed8) Thanks [@adityanagar10](https://github.com/adityanagar10)! - fix: regression feedback and APIs

## 0.1.29

### Patch Changes

- [#83](https://github.com/oolio-group/loyalty/pull/83) [`b0b50f1`](https://github.com/oolio-group/loyalty/commit/b0b50f17050f4a78d184b19f7bb50a30fe886278) Thanks [@theoxtillpos](https://github.com/theoxtillpos)! - fix: loyalty program got disabled on update

## 0.1.28

### Patch Changes

- [#79](https://github.com/oolio-group/loyalty/pull/79) [`d4ac9f3`](https://github.com/oolio-group/loyalty/commit/d4ac9f30c2cccbdc40974ebe0437e6adff30fe17) Thanks [@adityanagar10](https://github.com/adityanagar10)! - fix: make balance nullable

## 0.1.27

### Patch Changes

- [#77](https://github.com/oolio-group/loyalty/pull/77) [`baa7b5b`](https://github.com/oolio-group/loyalty/commit/baa7b5b793db9822c71525be942697c31597bdc2) Thanks [@adityanagar10](https://github.com/adityanagar10)! - feat: make update api work with empty inputs

## 0.1.26

### Patch Changes

- [#75](https://github.com/oolio-group/loyalty/pull/75) [`eabbd64`](https://github.com/oolio-group/loyalty/commit/eabbd6420963a1b492695b14733ae4c773462e48) Thanks [@adityanagar10](https://github.com/adityanagar10)! - feat: add BACK_OFFICE as enrollment source

## 0.1.25

### Patch Changes

- [#73](https://github.com/oolio-group/loyalty/pull/73) [`6bc1392`](https://github.com/oolio-group/loyalty/commit/6bc139270e5f581ceac6779ef6bb0f7a69575897) Thanks [@adityanagar10](https://github.com/adityanagar10)! - fix: unable to create product,category or free item reward

## 0.1.24

### Patch Changes

- [#71](https://github.com/oolio-group/loyalty/pull/71) [`be9d98a`](https://github.com/oolio-group/loyalty/commit/be9d98a5a5f5dcb9ed33539346a0fb5ce87c39c4) Thanks [@adityanagar10](https://github.com/adityanagar10)! - feat: update member balance on unenrol

## 0.1.23

### Patch Changes

- [#66](https://github.com/oolio-group/loyalty/pull/66) [`63e909a`](https://github.com/oolio-group/loyalty/commit/63e909aea52f970fe806a77d76142ecb7a8625aa) Thanks [@theoxtillpos](https://github.com/theoxtillpos)! - feat: generate member code on member creation

## 0.1.22

### Patch Changes

- [#63](https://github.com/oolio-group/loyalty/pull/63) [`5e26463`](https://github.com/oolio-group/loyalty/commit/5e264631511755bbd83b4fb0af6378485d1761a9) Thanks [@theoxtillpos](https://github.com/theoxtillpos)! - fix: snapshot est - deduct redeemed points instead of add

## 0.1.21

### Patch Changes

- [#60](https://github.com/oolio-group/loyalty/pull/60) [`0dc95a0`](https://github.com/oolio-group/loyalty/commit/0dc95a07f374c12cbdaf4cdb1193352709569270) Thanks [@theoxtillpos](https://github.com/theoxtillpos)! - fix: lifetime balance decrease on redemption

## 0.1.20

### Patch Changes

- [#56](https://github.com/oolio-group/loyalty/pull/56) [`978a041`](https://github.com/oolio-group/loyalty/commit/978a041c56217dd0e5bd58e8956082fa7d7f9460) Thanks [@adityanagar10](https://github.com/adityanagar10)! - fix: update UI validations and error message

- [#58](https://github.com/oolio-group/loyalty/pull/58) [`aba9e9f`](https://github.com/oolio-group/loyalty/commit/aba9e9f5e8ff47ff954f15d71403b34cb0a56e94) Thanks [@theoxtillpos](https://github.com/theoxtillpos)! - feat: return member's balance on enroll

## 0.1.19

### Patch Changes

- [#53](https://github.com/oolio-group/loyalty/pull/53) [`3c664ea`](https://github.com/oolio-group/loyalty/commit/3c664ea2003a99e8596e956182023d2d73cd6822) Thanks [@theoxtillpos](https://github.com/theoxtillpos)! - feat: add endpoint to estimate loyalty snapshot

## 0.1.18

### Patch Changes

- [#50](https://github.com/oolio-group/loyalty/pull/50) [`6fa4630`](https://github.com/oolio-group/loyalty/commit/6fa463026d6dbe77fc84e4529b83a90d364e3a1b) Thanks [@theoxtillpos](https://github.com/theoxtillpos)! - feat: event handling - fail fast for non-existent member

## 0.1.17

### Patch Changes

- [#48](https://github.com/oolio-group/loyalty/pull/48) [`8bd9d85`](https://github.com/oolio-group/loyalty/commit/8bd9d8542f96e82db3d124de322c9a4af5b0c04e) Thanks [@theoxtillpos](https://github.com/theoxtillpos)! - fix: change discount type from amount to flat

## 0.1.16

### Patch Changes

- [#42](https://github.com/oolio-group/loyalty/pull/42) [`4c68390`](https://github.com/oolio-group/loyalty/commit/4c683902a9a8eb838cbaa080b044959978c2cc25) Thanks [@theoxtillpos](https://github.com/theoxtillpos)! - fix: return empty instead of null for zero balance

## 0.1.15

### Patch Changes

- [#31](https://github.com/oolio-group/loyalty/pull/31) [`74ce630`](https://github.com/oolio-group/loyalty/commit/74ce630c5b8650a06223ac764a22a5cd49e52636) Thanks [@adityanagar10](https://github.com/adityanagar10)! - feat: add decimal support for discount and earning amount

## 0.1.14

### Patch Changes

- [#16](https://github.com/oolio-group/loyalty/pull/16) [`5238d89`](https://github.com/oolio-group/loyalty/commit/5238d899ec70086ad540f0ab486237565c4b29bc) Thanks [@theoxtillpos](https://github.com/theoxtillpos)! - chore: trigger deployment

## 0.1.13

### Patch Changes

- [#13](https://github.com/oolio-group/loyalty/pull/13) [`4fbd394`](https://github.com/oolio-group/loyalty/commit/4fbd3945d135b13998834dcb75912a40566a965e) Thanks [@theoxtillpos](https://github.com/theoxtillpos)! - chore: update enrolledThrough values

## 0.1.12

### Patch Changes

- [#2780](https://github.com/oolio-group/oolio/pull/2780) [`749c192c`](https://github.com/oolio-group/oolio/commit/749c192c70e641a0eb2d777188cba9d470763a2c) Thanks [@theoxtillpos](https://github.com/theoxtillpos)! - feat: return members' balance with members listing API

## 0.1.11

### Patch Changes

- [#2776](https://github.com/oolio-group/oolio/pull/2776) [`124116cd`](https://github.com/oolio-group/oolio/commit/124116cd64112fdfaafc7b42399754e10b3edae3) Thanks [@theoxtillpos](https://github.com/theoxtillpos)! - fix: make redemption sk unique

## 0.1.10

### Patch Changes

- [#2772](https://github.com/oolio-group/oolio/pull/2772) [`cd7bf60d`](https://github.com/oolio-group/oolio/commit/cd7bf60db04b86fbbad16fb28a43e4ed920b3c23) Thanks [@adityanagar10](https://github.com/adityanagar10)! - fix(loyalty-member-service): update customer validation

## 0.1.9

### Patch Changes

- [#2768](https://github.com/oolio-group/oolio/pull/2768) [`289d43da`](https://github.com/oolio-group/oolio/commit/289d43dacd1d758d2836825d07529290589636f0) Thanks [@adityanagar10](https://github.com/adityanagar10)! - fix(loyalty-management-service): update model for product and category reward rule

- [#2767](https://github.com/oolio-group/oolio/pull/2767) [`1d17a258`](https://github.com/oolio-group/oolio/commit/1d17a258e2bfef45c09735a98579cadf8e7aae70) Thanks [@theoxtillpos](https://github.com/theoxtillpos)! - feat: revise member APIs to make it compatible for POS customer

## 0.1.8

### Patch Changes

- [#2759](https://github.com/oolio-group/oolio/pull/2759) [`58d4ae50`](https://github.com/oolio-group/oolio/commit/58d4ae50e530e28001a54b9b5686cd82cc896c15) Thanks [@theoxtillpos](https://github.com/theoxtillpos)! - fix: correct Amount spent rule calculation

## 0.1.7

### Patch Changes

- [#2757](https://github.com/oolio-group/oolio/pull/2757) [`20b5af84`](https://github.com/oolio-group/oolio/commit/20b5af8408b809f75e5128867cd9359b3d15d605) Thanks [@theoxtillpos](https://github.com/theoxtillpos)! - fix: consider amountSpent and pointsEarned in points calculation

## 0.1.6

### Patch Changes

- [#2753](https://github.com/oolio-group/oolio/pull/2753) [`9625c719`](https://github.com/oolio-group/oolio/commit/9625c719dd75d769e5464930cb13e8e5f0149aca) Thanks [@adityanagar10](https://github.com/adityanagar10)! - fix(loyalty-management-service): add category validation and fix earnBy not validating

## 0.1.5

### Patch Changes

- [#2748](https://github.com/oolio-group/oolio/pull/2748) [`da29dafd`](https://github.com/oolio-group/oolio/commit/da29dafd0bc1cb3e062060efe53bdb2317aa07b5) Thanks [@adityanagar10](https://github.com/adityanagar10)! - fix(loyalty-management-service): add validation response for earning and reward rule api

## 0.1.4

### Patch Changes

- [#2732](https://github.com/oolio-group/oolio/pull/2732) [`098ae416`](https://github.com/oolio-group/oolio/commit/098ae416fc2d32b40dea003cb252b8d29d3fe80a) Thanks [@adityanagar10](https://github.com/adityanagar10)! - feat(loyalty-management-service): add earning rules and reward rules validations

## 0.1.3

### Patch Changes

- [#2725](https://github.com/oolio-group/oolio/pull/2725) [`6c4b0b79`](https://github.com/oolio-group/oolio/commit/6c4b0b791cd8e2ce064572f112467f3bb74c457a) Thanks [@adityanagar10](https://github.com/adityanagar10)! - feat(loyalty-management-service): add endpoint to update member balance

## 0.1.2

### Patch Changes

- [#2714](https://github.com/oolio-group/oolio/pull/2714) [`8c21d884`](https://github.com/oolio-group/oolio/commit/8c21d884d05d24422574fd25636ce5af911e515e) Thanks [@adityanagar10](https://github.com/adityanagar10)! - feat(loyalty-management-service): added functionality to create and fetch member activities

## 0.1.1

### Patch Changes

- [#2711](https://github.com/oolio-group/oolio/pull/2711) [`33568491`](https://github.com/oolio-group/oolio/commit/33568491422db3008e02dd190981ac1ec9e23e2a) Thanks [@theoxtillpos](https://github.com/theoxtillpos)! - feat: redemptions calculation and history

- [#2710](https://github.com/oolio-group/oolio/pull/2710) [`6e47aa58`](https://github.com/oolio-group/oolio/commit/6e47aa58fe683d39da1f8d383841ec8116d4c018) Thanks [@adityanagar10](https://github.com/adityanagar10)! - feat(loyalty-management-service): add new endpoint to get estimated redemption points

## 0.1.0

### Minor Changes

- [#2705](https://github.com/oolio-group/oolio/pull/2705) [`291b4027`](https://github.com/oolio-group/oolio/commit/291b40278b6635151288a0dd6da6be93d104c1bb) Thanks [@adityanagar10](https://github.com/adityanagar10)! - feat: add logic to get applicable rewards

## 0.0.7

### Patch Changes

- [#2701](https://github.com/oolio-group/oolio/pull/2701) [`1f76990a`](https://github.com/oolio-group/oolio/commit/1f76990ae6ac2f2d4c929d1c43bd9b7248b9043e) Thanks [@theoxtillpos](https://github.com/theoxtillpos)! - feat: points estimation and allocation

## 0.0.6

### Patch Changes

- [#2694](https://github.com/oolio-group/oolio/pull/2694) [`84984c67`](https://github.com/oolio-group/oolio/commit/84984c675364f1ddcd22136a8d01125c8a7b1da4) Thanks [@theoxtillpos](https://github.com/theoxtillpos)! - fix: mandating both email and phone number for member creation

## 0.0.5

### Patch Changes

- [#2688](https://github.com/oolio-group/oolio/pull/2688) [`a82a892b`](https://github.com/oolio-group/oolio/commit/a82a892b7c7eb7f1e0c4955a64e8ad338ef7a128) Thanks [@theoxtillpos](https://github.com/theoxtillpos)! - fix: members search and duplicate check functionalities

## 0.0.4

### Patch Changes

- [#2658](https://github.com/oolio-group/oolio/pull/2658) [`707f1c96`](https://github.com/oolio-group/oolio/commit/707f1c96ee86acdcf38aff5bf898c506be9595eb) Thanks [@adityanagar10](https://github.com/adityanagar10)! - feat(loyalty): api spec for program and earning rules

## 0.0.3

### Patch Changes

- [#2683](https://github.com/oolio-group/oolio/pull/2683) [`5dbd3482`](https://github.com/oolio-group/oolio/commit/5dbd3482eecabbb38d5358e53b661389b0e2d644) Thanks [@adityanagar10](https://github.com/adityanagar10)! - feat(loyalty): implement API for program, earning, and reward rules

## 0.0.2

### Patch Changes

- [#2641](https://github.com/oolio-group/oolio/pull/2641) [`24f69f69`](https://github.com/oolio-group/oolio/commit/24f69f698cd18cc287057d53909d93787fa79eab) Thanks [@theoxtillpos](https://github.com/theoxtillpos)! - feat: implement members API

## 0.0.1

### Patch Changes

- [#2627](https://github.com/oolio-group/oolio/pull/2627) [`9893c474`](https://github.com/oolio-group/oolio/commit/9893c474c4b00a6ba3b1284d7b945283d97330cf) Thanks [@theoxtillpos](https://github.com/theoxtillpos)! - chore(loyalty): init loyalty service with API specs
