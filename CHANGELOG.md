# Changelog

Release Please owns new versioned sections at the top of this file. The dated
`[Unreleased]` sections below predate the automation and remain as historical
records.

## [11.4.0](https://github.com/Data-Buddies-Solutions/amd_middleware/compare/v11.3.0...v11.4.0) (2027-01-01)


### Features

* **scheduling:** look up to six weeks ahead when a window is empty ([#358](https://github.com/Data-Buddies-Solutions/amd_middleware/issues/358)) ([cf624c8](https://github.com/Data-Buddies-Solutions/amd_middleware/commit/cf624c88eeb938617d965c4d610da6f357b337b3))

## [11.3.0](https://github.com/Data-Buddies-Solutions/amd_middleware/compare/v11.2.0...v11.3.0) (2026-12-15)


### Features

* **patient:** report whether a resolved patient has a completed visit ([#354](https://github.com/Data-Buddies-Solutions/amd_middleware/issues/354)) ([205856c](https://github.com/Data-Buddies-Solutions/amd_middleware/commit/205856c8997ac40866b88216ca53c9d943535fe1))


### Dependencies

* update to Go 1.27.5 and latest modules ([#352](https://github.com/Data-Buddies-Solutions/amd_middleware/issues/352)) ([8a4665c](https://github.com/Data-Buddies-Solutions/amd_middleware/commit/8a4665c9f4760a6962689c2eb677922b27725b5b))

## [11.2.0](https://github.com/Data-Buddies-Solutions/amd_middleware/compare/v11.1.0...v11.2.0) (2026-12-07)


### Features

* **patient:** flag bad-debt patients on resolve ([#350](https://github.com/Data-Buddies-Solutions/amd_middleware/issues/350)) ([8896754](https://github.com/Data-Buddies-Solutions/amd_middleware/commit/8896754b018d8aae34f711ecd820f74954e0c74d))


### Performance Improvements

* **scheduling:** check the original appointment while reschedule's booking reads run ([#349](https://github.com/Data-Buddies-Solutions/amd_middleware/issues/349)) ([cad792b](https://github.com/Data-Buddies-Solutions/amd_middleware/commit/cad792b3643da3a3ce99d258025d320a507833fa))

## [11.1.0](https://github.com/Data-Buddies-Solutions/amd_middleware/compare/v11.0.1...v11.1.0) (2026-11-16)


### Features

* **scheduling:** book adult medical patients into Dr. Bach's adult medical columns ([#347](https://github.com/Data-Buddies-Solutions/amd_middleware/issues/347)) ([bea34d9](https://github.com/Data-Buddies-Solutions/amd_middleware/commit/bea34d9781168c375bb563fbf1bff9a8745de59b))

## [11.0.1](https://github.com/Data-Buddies-Solutions/amd_middleware/compare/v11.0.0...v11.0.1) (2026-11-13)


### Bug Fixes

* **insurance:** delete plan-name entry points that no route reaches ([#345](https://github.com/Data-Buddies-Solutions/amd_middleware/issues/345)) ([59eb85b](https://github.com/Data-Buddies-Solutions/amd_middleware/commit/59eb85b9b972df465e0fe9657afdc58ff8cf5468))

## [11.0.0](https://github.com/Data-Buddies-Solutions/amd_middleware/compare/v10.0.0...v11.0.0) (2026-11-08)


### ⚠ BREAKING CHANGES

* **http:** delete request and reply fields nothing reads ([#342](https://github.com/Data-Buddies-Solutions/amd_middleware/issues/342))

### Code Refactoring

* **http:** delete request and reply fields nothing reads ([#342](https://github.com/Data-Buddies-Solutions/amd_middleware/issues/342)) ([8e477f1](https://github.com/Data-Buddies-Solutions/amd_middleware/commit/8e477f15dda4b1cba2347ce32e8975150191d206))

## [10.0.0](https://github.com/Data-Buddies-Solutions/amd_middleware/compare/v9.2.0...v10.0.0) (2026-11-08)


### ⚠ BREAKING CHANGES

* **scheduling:** require patient and intent claims on slot tokens ([#341](https://github.com/Data-Buddies-Solutions/amd_middleware/issues/341))

### Features

* **scheduling:** require patient and intent claims on slot tokens ([#341](https://github.com/Data-Buddies-Solutions/amd_middleware/issues/341)) ([f71f298](https://github.com/Data-Buddies-Solutions/amd_middleware/commit/f71f298c60ce65df9bd45ac31c372c0fe8a0257a))

## [9.2.0](https://github.com/Data-Buddies-Solutions/amd_middleware/compare/v9.1.2...v9.2.0) (2026-11-07)


### Features

* **scheduling:** search a move from its reschedule token ([#335](https://github.com/Data-Buddies-Solutions/amd_middleware/issues/335)) ([94cf046](https://github.com/Data-Buddies-Solutions/amd_middleware/commit/94cf0466a0b5fdf31e160b7edfd0f5fc9462d7c7))


### Bug Fixes

* **http:** name validation failures in scheduling outcomes ([#336](https://github.com/Data-Buddies-Solutions/amd_middleware/issues/336)) ([d8ddc03](https://github.com/Data-Buddies-Solutions/amd_middleware/commit/d8ddc03379c3ea5d7fbd199cd98643c47e841224))

## [9.1.2](https://github.com/Data-Buddies-Solutions/amd_middleware/compare/v9.1.1...v9.1.2) (2026-11-07)


### Bug Fixes

* **scheduling:** sign the patient into slot tokens ([#334](https://github.com/Data-Buddies-Solutions/amd_middleware/issues/334)) ([63c9f3c](https://github.com/Data-Buddies-Solutions/amd_middleware/commit/63c9f3ceb23782f61b4955f3531a3936fa331edd))

## [9.1.1](https://github.com/Data-Buddies-Solutions/amd_middleware/compare/v9.1.0...v9.1.1) (2026-11-04)


### Bug Fixes

* **insurance:** attach sandbox carrier IDs in the AdvancedMD sandbox ([#332](https://github.com/Data-Buddies-Solutions/amd_middleware/issues/332)) ([b343349](https://github.com/Data-Buddies-Solutions/amd_middleware/commit/b3433490017e092a9d8a9475ec2e6618c74a4d5f))

## [9.1.0](https://github.com/Data-Buddies-Solutions/amd_middleware/compare/v9.0.1...v9.1.0) (2026-11-03)


### Features

* **scheduling:** book only adults for vision in Dr. Farnan's Hollywood adult vision column ([#331](https://github.com/Data-Buddies-Solutions/amd_middleware/issues/331)) ([ff6e256](https://github.com/Data-Buddies-Solutions/amd_middleware/commit/ff6e256fec4872c6b08dbb68ac7d77f1296cede4))


### Bug Fixes

* **patient:** stop retrying timed-out pre-write reads, and share AdvancedMD request code ([#328](https://github.com/Data-Buddies-Solutions/amd_middleware/issues/328)) ([3ccb491](https://github.com/Data-Buddies-Solutions/amd_middleware/commit/3ccb491f7abacb0f7dc97175d1faa0a084100c65))


### Performance Improvements

* **scheduling:** run booking reads together and carry typed IDs, offices and DOBs ([#329](https://github.com/Data-Buddies-Solutions/amd_middleware/issues/329)) ([e0c76b7](https://github.com/Data-Buddies-Solutions/amd_middleware/commit/e0c76b7a5e870d57f6ed1cbe57df9a66c5441902))

## [9.0.1](https://github.com/Data-Buddies-Solutions/amd_middleware/compare/v9.0.0...v9.0.1) (2026-11-02)


### Bug Fixes

* **scheduling:** enforce Dr. Miriam Bach's minimum patient age of 7 ([#325](https://github.com/Data-Buddies-Solutions/amd_middleware/issues/325)) ([e24e88f](https://github.com/Data-Buddies-Solutions/amd_middleware/commit/e24e88f5dc9237bc62ceed51a016324414fe6b59))

## [9.0.0](https://github.com/Data-Buddies-Solutions/amd_middleware/compare/v8.7.2...v9.0.0) (2026-10-31)


### ⚠ BREAKING CHANGES

* **scheduling:** book and reschedule requests that send patientStatus fail with "Invalid JSON body".

### Features

* **insurance:** read insurance catalog v2 ([#323](https://github.com/Data-Buddies-Solutions/amd_middleware/issues/323)) ([0ed8df8](https://github.com/Data-Buddies-Solutions/amd_middleware/commit/0ed8df8fe49a1ab587d76ebeb581429ea1ef3fff))


### Code Refactoring

* **scheduling:** remove patientStatus from booking requests ([#322](https://github.com/Data-Buddies-Solutions/amd_middleware/issues/322)) ([bd73743](https://github.com/Data-Buddies-Solutions/amd_middleware/commit/bd73743b065f5d4e13e0bcd13187459ca4d75b77))

## [8.7.2](https://github.com/Data-Buddies-Solutions/amd_middleware/compare/v8.7.1...v8.7.2) (2026-10-31)


### Bug Fixes

* **scheduling:** decide new vs established from completed AdvancedMD visits ([#314](https://github.com/Data-Buddies-Solutions/amd_middleware/issues/314)) ([42cca14](https://github.com/Data-Buddies-Solutions/amd_middleware/commit/42cca149119c03ba3e3583f03b00bd4d374c4768))

## [8.7.1](https://github.com/Data-Buddies-Solutions/amd_middleware/compare/v8.7.0...v8.7.1) (2026-10-31)


### Bug Fixes

* **deploy:** pass the Product URL and insurance refresh job to the release build ([#319](https://github.com/Data-Buddies-Solutions/amd_middleware/issues/319)) ([cabf19a](https://github.com/Data-Buddies-Solutions/amd_middleware/commit/cabf19af14f3041720e86aaf0a8a193eb9ba81fc))

## [8.7.0](https://github.com/Data-Buddies-Solutions/amd_middleware/compare/v8.6.0...v8.7.0) (2026-10-31)


### Features

* **insurance:** load the published insurance catalog from Product ([#312](https://github.com/Data-Buddies-Solutions/amd_middleware/issues/312)) ([7b033b3](https://github.com/Data-Buddies-Solutions/amd_middleware/commit/7b033b3c19bc59183470ba4297c4bc553557f47e))

## [8.6.0](https://github.com/Data-Buddies-Solutions/amd_middleware/compare/v8.5.1...v8.6.0) (2026-10-30)


### Features

* **insurance:** export the insurance catalog and validate a candidate over HTTP ([#311](https://github.com/Data-Buddies-Solutions/amd_middleware/issues/311)) ([ef474f7](https://github.com/Data-Buddies-Solutions/amd_middleware/commit/ef474f70c6b2b50e6e26befd45a3211d9e7cd280))

## [8.5.1](https://github.com/Data-Buddies-Solutions/amd_middleware/compare/v8.5.0...v8.5.1) (2026-10-30)


### Bug Fixes

* **insurance:** remove the iCare medical plans; iCare administers plans and is not one ([#309](https://github.com/Data-Buddies-Solutions/amd_middleware/issues/309)) ([f3bf319](https://github.com/Data-Buddies-Solutions/amd_middleware/commit/f3bf3191c70c65f158f05f85b3a931f77b96882b))

## [8.5.0](https://github.com/Data-Buddies-Solutions/amd_middleware/compare/v8.4.3...v8.5.0) (2026-10-29)


### Features

* **insurance:** decide plans in the openings search, with plan families and chart notes ([#307](https://github.com/Data-Buddies-Solutions/amd_middleware/issues/307)) ([94e41c1](https://github.com/Data-Buddies-Solutions/amd_middleware/commit/94e41c1f7df3ba596a59bc8f5f13a32573f2b7a1))

## [8.4.3](https://github.com/Data-Buddies-Solutions/amd_middleware/compare/v8.4.2...v8.4.3) (2026-10-27)


### Bug Fixes

* **insurance:** decide self-pay from an explicit selfPay request flag ([#304](https://github.com/Data-Buddies-Solutions/amd_middleware/issues/304)) ([3bec3ee](https://github.com/Data-Buddies-Solutions/amd_middleware/commit/3bec3eeb7d9438b71518fee8a059e97902e015f9))
* **session:** log in again when AdvancedMD rejects the session token ([#305](https://github.com/Data-Buddies-Solutions/amd_middleware/issues/305)) ([ea9bf91](https://github.com/Data-Buddies-Solutions/amd_middleware/commit/ea9bf9101c39fe2fca123953d919338ded028a0c))

## [8.4.2](https://github.com/Data-Buddies-Solutions/amd_middleware/compare/v8.4.1...v8.4.2) (2026-10-26)


### Bug Fixes

* **insurance:** route Leon Medical Center patients to their Leon coordinator ([#302](https://github.com/Data-Buddies-Solutions/amd_middleware/issues/302)) ([abcd044](https://github.com/Data-Buddies-Solutions/amd_middleware/commit/abcd044e32f7d861cfca0aec963c1ed5a1849147))

## [8.4.1](https://github.com/Data-Buddies-Solutions/amd_middleware/compare/v8.4.0...v8.4.1) (2026-10-25)


### Bug Fixes

* **patient:** drop the unused ssn input from add-patient ([#299](https://github.com/Data-Buddies-Solutions/amd_middleware/issues/299)) ([8c5b31e](https://github.com/Data-Buddies-Solutions/amd_middleware/commit/8c5b31e7a7d77a879a68be5ed9c3d2fc4cd5628f))

## [8.4.0](https://github.com/Data-Buddies-Solutions/amd_middleware/compare/v8.3.3...v8.4.0) (2026-10-22)


### Features

* **patient:** find appointments from the patient's own visits ([#273](https://github.com/Data-Buddies-Solutions/amd_middleware/issues/273)) ([56fbd11](https://github.com/Data-Buddies-Solutions/amd_middleware/commit/56fbd11cb11bc00658763c1992ff31684dfe7195))

## [8.3.3](https://github.com/Data-Buddies-Solutions/amd_middleware/compare/v8.3.2...v8.3.3) (2026-10-22)


### Bug Fixes

* **advancedmd:** wait for cancelled month reads before returning ([#291](https://github.com/Data-Buddies-Solutions/amd_middleware/issues/291)) ([0b8ed4e](https://github.com/Data-Buddies-Solutions/amd_middleware/commit/0b8ed4e2c747a8cbeacef1da6b62c83eb3ec2b0d))
* **patient:** fail closed when a patient search is incomplete ([#295](https://github.com/Data-Buddies-Solutions/amd_middleware/issues/295)) ([e7aba03](https://github.com/Data-Buddies-Solutions/amd_middleware/commit/e7aba03cc06a9501290c492e4602c8a062a04aef))
* **patient:** parse patient IDs, phones, names and DOBs once ([#294](https://github.com/Data-Buddies-Solutions/amd_middleware/issues/294)) ([eb0b7ed](https://github.com/Data-Buddies-Solutions/amd_middleware/commit/eb0b7ed2180c1f20c33d8cc20a3e3fb5f8cd5a84))

## [8.3.2](https://github.com/Data-Buddies-Solutions/amd_middleware/compare/v8.3.1...v8.3.2) (2026-10-22)


### Bug Fixes

* **domain:** build each environment's office registry from one table ([#288](https://github.com/Data-Buddies-Solutions/amd_middleware/issues/288)) ([ed798d2](https://github.com/Data-Buddies-Solutions/amd_middleware/commit/ed798d228b24ec3677bb5ebf37167b25da384368))

## [8.3.1](https://github.com/Data-Buddies-Solutions/amd_middleware/compare/v8.3.0...v8.3.1) (2026-10-22)


### Bug Fixes

* **scheduling:** decide every slot on one interval model ([#285](https://github.com/Data-Buddies-Solutions/amd_middleware/issues/285)) ([5d0b192](https://github.com/Data-Buddies-Solutions/amd_middleware/commit/5d0b19205589bb6e7d583c7dcd4954c6a9f2e637))

## [8.3.0](https://github.com/Data-Buddies-Solutions/amd_middleware/compare/v8.2.0...v8.3.0) (2026-10-22)


### Features

* **observability:** log latency for every AdvancedMD call ([#284](https://github.com/Data-Buddies-Solutions/amd_middleware/issues/284)) ([4be4f5e](https://github.com/Data-Buddies-Solutions/amd_middleware/commit/4be4f5e0949d3bd3365e2e64420123d7b9d75e9f))


### Bug Fixes

* **advancedmd:** classify provider errors by type, not message ([#274](https://github.com/Data-Buddies-Solutions/amd_middleware/issues/274)) ([55af6e0](https://github.com/Data-Buddies-Solutions/amd_middleware/commit/55af6e06d8c5044fbf65a4382df5f0212471c12a))
* **domain:** use Eastern dates for insurance end dates and ages ([#278](https://github.com/Data-Buddies-Solutions/amd_middleware/issues/278)) ([fa7f944](https://github.com/Data-Buddies-Solutions/amd_middleware/commit/fa7f944f1d6b82669cc9e963e316426df73c42de))
* **http:** keep the slots retry hint and share the insurance error contract ([#281](https://github.com/Data-Buddies-Solutions/amd_middleware/issues/281)) ([b862938](https://github.com/Data-Buddies-Solutions/amd_middleware/commit/b862938c36c87018e431c95334f8ad0b2e2e5f45))
* **http:** log the panic type and stack, never its message ([#279](https://github.com/Data-Buddies-Solutions/amd_middleware/issues/279)) ([4985c67](https://github.com/Data-Buddies-Solutions/amd_middleware/commit/4985c67b4179799f1bb99d9c786722b58056349c))
* **scheduling:** report the provider category when a pre-booking read fails ([#275](https://github.com/Data-Buddies-Solutions/amd_middleware/issues/275)) ([ae3815d](https://github.com/Data-Buddies-Solutions/amd_middleware/commit/ae3815d52a93ca03b852ce9d09168e6f3a1f901f))
* validate add-patient DOB and reject unknown routing rules ([#280](https://github.com/Data-Buddies-Solutions/amd_middleware/issues/280)) ([b3f9bc7](https://github.com/Data-Buddies-Solutions/amd_middleware/commit/b3f9bc74e8211d4abd3ef0e18842488789c72284))


### Performance Improvements

* **http:** stop logging successful readiness probes ([#283](https://github.com/Data-Buddies-Solutions/amd_middleware/issues/283)) ([89986a2](https://github.com/Data-Buddies-Solutions/amd_middleware/commit/89986a26db6399654d1a5772d424c3f6a651bc6a))

## [8.2.0](https://github.com/Data-Buddies-Solutions/amd_middleware/compare/v8.1.0...v8.2.0) (2026-10-22)


### Features

* **observability:** log whether patient searches were complete ([#271](https://github.com/Data-Buddies-Solutions/amd_middleware/issues/271)) ([2906a9a](https://github.com/Data-Buddies-Solutions/amd_middleware/commit/2906a9a8a3f856e285d020e5f26bf0e352362cd8))


### Bug Fixes

* **http:** decode every request strictly ([#270](https://github.com/Data-Buddies-Solutions/amd_middleware/issues/270)) ([f44db40](https://github.com/Data-Buddies-Solutions/amd_middleware/commit/f44db406e6a15f0655d9b7e0a7f74f3ca10a7736))
* **patient:** answer resolve within the voice agent deadline ([#268](https://github.com/Data-Buddies-Solutions/amd_middleware/issues/268)) ([469bc1f](https://github.com/Data-Buddies-Solutions/amd_middleware/commit/469bc1f81ccea8122ca74ea11d45b3a7a24ccadc))

## [8.1.0](https://github.com/Data-Buddies-Solutions/amd_middleware/compare/v8.0.0...v8.1.0) (2026-10-21)


### Features

* **scheduling:** record referring doctor phone and address in booking comments ([#265](https://github.com/Data-Buddies-Solutions/amd_middleware/issues/265)) ([f73e419](https://github.com/Data-Buddies-Solutions/amd_middleware/commit/f73e41930c0f2753078990b88fe6818ba30279ee))

## [8.0.0](https://github.com/Data-Buddies-Solutions/amd_middleware/compare/v7.0.0...v8.0.0) (2026-10-17)


### ⚠ BREAKING CHANGES

* **scheduling:** require cancellation tokens ([#262](https://github.com/Data-Buddies-Solutions/amd_middleware/issues/262))

### Code Refactoring

* **scheduling:** require cancellation tokens ([#262](https://github.com/Data-Buddies-Solutions/amd_middleware/issues/262)) ([b4e05c6](https://github.com/Data-Buddies-Solutions/amd_middleware/commit/b4e05c6940bb8bbdfbfc6734af5c1a8739385215))

## [7.0.0](https://github.com/Data-Buddies-Solutions/amd_middleware/compare/v6.3.1...v7.0.0) (2026-10-16)


### ⚠ BREAKING CHANGES

* **scheduling:** remove unused request fields ([#260](https://github.com/Data-Buddies-Solutions/amd_middleware/issues/260))

### Code Refactoring

* **scheduling:** remove unused request fields ([#260](https://github.com/Data-Buddies-Solutions/amd_middleware/issues/260)) ([499d31a](https://github.com/Data-Buddies-Solutions/amd_middleware/commit/499d31aa0a326f62b0be003466f61966447b7f63))

## [6.3.1](https://github.com/Data-Buddies-Solutions/amd_middleware/compare/v6.3.0...v6.3.1) (2026-10-16)


### Bug Fixes

* **insurance:** recognize Emboss Specialty carrier rename ([#258](https://github.com/Data-Buddies-Solutions/amd_middleware/issues/258)) ([34f73c5](https://github.com/Data-Buddies-Solutions/amd_middleware/commit/34f73c5afc2aeca82eafb60bbd8131dcab89553e))

## [6.3.0](https://github.com/Data-Buddies-Solutions/amd_middleware/compare/v6.2.3...v6.3.0) (2026-10-15)


### Features

* **domain:** include North Miami Beach Optical in Hollywood appointment lookups ([#254](https://github.com/Data-Buddies-Solutions/amd_middleware/issues/254)) ([bfea96c](https://github.com/Data-Buddies-Solutions/amd_middleware/commit/bfea96c6de42f97900d1ede2a0063f35f190a2fc))

## [6.2.3](https://github.com/Data-Buddies-Solutions/amd_middleware/compare/v6.2.2...v6.2.3) (2026-10-15)


### Bug Fixes

* **domain:** read appointment types from one catalog ([ed832be](https://github.com/Data-Buddies-Solutions/amd_middleware/commit/ed832be1d8a9b560ed2dfae287103fe198fbae49))
* **scheduling:** remove unused scheduler availability Search mode ([4e9deee](https://github.com/Data-Buddies-Solutions/amd_middleware/commit/4e9deeebb8428f301c0cc9bb6af4e36023961082))

## [6.2.2](https://github.com/Data-Buddies-Solutions/amd_middleware/compare/v6.2.1...v6.2.2) (2026-10-14)


### Bug Fixes

* **scheduling:** exclude slots past provider work hours ([#249](https://github.com/Data-Buddies-Solutions/amd_middleware/issues/249)) ([b18ab4f](https://github.com/Data-Buddies-Solutions/amd_middleware/commit/b18ab4f96a8799981d581d67f4bb53c03920b147))

## [6.2.1](https://github.com/Data-Buddies-Solutions/amd_middleware/compare/v6.2.0...v6.2.1) (2026-10-09)


### Bug Fixes

* **insurance:** ask Simply Medicaid callers for the subscriber number ([#246](https://github.com/Data-Buddies-Solutions/amd_middleware/issues/246)) ([355184f](https://github.com/Data-Buddies-Solutions/amd_middleware/commit/355184f2823bed1b87caa4278ae27cbeda968173))

## [6.2.0](https://github.com/Data-Buddies-Solutions/amd_middleware/compare/v6.1.1...v6.2.0) (2026-10-08)


### Features

* **insurance:** add reason and callerNotice to insurance decisions ([#244](https://github.com/Data-Buddies-Solutions/amd_middleware/issues/244)) ([8418897](https://github.com/Data-Buddies-Solutions/amd_middleware/commit/841889706f6cc8820e5e031e8e59fc51976d2b19))

## [6.1.1](https://github.com/Data-Buddies-Solutions/amd_middleware/compare/v6.1.0...v6.1.1) (2026-10-07)


### Bug Fixes

* **patient:** send 0000 as self-pay subscriber number ([#242](https://github.com/Data-Buddies-Solutions/amd_middleware/issues/242)) ([7c9e2db](https://github.com/Data-Buddies-Solutions/amd_middleware/commit/7c9e2dbd6763f351ee6660949975e297e0046899))

## [6.1.0](https://github.com/Data-Buddies-Solutions/amd_middleware/compare/v6.0.0...v6.1.0) (2026-10-06)


### Features

* **insurance:** list every plan's result at an office ([#240](https://github.com/Data-Buddies-Solutions/amd_middleware/issues/240)) ([d1a621c](https://github.com/Data-Buddies-Solutions/amd_middleware/commit/d1a621cb35bb3b2c480ac5b1914018d9cedbd8b4))

## [6.0.0](https://github.com/Data-Buddies-Solutions/amd_middleware/compare/v5.2.9...v6.0.0) (2026-10-05)


### ⚠ BREAKING CHANGES

* **insurance:** resolve caller plan names to plan IDs and remove Stedi eligibility ([#238](https://github.com/Data-Buddies-Solutions/amd_middleware/issues/238))

### Features

* **insurance:** resolve caller plan names to plan IDs and remove Stedi eligibility ([#238](https://github.com/Data-Buddies-Solutions/amd_middleware/issues/238)) ([84b57f4](https://github.com/Data-Buddies-Solutions/amd_middleware/commit/84b57f4e94024e3b4ee6bd5bd314a35dfe50555c))

## [5.2.9](https://github.com/Data-Buddies-Solutions/amd_middleware/compare/v5.2.8...v5.2.9) (2026-10-02)


### Bug Fixes

* **scheduling:** block under-7 routine vision at Spring Hill during slot search ([#236](https://github.com/Data-Buddies-Solutions/amd_middleware/issues/236)) ([3cbe5b4](https://github.com/Data-Buddies-Solutions/amd_middleware/commit/3cbe5b454ebd11c30650cb2dcb877ab0941df806))

## [5.2.8](https://github.com/Data-Buddies-Solutions/amd_middleware/compare/v5.2.7...v5.2.8) (2026-10-01)


### Bug Fixes

* **scheduling:** read slot inventory by month to stop AdvancedMD throttling ([#234](https://github.com/Data-Buddies-Solutions/amd_middleware/issues/234)) ([39e0798](https://github.com/Data-Buddies-Solutions/amd_middleware/commit/39e07983f3d86698ea4f7c88efd3d91accb33856))

## [5.2.7](https://github.com/Data-Buddies-Solutions/amd_middleware/compare/v5.2.6...v5.2.7) (2026-10-01)


### Bug Fixes

* **scheduling:** reuse cached setup and resend reads on dead connections ([#232](https://github.com/Data-Buddies-Solutions/amd_middleware/issues/232)) ([fd1fd33](https://github.com/Data-Buddies-Solutions/amd_middleware/commit/fd1fd33f25209a6d6dba882cbe24a6e091b427eb))

## [5.2.6](https://github.com/Data-Buddies-Solutions/amd_middleware/compare/v5.2.5...v5.2.6) (2026-09-29)


### Bug Fixes

* fail closed on unverified patient and scheduler reads ([#229](https://github.com/Data-Buddies-Solutions/amd_middleware/issues/229)) ([6e4af4a](https://github.com/Data-Buddies-Solutions/amd_middleware/commit/6e4af4a507e8f4b1a3fbdb6cd9dd14abf00f6649))

## [5.2.5](https://github.com/Data-Buddies-Solutions/amd_middleware/compare/v5.2.4...v5.2.5) (2026-09-29)


### Bug Fixes

* **build:** build production with Go 1.27.1 ([#226](https://github.com/Data-Buddies-Solutions/amd_middleware/issues/226)) ([fcc0c85](https://github.com/Data-Buddies-Solutions/amd_middleware/commit/fcc0c8509478b370b605430a622a7f07db5aeba6))

## [5.2.4](https://github.com/Data-Buddies-Solutions/amd_middleware/compare/v5.2.3...v5.2.4) (2026-09-29)


### Dependencies

* update to Go 1.27.1 and latest modules ([#223](https://github.com/Data-Buddies-Solutions/amd_middleware/issues/223)) ([78fa4f4](https://github.com/Data-Buddies-Solutions/amd_middleware/commit/78fa4f4716d0044d6e09487bf728d13057aa98e9))

## [5.2.3](https://github.com/Data-Buddies-Solutions/amd_middleware/compare/v5.2.2...v5.2.3) (2026-09-29)


### Bug Fixes

* remove dead code and comments, correct write-timeout and patient-ID handling ([#214](https://github.com/Data-Buddies-Solutions/amd_middleware/issues/214)) ([be762d1](https://github.com/Data-Buddies-Solutions/amd_middleware/commit/be762d15eede20d185e2b4517c62c94c912082bf))

## [5.2.2](https://github.com/Data-Buddies-Solutions/amd_middleware/compare/v5.2.1...v5.2.2) (2026-09-28)


### Bug Fixes

* filter patient candidate lookups by date of birth ([#218](https://github.com/Data-Buddies-Solutions/amd_middleware/issues/218)) ([88a22d9](https://github.com/Data-Buddies-Solutions/amd_middleware/commit/88a22d91d22d2461f65acd285dc7da74f7845fd4))

## [5.2.1](https://github.com/Data-Buddies-Solutions/amd_middleware/compare/v5.2.0...v5.2.1) (2026-09-27)


### Bug Fixes

* harden login, session, auth, and slot generation ([#211](https://github.com/Data-Buddies-Solutions/amd_middleware/issues/211)) ([e1a6969](https://github.com/Data-Buddies-Solutions/amd_middleware/commit/e1a69699df402cc96fe463080ba7675128db16b2))
* use Austin Bach for Hollywood medical eligibility ([#213](https://github.com/Data-Buddies-Solutions/amd_middleware/issues/213)) ([0a32f63](https://github.com/Data-Buddies-Solutions/amd_middleware/commit/0a32f637ab83eaac1cbd0dd75017c54ebd113e58))

## [5.2.0](https://github.com/Data-Buddies-Solutions/amd_middleware/compare/v5.1.0...v5.2.0) (2026-09-24)


### Features

* **eligibility:** configure Sweetwater medical and optical providers ([#208](https://github.com/Data-Buddies-Solutions/amd_middleware/issues/208)) ([5d3a0ec](https://github.com/Data-Buddies-Solutions/amd_middleware/commit/5d3a0ec44336d52e652613074fe2d7063f733456))

## [5.1.0](https://github.com/Data-Buddies-Solutions/amd_middleware/compare/v5.0.5...v5.1.0) (2026-09-24)


### Features

* **eligibility:** check office providers and return visit-specific benefits ([#187](https://github.com/Data-Buddies-Solutions/amd_middleware/issues/187)) ([ca9247a](https://github.com/Data-Buddies-Solutions/amd_middleware/commit/ca9247a4c7ebe99e2ceb6d8246927f3dbb7b3406))

## [5.0.5](https://github.com/Data-Buddies-Solutions/amd_middleware/compare/v5.0.4...v5.0.5) (2026-09-21)


### Bug Fixes

* **insurance:** restore omitted office acceptance and aliases ([#204](https://github.com/Data-Buddies-Solutions/amd_middleware/issues/204)) ([37faaa2](https://github.com/Data-Buddies-Solutions/amd_middleware/commit/37faaa2a84b4f7d6d977c52c0f5c0fcb422d5401))
* **scheduling:** remove chart insurance gates from availability and booking ([#206](https://github.com/Data-Buddies-Solutions/amd_middleware/issues/206)) ([1d5caa3](https://github.com/Data-Buddies-Solutions/amd_middleware/commit/1d5caa372627071e2b177d2d34517d42f3f9847e))

## [5.0.4](https://github.com/Data-Buddies-Solutions/amd_middleware/compare/v5.0.3...v5.0.4) (2026-09-21)


### Bug Fixes

* verify routine-vision insurance by carrier identity ([#201](https://github.com/Data-Buddies-Solutions/amd_middleware/issues/201)) ([5b0c7f8](https://github.com/Data-Buddies-Solutions/amd_middleware/commit/5b0c7f8c4809b94a858b05c0ac76cd35bc05eeb4))

## [5.0.3](https://github.com/Data-Buddies-Solutions/amd_middleware/compare/v5.0.2...v5.0.3) (2026-09-20)


### Bug Fixes

* own insurance replacement and preserve recovery contracts ([#199](https://github.com/Data-Buddies-Solutions/amd_middleware/issues/199)) ([173e3e4](https://github.com/Data-Buddies-Solutions/amd_middleware/commit/173e3e4ddd6a02ff2cfe4caf9204c39791521dfb))

## [5.0.2](https://github.com/Data-Buddies-Solutions/amd_middleware/compare/v5.0.1...v5.0.2) (2026-09-20)


### Bug Fixes

* preserve middleware read failures and isolate refresh cancellation ([#186](https://github.com/Data-Buddies-Solutions/amd_middleware/issues/186)) ([a34ba76](https://github.com/Data-Buddies-Solutions/amd_middleware/commit/a34ba7665f79997f2a300b268156ce2c1aa5f81d))

## [5.0.1](https://github.com/Data-Buddies-Solutions/amd_middleware/compare/v5.0.0...v5.0.1) (2026-09-18)


### Bug Fixes

* **insurance:** use resolved plan names in vision responses ([#195](https://github.com/Data-Buddies-Solutions/amd_middleware/issues/195)) ([f60a00b](https://github.com/Data-Buddies-Solutions/amd_middleware/commit/f60a00b5bbace777e9d694a4c7e7b09ee479cb53))
* **scheduling:** remove hospital keyword booking requirement ([#197](https://github.com/Data-Buddies-Solutions/amd_middleware/issues/197)) ([907ed03](https://github.com/Data-Buddies-Solutions/amd_middleware/commit/907ed03a6d978a22cb8885c7a41859104e9b348a))

## [5.0.0](https://github.com/Data-Buddies-Solutions/amd_middleware/compare/v4.1.0...v5.0.0) (2026-09-18)


### ⚠ BREAKING CHANGES

* **insurance:** Insurance decisions remove canRegister. Consumers use participation == accepted for registration and insurance updates.

### Bug Fixes

* **insurance:** use accepted plans for registration ([#193](https://github.com/Data-Buddies-Solutions/amd_middleware/issues/193)) ([0e12d84](https://github.com/Data-Buddies-Solutions/amd_middleware/commit/0e12d84610dea98fcde9910488588a61bcc12e77))

## [4.1.0](https://github.com/Data-Buddies-Solutions/amd_middleware/compare/v4.0.0...v4.1.0) (2026-09-17)


### Features

* **scheduling:** own appointment metadata and reschedule writes ([#190](https://github.com/Data-Buddies-Solutions/amd_middleware/issues/190)) ([afb7fd1](https://github.com/Data-Buddies-Solutions/amd_middleware/commit/afb7fd117b0541225c90c3059e0c04a8a4e14f21))


### Bug Fixes

* **insurance:** centralize plan decisions and enforce scheduling requirements ([#191](https://github.com/Data-Buddies-Solutions/amd_middleware/issues/191)) ([30eb724](https://github.com/Data-Buddies-Solutions/amd_middleware/commit/30eb72405274d7cc5444930ba6e8bb178f4fd025))

## [4.0.0](https://github.com/Data-Buddies-Solutions/amd_middleware/compare/v3.1.2...v4.0.0) (2026-09-17)


### ⚠ BREAKING CHANGES

* **patient:** firstName + dob resolves in middleware and no longer returns the broad candidates/source/complete response.

### Bug Fixes

* **patient:** resolve first-name and DOB matches in middleware ([#188](https://github.com/Data-Buddies-Solutions/amd_middleware/issues/188)) ([d5a6c41](https://github.com/Data-Buddies-Solutions/amd_middleware/commit/d5a6c41450083c06db8e3bdbf6b18532a7d4484b))

## [3.1.2](https://github.com/Data-Buddies-Solutions/amd_middleware/compare/v3.1.1...v3.1.2) (2026-09-10)


### Bug Fixes

* **patient:** retain candidates when provider undercounts results ([#183](https://github.com/Data-Buddies-Solutions/amd_middleware/issues/183)) ([57bdf85](https://github.com/Data-Buddies-Solutions/amd_middleware/commit/57bdf8521d599a7209d3532004f20579775067a0))

## [3.1.1](https://github.com/Data-Buddies-Solutions/amd_middleware/compare/v3.1.0...v3.1.1) (2026-09-10)


### Bug Fixes

* **patient:** paginate candidate lookups before resolution ([#181](https://github.com/Data-Buddies-Solutions/amd_middleware/issues/181)) ([1b2289c](https://github.com/Data-Buddies-Solutions/amd_middleware/commit/1b2289c002435e3bd463f46610453ed95f0b2e53))

## [3.1.0](https://github.com/Data-Buddies-Solutions/amd_middleware/compare/v3.0.1...v3.1.0) (2026-09-10)


### Features

* **patient:** return complete first-name lookup candidates ([#179](https://github.com/Data-Buddies-Solutions/amd_middleware/issues/179)) ([89a5eff](https://github.com/Data-Buddies-Solutions/amd_middleware/commit/89a5effc292887e6a540af0472e320c4dddb6622))

## [3.0.1](https://github.com/Data-Buddies-Solutions/amd_middleware/compare/v3.0.0...v3.0.1) (2026-09-09)


### Bug Fixes

* **observability:** preserve correlated provider error diagnostics ([#177](https://github.com/Data-Buddies-Solutions/amd_middleware/issues/177)) ([4af7054](https://github.com/Data-Buddies-Solutions/amd_middleware/commit/4af7054eeabd97da8dc6e03ab611c253fb994c09))

## [3.0.0](https://github.com/Data-Buddies-Solutions/amd_middleware/compare/v2.5.1...v3.0.0) (2026-09-08)


### ⚠ BREAKING CHANGES

* **scheduling:** `/api/scheduler/slots` no longer accepts 30- or 90-day ranges. Use `startDate` to choose a different 14-day window.

### Bug Fixes

* **scheduling:** bound availability to 14-day date windows ([#175](https://github.com/Data-Buddies-Solutions/amd_middleware/issues/175)) ([3439a37](https://github.com/Data-Buddies-Solutions/amd_middleware/commit/3439a3754af04dd85bb73e5c1e907055cb787e95))

## [2.5.1](https://github.com/Data-Buddies-Solutions/amd_middleware/compare/v2.5.0...v2.5.1) (2026-09-08)


### Bug Fixes

* **scheduling:** distinguish failed revalidation from slot conflicts ([#173](https://github.com/Data-Buddies-Solutions/amd_middleware/issues/173)) ([2fa7d8d](https://github.com/Data-Buddies-Solutions/amd_middleware/commit/2fa7d8d5a7e6019fc5e03eb5f0d976573623b2b0))

## [2.5.0](https://github.com/Data-Buddies-Solutions/amd_middleware/compare/v2.4.1...v2.5.0) (2026-09-07)


### Features

* add isolated sandbox deployment and GitHub tracking ([#165](https://github.com/Data-Buddies-Solutions/amd_middleware/issues/165)) ([f8b1457](https://github.com/Data-Buddies-Solutions/amd_middleware/commit/f8b14574b4075fecfd4ca3123be7e054ca040f25))


### Bug Fixes

* revert provider workflow regression ([#171](https://github.com/Data-Buddies-Solutions/amd_middleware/issues/171)) ([12f4b4b](https://github.com/Data-Buddies-Solutions/amd_middleware/commit/12f4b4b23e75142f4acce4afb37e2054de0419ea))

## [2.4.1](https://github.com/Data-Buddies-Solutions/amd_middleware/compare/v2.4.0...v2.4.1) (2026-09-06)


### Bug Fixes

* bound provider workflows and preserve incomplete reads ([#169](https://github.com/Data-Buddies-Solutions/amd_middleware/issues/169)) ([eda67ad](https://github.com/Data-Buddies-Solutions/amd_middleware/commit/eda67ad4e00db2e5afb054e92fe12e3c464ea79b))

## [2.4.0](https://github.com/Data-Buddies-Solutions/amd_middleware/compare/v2.3.1...v2.4.0) (2026-09-06)


### Features

* **scheduling:** list complete appointment inventory ([#167](https://github.com/Data-Buddies-Solutions/amd_middleware/issues/167)) ([f455345](https://github.com/Data-Buddies-Solutions/amd_middleware/commit/f4553453f4f64c03393198553013f63d45888d29))

## [2.3.1](https://github.com/Data-Buddies-Solutions/amd_middleware/compare/v2.3.0...v2.3.1) (2026-08-08)


### Bug Fixes

* **insurance:** map Aetna government vision plans to iCare ([#158](https://github.com/Data-Buddies-Solutions/amd_middleware/issues/158)) ([5277fef](https://github.com/Data-Buddies-Solutions/amd_middleware/commit/5277fef49b956f9fdd4e2beaaed735287da150b4))
* **scheduling:** preserve exact reschedule appointment types ([#160](https://github.com/Data-Buddies-Solutions/amd_middleware/issues/160)) ([e1ac96c](https://github.com/Data-Buddies-Solutions/amd_middleware/commit/e1ac96cab9a4ba48ce8832a30d62951aca4f1435))

## [2.3.0](https://github.com/Data-Buddies-Solutions/amd_middleware/compare/v2.2.1...v2.3.0) (2026-07-27)


### Features

* **scheduling:** rank requested availability ([#156](https://github.com/Data-Buddies-Solutions/amd_middleware/issues/156)) ([259963f](https://github.com/Data-Buddies-Solutions/amd_middleware/commit/259963f5e39e185aced21cebded49f700269a7fa))

## [2.2.1](https://github.com/Data-Buddies-Solutions/amd_middleware/compare/v2.2.0...v2.2.1) (2026-07-26)


### Bug Fixes

* **scheduling:** return complete daily availability ([21eeacf](https://github.com/Data-Buddies-Solutions/amd_middleware/commit/21eeacf3b60e49fc1adfd4efa2db566d8a87ebd6))

## [2.2.0](https://github.com/Data-Buddies-Solutions/amd_middleware/compare/v2.1.0...v2.2.0) (2026-07-26)


### Features

* **observability:** add minimal production signals ([#148](https://github.com/Data-Buddies-Solutions/amd_middleware/issues/148)) ([25e570b](https://github.com/Data-Buddies-Solutions/amd_middleware/commit/25e570b98dd64b6f56df2ecdd4749905ab7b0d74))
* **patient:** make mutations reconciliation-safe ([#144](https://github.com/Data-Buddies-Solutions/amd_middleware/issues/144)) ([f092e31](https://github.com/Data-Buddies-Solutions/amd_middleware/commit/f092e31e8b09498dbe02f96ae7b3d203ca7adc8b)), closes [#125](https://github.com/Data-Buddies-Solutions/amd_middleware/issues/125) [#130](https://github.com/Data-Buddies-Solutions/amd_middleware/issues/130)
* **scheduling:** make booking and cancellation reconciliation-safe ([#145](https://github.com/Data-Buddies-Solutions/amd_middleware/issues/145)) ([4d8352f](https://github.com/Data-Buddies-Solutions/amd_middleware/commit/4d8352f0ac8369e294140498793c18bfe62e69b3)), closes [#125](https://github.com/Data-Buddies-Solutions/amd_middleware/issues/125) [#132](https://github.com/Data-Buddies-Solutions/amd_middleware/issues/132)
* **scheduling:** search availability through module ([#142](https://github.com/Data-Buddies-Solutions/amd_middleware/issues/142)) ([2c2f1e4](https://github.com/Data-Buddies-Solutions/amd_middleware/commit/2c2f1e4e30b087df4eab622de34280dc46931fa3)), closes [#125](https://github.com/Data-Buddies-Solutions/amd_middleware/issues/125) [#131](https://github.com/Data-Buddies-Solutions/amd_middleware/issues/131)


### Bug Fixes

* **observability:** classify successful patient logs ([#149](https://github.com/Data-Buddies-Solutions/amd_middleware/issues/149)) ([43f9491](https://github.com/Data-Buddies-Solutions/amd_middleware/commit/43f9491a0f3c95d89a750d6a179fdcee3c3afc28))


### Performance Improvements

* **patient:** batch patient resolution reads ([#152](https://github.com/Data-Buddies-Solutions/amd_middleware/issues/152)) ([31ebcdf](https://github.com/Data-Buddies-Solutions/amd_middleware/commit/31ebcdfb8b3d2355a20845410681d422ccc3445a))
* **scheduling:** cancel appointments with signed tokens ([#151](https://github.com/Data-Buddies-Solutions/amd_middleware/issues/151)) ([0361a69](https://github.com/Data-Buddies-Solutions/amd_middleware/commit/0361a6988e05e38ebfaedb9eb048923993e96da3)), closes [#124](https://github.com/Data-Buddies-Solutions/amd_middleware/issues/124)

## [2.1.0](https://github.com/Data-Buddies-Solutions/amd_middleware/compare/v2.0.0...v2.1.0) (2026-07-25)


### Features

* **patient:** resolve through deep Patient and AdvancedMD modules ([#140](https://github.com/Data-Buddies-Solutions/amd_middleware/issues/140)) ([1128bac](https://github.com/Data-Buddies-Solutions/amd_middleware/commit/1128bac028edc3255cc765f8ef255f22a6d562ee)), closes [#125](https://github.com/Data-Buddies-Solutions/amd_middleware/issues/125) [#129](https://github.com/Data-Buddies-Solutions/amd_middleware/issues/129)

## [Unreleased] - 2026-07-01

### Routine Vision Same-Start Windows

- Limited Hollywood and Sweetwater routine-vision double booking to 8:30-10:45
  AM and 1:30-2:30 PM Monday-Thursday, and 8:30-11:45 AM on Friday.

## [Unreleased] - 2026-05-24

### LiveKit Middleware Hardening

- Removed the legacy `/api/token` ElevenLabs webhook path. The LiveKit agent
  calls middleware tools directly with its middleware API token; AdvancedMD
  credentials and session tokens now stay server-side.
- Changed cancellation to require `appointmentId` and `patientId`, with
  middleware reloading upcoming appointments to verify patient ownership before
  calling AdvancedMD.
- Made signed `bookingToken` the default booking path. Raw scheduler-field
  booking is disabled unless `ALLOW_RAW_SLOT_BOOKING=true`.
- Reduced server logs to request metadata, office/routing context, counts, and
  outcome/error summaries without request bodies, response bodies, patient
  identifiers, appointment identifiers, phone numbers, names, or DOBs.
- Hardened AdvancedMD/XMLRPC error handling so non-2xx and malformed responses
  are surfaced as upstream errors instead of being treated as empty results.
- Cached AdvancedMD scheduler setup in memory for six hours while keeping
  appointment and block-hold reads live for each availability search.
- Increased the shared AdvancedMD HTTP transport connection pool for concurrent
  voice-call traffic.
- Moved Bach `force: 1` booking decisions onto signed availability
  `bookingToken` payloads and removed the Bach-only booking-time appointment,
  block-hold, lock, and post-verification guardrail calls.
- Updated README/API docs, environment examples, CI checks, and release
  artifact generation to match the current production contract.

## [Unreleased] - 2026-05-21

### Slot Booking Tokens

- Added signed `bookingToken` values to availability slots so callers can book
  the selected slot without exposing raw AMD `columnId`, `profileId`,
  `startDatetime`, or `duration` to the model.
- Extended appointment booking to accept `bookingToken`, verify the token's
  signature, expiry, and office, then expand the slot details server-side before
  the existing booking validations.
- Added `BOOKING_TOKEN_SECRET` with fallback to `API_SECRET` for deployments
  that do not need a separate slot-token secret yet.

### Bach Same-Start Double Booking

- Added per-column Dr. Bach same-start capacity of 2. Availability now keeps a
  Bach slot visible when exactly one appointment already starts at that time,
  while still blocking different-start duration overlaps and block holds.
- Added `sameStartBooked`, `sameStartCapacity`, and `requiresForce` metadata on
  partially booked availability slots.
- Added server-owned AMD `force: 1` booking support for Bach slots using the
  signed availability `bookingToken`'s `requiresForce` decision.
- Non-Bach columns now remain single-booked even when AMD reports
  `maxApptsPerSlot > 1`; only Bach columns can show a second same-start slot.

## [Unreleased] - 2026-05-14

### Hollywood and Sweetwater Scheduler Support

- Added a compact agent-facing availability response for
  `/api/scheduler/availability`: `status`, `outcome`, `availabilityFound`,
  `shouldRetrySameSearch`, `nextAction`, and flat bookable `slots`.
- The exhausted 14-day no-availability result now returns
  `outcome: "no_availability"`, `searchedFrom`, `searchedThrough`, and
  no-retry guidance, so the agent should stop re-calling `get_availability` for
  the same window.
- If appointment data is unavailable during the search, the endpoint now returns
  `outcome: "availability_search_incomplete"` and `shouldRetrySameSearch: true`;
  after one retry, the agent should ask for different preferences instead of
  treating the window as exhausted no-availability.
- Added Hollywood and Sweetwater office configs, phone mappings, scheduler
  columns, routine-vision lanes, and provider age rules.
- Added Hollywood and Sweetwater medical insurance routing from the 7/7/2026
  Abita list's A.Bach column, mapping accepted plans to existing network carrier
  IDs and routing them through `bach_only`.
- Added office lookup support for E.164, 11-digit US, 10-digit US, formatted
  phone numbers, office IDs, and office display names.
- Extended routine-vision appointment type validation to any office with an
  `optical_only` routing lane.
- Added DOB-aware provider filtering for availability and booking.
- Removed the old local CLI experiment and its Cobra dependencies; the repo now
  ships only the HTTP API binary from `cmd/api`.
- Bumped Go module dependencies `golang.org/x/net` to `v0.54.0` and
  `golang.org/x/text` to `v0.37.0`.
- Rewrote README, multi-office docs, and AdvancedMD API notes to match the
  current middleware state.

## [Unreleased] - 2026-03-23

### Availability Audit — Bug Fixes, Performance, and Patient Lookup

Comprehensive audit of the availability endpoint uncovered multiple bugs causing booked slots to appear as available in production. Also added parallel fetching, working-day skip optimization, phone-based patient lookup, and a new combined patient-lookup endpoint.

#### Fixed

- **Ghost entries dropping real appointments** — `GetAppointments`/`GetBlockHolds` used pre-allocated slices with `continue` on parse errors, leaving zero-value entries that silently replaced real appointments. Now uses `append` so skipped entries don't leave ghosts.
- **All-or-nothing error propagation** — If any single column's appointment fetch failed, ALL columns' data was discarded and the handler proceeded with empty data (showing every slot as open). Now per-column errors are isolated — failed columns are logged and omitted; successful columns are preserved.
- **14-day search window shrinking on non-working days** — The `attempt` counter incremented even when days were skipped (weekends, non-working days), reducing the effective search window. Now uses calendar date comparison (`maxDate = startDate + 14 days`) so skipped days don't consume the budget.
- **Past dates not rejected** — Same-day was blocked but past dates (e.g., 3 days ago) passed through and returned stale "available" slots. Now rejects any date <= today.
- **HandleGetPatientAppointments inline datetime parsing** — Used only 2 formats, inconsistent with the 5-format `ParseDateTime`. Now calls the shared helper.

#### Added

- **`ParseDateTime` helper** (`clients/advancedmd_rest.go`) — Robust datetime parser trying 5 formats (ISO 8601, RFC3339, RFC3339Nano, fractional seconds). Strips timezone for consistent wall-clock comparisons. Exported and used by all datetime parsing paths.
- **Single-object JSON fallback** — `GetAppointments`/`GetBlockHolds` now handle AMD's single-vs-array response quirk (tries `[{...}]` then `{...}`), matching the XMLRPC client's existing pattern.
- **`LookupPatientByPhone`** (`clients/advancedmd_xmlrpc.go`) — New XMLRPC method using AMD's `@phone` parameter. Extracted `parseLookupResponse` as shared helper for both name and phone lookups.
- **`POST /api/patient-lookup`** — Combined endpoint: phone → patient identity + insurance routing + upcoming appointments in one call. Designed for precall/early-call agent use.
- **Phone support on `POST /api/verify-patient`** — Accepts optional `phone` field as alternative to `lastName`.
- **`StripToDigits` exported** (`domain/office.go`) — Previously unexported, now available to handlers.

#### Improved

- **Parallel appointment + block hold fetching** — Independent data fetched concurrently per day searched (~2x faster per day).
- **Working-day skip** — Before making API calls, checks if any allowed column works that weekday. Skips non-working days entirely (zero API calls). For Dr. Licht (Wed-Thu only), a typical search saves 5 out of 8 days of API calls.
- **Dead error return removed** — `GetAppointmentsForColumns`/`GetBlockHoldsForColumns` now return just the map (error was always nil after per-column isolation).
- **`HandleGetPatientAppointments` deduplicated** — Was 100+ lines of copy-paste from `fetchUpcomingAppointments`. Now calls the shared helper.

#### Changed

- **`CLAUDE.md`** — Dr. Bach `maxApptsPerSlot` corrected from `0 (unlimited)` to `1` (confirmed via AMD 4186 error in production call).

---

## [Unreleased] - 2026-03-13

### Reschedule Flow + Cancel Fix

Agent can now handle rescheduling directly instead of transferring. Uses existing tools in sequence: verify → confirm_appt → get_availability → book_appt → cancel_appt. Books new appointment before cancelling old one to protect the patient.

#### Changed

- **`internal/clients/advancedmd_rest.go`** — Removed `noshowreasonid` from cancel request body. AMD returns HTTP 500 when it's included; works with just `{"id": appointmentID}`. Removed `cancelNoshowReasonID` constant.
- **`internal/clients/advancedmd_rest_test.go`** — Removed `noshowreasonid` assertion from `TestCancelAppointment_Success`
- **`internal/workspace/TOOLS.md`** — Added "Rescheduling" section (book-first-then-cancel flow); updated intent routing (reschedule no longer transfers); updated transfer_to_number (removed reschedule from transfer reasons)
- **`internal/workspace/SOUL.md`** — "Stay in your lane" updated to include rescheduling as a capability
- **`README.md`** — Removed "hardcoded no-show reason ID (23)" from cancel endpoint docs

---

## [Unreleased] - 2026-03-10

### Preauthorization — 14-Day Minimum Lead Time for HMO/Managed Care Plans

8 insurance plans require preauthorization before scheduling. The `add-patient` response now includes `preauthRequired: true` for these plans, and the availability endpoint enforces a 14-day minimum — if the requested date is too soon, it auto-advances to 14 days out.

#### Added

- **`internal/domain/insurance.go`** — `PreauthRequired bool` field on `InsuranceEntry`. Flagged on: Humana Gold Plus, Humana Medicaid, United Healthcare HMO, Aetna HMO, Florida Blue Medicare HMO, Cigna HMO, Tricare Prime, Tricare Forever
- **`internal/http/handlers.go`** — `preauthRequired` field on `AddPatientResponse`; `preauthRequired` param on `AvailabilityRequest`; `enforcePreauthMinDate()` function that auto-advances dates < 14 days out
- **`internal/http/handlers_test.go`** — `TestEnforcePreauthMinDate` with 5 cases (tomorrow, 7d, 13d, exactly 14d, 30d)
- **`internal/workspace/TOOLS.md`** — Agent prompt: preauth insurance list, patient explanation script, `preauthRequired` param on `get_availability`

### Insurance Updates — New Plans + Renamed Humana Gold

#### Added

- **`internal/domain/insurance.go`** — Aetna HMO, United Healthcare HMO, Florida Blue Medicare HMO, Tricare Forever, BCBS Medicare HMO alias
- **`INSURANCE_CROSSWALK.md`** — Updated tables and plan counts

#### Changed

- **`internal/domain/insurance.go`** — Renamed `humana gold` → `humana gold plus`

---

### Patient Lookup — Send FirstName to AMD for Accurate Matching

Patients with common last names (e.g., "Gonzalez" — 1042 results across 21 pages) were returning `not_found` because the middleware only read page 1 of AMD's paginated `lookuppatient` response. The fix sends `"LastName,FirstName"` in the XMLRPC `@name` field, letting AMD filter server-side and return exact matches instead of thousands of paginated results.

#### Changed

- **`internal/clients/advancedmd_xmlrpc.go`** — `LookupPatient` now accepts `firstName` parameter. When provided, sends `@name` as `"LastName,FirstName"` instead of just `"LastName"`
- **`internal/http/handlers.go`** — `verify-patient` handler now normalizes and passes `firstName` through to `LookupPatient`
- **`internal/workspace/TOOLS.md`** — Agent prompt updated: first name is now required for `verify_patient`, agent asks caller to spell both first and last name
- **`README.md`** — Updated `verify-patient` docs to reflect firstName importance and AMD filtering behavior

---

## [Unreleased] - 2026-03-05

### Availability Slot Calculation — Separate AMD 4101 / 4186 Conflict Checks

Agent tried to book Dr. Licht at 12:15 PM on a day where Bourque was booked at 12:00 with a 30-min duration (covering 12:00–12:30). AMD returned HTTP 409 with error 4101: "Can't add appointment: Overlaps existing appointment." The scheduler had shown 12:15 as available because it lumped all overlapping appointments into a single count and compared against `maxApptsPerSlot=2`.

AMD enforces two independent booking conflict rules:

| Error | Rule | Meaning |
|-------|------|---------|
| **4101** | Duration overlap | Cannot book inside another appointment's `[start, start+duration)` — hard block, `maxApptsPerSlot` irrelevant |
| **4186** | Same-start capacity | Too many appointments starting at the exact same time — controlled by `maxApptsPerSlot` |

#### Changed

- **`internal/http/handlers.go`** — Split single `countOverlappingAppointments()` into two functions:
  - `hasOverlappingAppointment()` — checks if any appointment from a DIFFERENT start time extends into the slot (AMD 4101). Runs unconditionally, including for unlimited columns (Dr. Bach, `maxApptsPerSlot=0`). Returns bool — hard block.
  - `countSameStartAppointments()` — counts appointments starting at the EXACT same time (AMD 4186). Only checked when `maxApptsPerSlot > 0`.
- **`internal/http/handlers.go`** — Updated check order in `calculateAvailableSlots()`:
  1. Past-slot filter
  2. Block hold check
  3. `hasOverlappingAppointment` → hard block (4101)
  4. `countSameStartAppointments` vs `maxApptsPerSlot` → capacity block (4186)
- **`CLAUDE.md`** — Updated "How It Works" step 4 to document both checks; added quirk #10 explaining 4101 vs 4186
- **`README.md`** — Added "Slot Availability Logic" section documenting the two conflict checks

#### Fixed

- **Unlimited columns (Dr. Bach) now enforce overlap blocking** — Previous code wrapped the entire overlap check inside `if maxAppts > 0`, which skipped duration-overlap detection for unlimited columns. A multi-slot appointment on Dr. Bach's column would leave overlapped slots falsely available.

#### Updated Tests

- **`internal/http/handlers_test.go`** — Replaced `TestCountOverlappingAppointments` with `TestHasOverlappingAppointment` (7 cases including the Licht 12:15 scenario) + `TestCountSameStartAppointments` (4 cases). Updated `TestCalculateAvailableSlots_MultiSlotAppointment` comments.

---

## [Previous] - 2026-03-04

### Insurance Network Consolidation + Alias Map + Prompt Update

Consolidated all insurance plans from plan-specific carrier IDs to parent network carrier IDs (71 plans → 22 carrier IDs). Added alias map so `LookupInsurance` catches common shorthand. Updated TOOLS.md to group insurance names by network with agent guidance. Fixed `addinsurance` storing insurance as tertiary instead of primary.

#### Changed

- **`internal/clients/advancedmd_xmlrpc.go`** — Fixed `@coverage` from `"3"` (tertiary) to `"1"` (primary) in `AddInsurance` payload
- **`internal/domain/insurance.go`** — Reorganized `InsuranceNameMap` from routing-tier grouping to carrier-ID grouping (8 major networks + standalone). Consolidated carrier IDs:
  - iCare (car40907): 11 plans — Aetna Better Health, Aetna Better Health of Florida, Aetna Healthy Kids, Aetna Medicare HMO, Community Care Plan, Florida Community Care, Florida Complete Care, Miami Children's Health Plan, Simply Medicaid, Vivida, Doctors Health Medicare
  - United Healthcare (car40923): 11 plans — all UHC variants + UMR + Preferred Care Partners
  - Envolve (car281245): 8 plans — Ambetter variants, Children's Medical Services, Envolve Vision, Staywell Medicare, Sunshine Medicaid, Wellcare
  - Humana Consolidated (car308175): 8 plans — all Humana + Molina Medicare + Cigna Medicare Advantage + Molina Marketplace
  - Florida Blue (car40897): 6 plans
  - Cigna (car301345): 5 plans
  - Aetna (car40887): 4 plans
  - Tricare (car40921): 3 plans
  - 14 standalone carriers (1 plan each)
- **`internal/domain/patient_test.go`** — Updated 3 stale carrier IDs to match consolidated values, added 2 new test cases for alias matching ("Oscar" → Oscar Health, "Humana" → Humana PPO)
- **`INSURANCE_CROSSWALK.md`** — Rewritten to organize by carrier ID groupings instead of routing tiers. insurance.go is now the source of truth.
- **`README.md`** — Updated insurance routing summary (71 plans, 22 carrier IDs, alias map)

#### Added

- **`internal/domain/insurance.go`** — `InsuranceAliases` map (26 entries) + updated `LookupInsurance` to check aliases as fallback. Catches common shorthand:
  - "Oscar" → "Oscar Health"
  - "Humana" → "Humana PPO"
  - "Blue Cross" / "BCBS" → "Florida Blue"
  - "United" / "UHC" → "United Healthcare"
  - "Tricare" → "Tricare Select"
  - "Medicare" → "Florida Medicare"
  - "Cigna" → "Cigna PPO"
  - + 19 more aliases
- **`internal/domain/insurance.go`** — 16 new plan entries (all `RoutingAll`):
  - Aetna Healthy Kids, Aetna QHP Individual Exchange, Ambetter Select, Ambetter Value, Children's Medical Services, Cigna Miami-Dade Public Schools, Cigna Open Access, Florida Blue Medicare PPO, Florida Blue PPO Federal Employee, Florida Blue PPO Out of State, Florida Community Care, Medicaid, Miami Children's Health Plan, Staywell Medicare, Sunshine Medicaid, Vivida
- **`internal/workspace/TOOLS.md`** — Insurance section restructured from flat 54-name list to network-grouped format with 70 names and agent guidance (when to ask follow-ups for Molina, Aetna EPO; shorthand tips for Oscar, Humana, Blue Cross)

#### Note

Molina Medicaid also uses iCare network per the insurance list but retains its own carrier ID (`car40912`).

---

## [Previous] - 2026-03-03

### No-Availability Response Guard

When the 14-day auto-search exhausts without finding any open slots, the availability endpoint previously returned the last searched date with `totalAvailable: 0` and empty `slots`. This allowed the LLM to interpret the response as a valid bookable date. Now returns an explicit no-availability response with empty `date`, empty `providers`, and a `message` field.

#### Changed

- **`internal/domain/scheduler.go`** — Added `Message` field (`omitempty`) to `AvailabilityResponse` struct
- **`internal/http/handlers.go`** — After the 14-day search loop, checks if any provider has availability. If none, returns early with empty `date`, empty `providers`, and `"No availability found within 14 days of requested date"` message

#### Added

- **`internal/http/handlers_test.go`** — 4 new tests:
  - `TestCalculateAvailableSlots_AllBlocked` — full-day block hold → 0 slots
  - `TestCalculateAvailableSlots_AllBookedAtMax` — all slots at max capacity → 0 slots
  - `TestNoAvailabilityResponse_HasMessageAndEmptyProviders` — verifies no-availability JSON structure
  - `TestAvailabilityResponse_OmitsMessageWhenEmpty` — verifies `message` omitted when availability exists

---

### Pediatric Routing — Age-Based Provider Override

Patients under 18 are now automatically routed to Dr. Bach (`bach_only`), the only provider who sees pediatrics. Override is applied server-side after insurance routing, and does not override `not_accepted` insurance.

#### Added

- **`internal/domain/patient.go`** — `IsMinor(dob)` function: parses MM/DD/YYYY DOB, returns true if under 18
- **`internal/domain/patient_test.go`** — `TestIsMinor` with 7 cases (adult, child, exactly 18, turns 18 tomorrow, turned 18 yesterday, invalid, empty)

#### Changed

- **`internal/http/handlers.go`** — Pediatric override in 3 spots:
  - verify-patient (single match): overrides routing to `bach_only` + clears `routingAmbiguous`
  - verify-patient (disambiguation match): same override
  - add-patient (success response): overrides `insEntry.Routing` before building response

---

## [Previous] - 2026-02-24

### Insurance Crosswalk — Server-Side Provider Routing

Replaced the generic 7-carrier map (test-environment IDs) with 44 plan-specific entries using live Spring Hill carrier IDs. Insurance routing is now enforced server-side on the availability endpoint.

#### Added

- **`internal/domain/insurance.go`** — New file with all routing logic:
  - `RoutingRule` type with 4 tiers: `not_accepted`, `bach_only`, `bach_licht`, `all_three`
  - `InsuranceNameMap` — 44 insurance plan names → carrier ID + routing rule
  - `CarrierRoutingMap` — carrier ID → routing rule for existing patients (unambiguous carriers only)
  - `AmbiguousCarriers` — 5 shared carrier IDs that span multiple routing tiers
  - `ColumnsForRouting()` — returns allowed column IDs for a routing rule
  - `ProvidersForRouting()` — returns display names for a routing rule
  - `LookupInsurance()` — normalized name lookup for new patients
  - `RoutingForCarrierID()` — returns routing + ambiguity flag for existing patients
  - `ParseRoutingRule()` — parses routing string from request param

- **`verify-patient` response** — New fields: `insuranceCarrierId`, `routing`, `allowedProviders`, `routingAmbiguous`

- **`add-patient` response** — New fields: `routing`, `allowedProviders`

- **`availability` request** — New `routing` parameter filters columns server-side before AMD API calls

#### Changed

- **`internal/domain/patient.go`** — Removed `CarrierMap`, `LookupCarrierID`, `ValidCarrierNames` (replaced by `insurance.go`)

- **`internal/clients/advancedmd_xmlrpc.go`** — `GetDemographic` now returns `(carrierName, carrierID, error)` instead of `(string, error)`

- **`internal/http/handlers.go`**:
  - verify-patient: Populates routing fields from `RoutingForCarrierID()`
  - add-patient: `carrierId` field → `insurance` field; uses `LookupInsurance()` for carrier ID + routing; rejects `not_accepted` insurance
  - availability: Applies `ColumnsForRouting()` filter before fetching AMD data

- **`internal/workspace/files/TOOLS.md`** — Updated verify_patient (routing fields), add_patient (44-name insurance list, `insurance` field), get_availability (`routing` parameter)

#### Fixed

- **`internal/domain/scheduler_test.go`** — Updated stale Spring Hill facility IDs from test env (`1032`) to live (`1568`)
- **`internal/domain/patient_test.go`** — Replaced `TestLookupCarrierID` with `TestLookupInsurance`

---

## [Previous] - 2026-02-19

### Live AMD Keys for Spring Hill

Updated all hardcoded IDs from the test environment to live AMD system (office 139464).

#### Changed

- **AllowedColumns** (`domain/scheduler.go`) — Replaced test column IDs with live Spring Hill columns:
  - Dr. Bach: `1716` → `1513` (profile `1135` → `620`)
  - Dr. Licht: `1723` → `1551` (profile `1141` → `2064`)
  - Dr. Noel: `1726` → `1550` (profile `1137` → `2076`)
  - Removed all non-Spring Hill columns (Hollywood, Sweetwater, Crystal River)

- **Spring Hill facility ID** (`domain/scheduler.go`) — `1032` → `1568`

- **Provider display names** (`http/handlers.go`) — Updated profile ID keys to match live system

- **Booking payload example** (`README.md`) — Updated `columnid`, `profileid`, and `type` format to match live AMD

#### Added

- **`INSURANCE_MAPPING.md`** — Complete insurance-to-provider routing reference for Spring Hill, derived from the Abita Insurance List PDF (rev 9/4/2025) and validated against live AMD carrier data

#### Discovered

- **`getdemographic`** (class=demographics) returns full patient record including insurance (`insplanlist`) and carrier details (`carrierlist`)
- **`lookupcarrier`** (class=api) returns the practice's carrier master list — searchable by name prefix
- **`getappttypes`** (class=masterfiles) returns appointment types when `appttype` field and `@msgtime` are included
- **Live appointment type IDs**: 1006 (New Adult), 1004 (New Pediatric), 1007 (Established Follow Up), 1005 (Established Pediatric), 1008 (Post Op)
- **MaxApptsPerSlot**: Licht and Noel allow 2 per slot in live (was 0 in test). Bach is 0 (unlimited). Current code treats 0 as 1 — may need revisiting.

---

## [Previous] - 2026-02-16

### Availability Endpoint Improvements

Refactored `/api/scheduler/availability` to produce a cleaner, more token-efficient response for ElevenLabs LLM consumption, filter stale slots, and automatically find the next available day when booked.

#### Changed

- **Cleaner response format** — Response optimized for LLM token efficiency:
  - Slots capped at **5 per provider** (with `totalAvailable` for full count)
  - Added `firstAvailable` / `lastAvailable` summary fields
  - Added `searchedDate` (original request) vs `date` (actual result, may differ if auto-expanded)
  - Removed `date` field from individual slots (redundant for single-day search)
  - Removed `schedule` field from providers (verbose, not useful for the LLM)
  - Renamed `availableSlots` → `slots`

- **Past-slot filtering** — If the requested date is today, slots before `now + 30 minutes` Eastern time are excluded. No more offering 8:00 AM when it's already 2:00 PM.

- **Auto-search forward** — When ALL providers have zero availability on the requested date, the endpoint automatically searches day-by-day up to 14 days ahead and returns the first day with any openings. `searchedDate` shows what was requested; `date` shows what was found.

- **`forView=day` instead of `forView=week`** — REST calls to AMD now use `forView=day` since we search one day at a time, reducing response payload size.

- **Removed `days` request parameter** — The endpoint now always searches a single day (with auto-forward on fully booked days), replacing the old multi-day range approach.

#### Fixed

- **Multi-day block holds now fully block all covered days** — AMD's `duration` field on block holds is unreliable for multi-day holds (e.g., a 4-day "OUT OF OFFICE" hold returns `duration: 510` which only covers 8.5 hours, leaving end-of-day slots falsely available). Now uses AMD's `enddatetime` field instead of computing end from `startdatetime + duration`. Previously, a provider marked out Feb 17-20 would still show 4:30/4:45 PM as available on those days.

#### Discovered

- **AMD requires `columnId`** on `/scheduler/appointments` and `/scheduler/blockholds` — bulk calls without it return HTTP 400. Per-column calls remain necessary.

- **AMD block hold `duration` is unreliable** — For multi-day holds, the `duration` field varies depending on which day you query and doesn't consistently cover the provider's full work hours. The `enddatetime` field is the source of truth.

#### Files Modified

| File | Summary |
|------|---------|
| `internal/domain/scheduler.go` | Updated `AvailableSlot`, `ProviderAvailability`, `AvailabilityResponse` structs; removed `FormatSlotDate`; `BlockHold` now uses `EndDateTime` instead of `Duration`; `IsBlockedByHold` uses `EndDateTime` directly |
| `internal/clients/advancedmd_rest.go` | Changed `forView=week` → `forView=day`; parse `enddatetime` from AMD block hold response |
| `internal/http/handlers.go` | Added past-slot filter, auto-search loop, slot cap; removed `buildScheduleDescription`, `formatTimeForDisplay`, `days` parameter |

#### Response Before vs After

**Before** (up to 66 slot objects, verbose):
```json
{
  "date": "Tuesday, February 17, 2026",
  "providers": [{
    "schedule": "Monday-Friday, 8:00 AM - 5:00 PM",
    "availableSlots": [
      {"date": "Tuesday, February 17", "time": "8:00 AM", "datetime": "..."},
      {"date": "Tuesday, February 17", "time": "8:15 AM", "datetime": "..."},
      ...60+ more slots...
    ]
  }]
}
```

**After** (max 5 slots, summary fields):
```json
{
  "searchedDate": "2026-02-17",
  "date": "Tuesday, February 17, 2026",
  "providers": [{
    "totalAvailable": 28,
    "firstAvailable": "8:00 AM",
    "lastAvailable": "4:45 PM",
    "slots": [
      {"time": "8:00 AM", "datetime": "2026-02-17T08:00"},
      {"time": "8:15 AM", "datetime": "2026-02-17T08:15"},
      {"time": "8:30 AM", "datetime": "2026-02-17T08:30"},
      {"time": "8:45 AM", "datetime": "2026-02-17T08:45"},
      {"time": "9:00 AM", "datetime": "2026-02-17T09:00"}
    ]
  }]
}
```
