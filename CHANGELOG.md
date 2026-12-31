# Changelog

## [0.8.0](https://github.com/gio-del/sumisura/compare/v0.7.0...v0.8.0) (2026-12-31)


### Features

* **docker:** ship restore-records and migrate-records in the release image ([#385](https://github.com/gio-del/sumisura/issues/385)) ([#394](https://github.com/gio-del/sumisura/issues/394)) ([ebeaa5f](https://github.com/gio-del/sumisura/commit/ebeaa5f64e8de28af6fa5a4a737148f860b64f08))


### Bug fixes

* **ats:** keep the requirements and closing text of Lever postings ([#408](https://github.com/gio-del/sumisura/issues/408)) ([#416](https://github.com/gio-del/sumisura/issues/416)) ([31653f0](https://github.com/gio-del/sumisura/commit/31653f078eac1e0086285a734bc7527b67010075))
* **ats:** save a role under the board it was listed from ([#395](https://github.com/gio-del/sumisura/issues/395)) ([#400](https://github.com/gio-del/sumisura/issues/400)) ([6af0ef6](https://github.com/gio-del/sumisura/commit/6af0ef6da8a59e92ed0195f09b756ecb6c71a6df))
* **ats:** show when a tracked job board cannot be checked ([#397](https://github.com/gio-del/sumisura/issues/397)) ([#402](https://github.com/gio-del/sumisura/issues/402)) ([97e6467](https://github.com/gio-del/sumisura/commit/97e6467babd1122c2c1a87467c28548452cc1790))
* **freshness:** check Greenhouse and Ashby postings through their board APIs ([#396](https://github.com/gio-del/sumisura/issues/396)) ([#401](https://github.com/gio-del/sumisura/issues/401)) ([266864a](https://github.com/gio-del/sumisura/commit/266864aed99ee73fc79a409efea98a46d1b8dd0a))
* **job-description:** read ATS postings from their APIs and refuse pages with no posting ([#409](https://github.com/gio-del/sumisura/issues/409)) ([#417](https://github.com/gio-del/sumisura/issues/417)) ([9641c12](https://github.com/gio-del/sumisura/commit/9641c12c82c3794b749e64f51aa87acb0f831e24))
* **postings:** keep identifying query parameters in the posting key ([#412](https://github.com/gio-del/sumisura/issues/412)) ([#419](https://github.com/gio-del/sumisura/issues/419)) ([a37597b](https://github.com/gio-del/sumisura/commit/a37597b3034e2d08b9706c6e364552506fcfe12a))
* **setup:** check the claude-code backend in the installation check ([#386](https://github.com/gio-del/sumisura/issues/386)) ([#388](https://github.com/gio-del/sumisura/issues/388)) ([50c39cc](https://github.com/gio-del/sumisura/commit/50c39cc510ea12157daea3a31206c992d2954a3e))
* **timezone:** use the installation's TZ for interviews and follow-ups ([#410](https://github.com/gio-del/sumisura/issues/410)) ([#418](https://github.com/gio-del/sumisura/issues/418)) ([3c1b096](https://github.com/gio-del/sumisura/commit/3c1b096616608b4c94a4dc656d8fae54bacc4ba2))

## [0.7.0](https://github.com/gio-del/sumisura/compare/v0.6.0...v0.7.0) (2026-12-24)


### Features

* avviso se la lettera di presentazione supera una pagina ([#349](https://github.com/gio-del/sumisura/issues/349)) ([#351](https://github.com/gio-del/sumisura/issues/351)) ([6376c06](https://github.com/gio-del/sumisura/commit/6376c069550fdf92fad4f262b16d477062f476b7))
* **backup:** include followed job boards and usage history in export and restore ([#369](https://github.com/gio-del/sumisura/issues/369)) ([#374](https://github.com/gio-del/sumisura/issues/374)) ([6c48e74](https://github.com/gio-del/sumisura/commit/6c48e74806ef75bd5c08abf73af2843963c7c710))
* cerca anche nelle note e nei contatti delle candidature ([#341](https://github.com/gio-del/sumisura/issues/341)) ([#343](https://github.com/gio-del/sumisura/issues/343)) ([4ce824e](https://github.com/gio-del/sumisura/commit/4ce824ef966e09761f254a031b3f52fb6b9b980c))
* chiudi in blocco le candidature ferme come senza risposta ([#348](https://github.com/gio-del/sumisura/issues/348)) ([#348](https://github.com/gio-del/sumisura/issues/348)) ([#350](https://github.com/gio-del/sumisura/issues/350)) ([b3ff9e3](https://github.com/gio-del/sumisura/commit/b3ff9e3084f815faa77bef45eaefa5a6cec0c94e))
* ricontrolla la freschezza di tutti gli annunci aperti in blocco ([#342](https://github.com/gio-del/sumisura/issues/342)) ([#342](https://github.com/gio-del/sumisura/issues/342)) ([#345](https://github.com/gio-del/sumisura/issues/345)) ([cb887fd](https://github.com/gio-del/sumisura/commit/cb887fd4aded2e691f1296fbbf317271b7e1bf16))


### Bug fixes

* **api:** limit the size of request bodies ([#381](https://github.com/gio-del/sumisura/issues/381)) ([#384](https://github.com/gio-del/sumisura/issues/384)) ([02112eb](https://github.com/gio-del/sumisura/commit/02112ebc4266a22b99322c516eaa881c8495386b))
* **api:** reject record ids that point outside their data folder ([#379](https://github.com/gio-del/sumisura/issues/379)) ([#382](https://github.com/gio-del/sumisura/issues/382)) ([bdf3e27](https://github.com/gio-del/sumisura/commit/bdf3e275e52aa7d338d24ab6c651e28e63e305ab))
* **api:** stop remote SVG logos running scripts and add security headers ([#380](https://github.com/gio-del/sumisura/issues/380)) ([#383](https://github.com/gio-del/sumisura/issues/383)) ([18cf284](https://github.com/gio-del/sumisura/commit/18cf284204c95f31c612eb19d6c6e3eebb9eeda7))
* compile error in logo download ([#360](https://github.com/gio-del/sumisura/issues/360)) ([#360](https://github.com/gio-del/sumisura/issues/360)) ([#364](https://github.com/gio-del/sumisura/issues/364)) ([d8e3111](https://github.com/gio-del/sumisura/commit/d8e31117d1d52474255af6b90c423d74159d6a6c))
* **docker:** run the release container as the owner of data/ ([#368](https://github.com/gio-del/sumisura/issues/368)) ([#373](https://github.com/gio-del/sumisura/issues/373)) ([98bdbf4](https://github.com/gio-del/sumisura/commit/98bdbf446d79fde0b36732e746b4653685e00fa9))
* fail clearly when a Claude answer is cut off or refused ([#367](https://github.com/gio-del/sumisura/issues/367)) ([#378](https://github.com/gio-del/sumisura/issues/378)) ([c053219](https://github.com/gio-del/sumisura/commit/c0532195a7662f8cd35442380db95a72f0cb63db))
* **generation:** give typst and pdftotext a time limit so a render cannot hang ([#372](https://github.com/gio-del/sumisura/issues/372)) ([#377](https://github.com/gio-del/sumisura/issues/377)) ([a381968](https://github.com/gio-del/sumisura/commit/a3819687bac1931c525c87764273ba519c63ee2a))
* registra gli errori di invio e pulizia dell'export ([#353](https://github.com/gio-del/sumisura/issues/353)) ([#353](https://github.com/gio-del/sumisura/issues/353)) ([#355](https://github.com/gio-del/sumisura/issues/355)) ([521205a](https://github.com/gio-del/sumisura/commit/521205a9d4089db4e81d95a1ad2fd0e9332d08f2))
* skip and report broken snippet and pending capture files ([#371](https://github.com/gio-del/sumisura/issues/371)) ([#376](https://github.com/gio-del/sumisura/issues/376)) ([eb45e2a](https://github.com/gio-del/sumisura/commit/eb45e2a9f13302ff1ad642547bbc24cd1db73267))
* stop job page and logo downloads from reaching private network addresses ([#370](https://github.com/gio-del/sumisura/issues/370)) ([#375](https://github.com/gio-del/sumisura/issues/375)) ([d013b29](https://github.com/gio-del/sumisura/commit/d013b2922ac7041fd37f022f33a4b55131a9aa30))
* translate the Italian menu in the generation page ([#356](https://github.com/gio-del/sumisura/issues/356)) ([#356](https://github.com/gio-del/sumisura/issues/356)) ([#357](https://github.com/gio-del/sumisura/issues/357)) ([fa25c1d](https://github.com/gio-del/sumisura/commit/fa25c1d9f3655aaaeb1eb3bfbc2fc1a4f50cadc6))

## [0.6.0](https://github.com/gio-del/sumisura/compare/v0.5.0...v0.6.0) (2026-11-21)


### Features

* add an Entry Selection left out from the Text Review ([#319](https://github.com/gio-del/sumisura/issues/319)) ([#319](https://github.com/gio-del/sumisura/issues/319)) ([#320](https://github.com/gio-del/sumisura/issues/320)) ([8680edd](https://github.com/gio-del/sumisura/commit/8680edde497662db5f90be13f0af1efc495cb24f))
* applications as status tabs on phone, columns on desktop, compact cards ([#307](https://github.com/gio-del/sumisura/issues/307)) ([#307](https://github.com/gio-del/sumisura/issues/307)) ([#311](https://github.com/gio-del/sumisura/issues/311)) ([17da7c7](https://github.com/gio-del/sumisura/commit/17da7c707a915b8f355a276f9ea93236751c38be))
* bottom bar on phone and sidebar on desktop ([#306](https://github.com/gio-del/sumisura/issues/306)) ([#306](https://github.com/gio-del/sumisura/issues/306)) ([#310](https://github.com/gio-del/sumisura/issues/310)) ([37b731f](https://github.com/gio-del/sumisura/commit/37b731f17dc2ef709ba62938cfb190324589eec8))
* bulk archive of Saved job listings from the list ([#303](https://github.com/gio-del/sumisura/issues/303)) ([#303](https://github.com/gio-del/sumisura/issues/303)) ([#304](https://github.com/gio-del/sumisura/issues/304)) ([7c031e7](https://github.com/gio-del/sumisura/commit/7c031e731c604dbf0ae874b5573c1a4279556b65))
* installation check endpoint, page and home notice ([#313](https://github.com/gio-del/sumisura/issues/313)) ([#313](https://github.com/gio-del/sumisura/issues/313)) ([#327](https://github.com/gio-del/sumisura/issues/327)) ([dfbdb67](https://github.com/gio-del/sumisura/commit/dfbdb67fef923ec51f9301546edcd7e6478931b6))
* read-only status history with days per status on the Job Listing page ([#288](https://github.com/gio-del/sumisura/issues/288)) ([#288](https://github.com/gio-del/sumisura/issues/288)) ([#293](https://github.com/gio-del/sumisura/issues/293)) ([9abbdb5](https://github.com/gio-del/sumisura/commit/9abbdb587a219689bc69859b23eaed36d1b9373b))
* save a Cover Letter paragraph as a snippet from Text Review ([#284](https://github.com/gio-del/sumisura/issues/284)) ([#284](https://github.com/gio-del/sumisura/issues/284)) ([#289](https://github.com/gio-del/sumisura/issues/289)) ([ffd887d](https://github.com/gio-del/sumisura/commit/ffd887d6819ff1d1e14ed6db1583c40e4375c467))
* scarica il pacchetto da inviare: CV e lettera in un solo zip ([#314](https://github.com/gio-del/sumisura/issues/314)) ([#328](https://github.com/gio-del/sumisura/issues/328)) ([640d3c4](https://github.com/gio-del/sumisura/commit/640d3c46448f26c5728f80f59ed4bc8e48e84779))
* show new listings and last check time in Today's To look at ([#326](https://github.com/gio-del/sumisura/issues/326)) ([#326](https://github.com/gio-del/sumisura/issues/326)) ([#333](https://github.com/gio-del/sumisura/issues/333)) ([530f301](https://github.com/gio-del/sumisura/commit/530f301615e8a612d8150b8a1c16247a121731f9))
* skip unreadable Entry files and warn about them on the Master Data page ([#316](https://github.com/gio-del/sumisura/issues/316)) ([#316](https://github.com/gio-del/sumisura/issues/316)) ([#317](https://github.com/gio-del/sumisura/issues/317)) ([e09647d](https://github.com/gio-del/sumisura/commit/e09647dcd629b3f44ec03d489ea3cd51d82b3032))
* termini dell'annuncio assenti dal CV generato (controllo advisory) ([#325](https://github.com/gio-del/sumisura/issues/325)) ([#332](https://github.com/gio-del/sumisura/issues/332)) ([c8c5cbd](https://github.com/gio-del/sumisura/commit/c8c5cbd5472c440ba6caabdb5edab0c1ede4374b))
* today page with follow-ups, interviews and stalled applications ([#298](https://github.com/gio-del/sumisura/issues/298)) ([#302](https://github.com/gio-del/sumisura/issues/302)) ([272d2b0](https://github.com/gio-del/sumisura/commit/272d2b018f91a545ba43a36d30ae56762416f2a0))


### Bug fixes

* hook call order ([#295](https://github.com/gio-del/sumisura/issues/295)) ([#295](https://github.com/gio-del/sumisura/issues/295)) ([#297](https://github.com/gio-del/sumisura/issues/297)) ([b1a48c1](https://github.com/gio-del/sumisura/commit/b1a48c17c0227ff74e3e600b82d3975629ac08c3))

## [0.5.0](https://github.com/gio-del/sumisura/compare/v0.4.0...v0.5.0) (2026-11-05)


### Features

* add a gaps report of recurring job description terms against master data ([#243](https://github.com/gio-del/sumisura/issues/243)) ([#254](https://github.com/gio-del/sumisura/issues/254)) ([bc51aef](https://github.com/gio-del/sumisura/commit/bc51aefee1a6e8c648252399d4e869a29953c6f1))
* **api:** limit failed access attempts per address in LAN mode ([#246](https://github.com/gio-del/sumisura/issues/246)) ([#246](https://github.com/gio-del/sumisura/issues/246)) ([#247](https://github.com/gio-del/sumisura/issues/247)) ([81fc1bd](https://github.com/gio-del/sumisura/commit/81fc1bdc5f46feaa7781cea483319773314a9a28))
* cestino per le Entry e i frammenti eliminati o sovrascritti ([#262](https://github.com/gio-del/sumisura/issues/262)) ([#277](https://github.com/gio-del/sumisura/issues/277)) ([9024ed7](https://github.com/gio-del/sumisura/commit/9024ed76a8b5b34fbf81954ea1593ee02a5bbdcd))
* choose the address the backend binds with LISTEN_HOST ([#221](https://github.com/gio-del/sumisura/issues/221)) ([febf42e](https://github.com/gio-del/sumisura/commit/febf42edc6a9525d726ed904a42f6a340077b6dd))
* confronto delle offerte ricevute, fianco a fianco ([#242](https://github.com/gio-del/sumisura/issues/242)) ([#253](https://github.com/gio-del/sumisura/issues/253)) ([a8bdb1f](https://github.com/gio-del/sumisura/commit/a8bdb1f6cc8e007a29c3b94a1eae0548488407c0))
* **cv:** about me, grouped engagements with tag rows, compact static sections ([#235](https://github.com/gio-del/sumisura/issues/235)) ([ae2e522](https://github.com/gio-del/sumisura/commit/ae2e52233d251cbc90ec7ff69fc53dbb61fbe4f6))
* **cv:** choose the headline and employer role per Generation from options in profile.yaml ([#238](https://github.com/gio-del/sumisura/issues/238)) ([#238](https://github.com/gio-del/sumisura/issues/238)) ([#249](https://github.com/gio-del/sumisura/issues/249)) ([8b388cf](https://github.com/gio-del/sumisura/commit/8b388cfc6c73b89d03652d3f11bc272ace0cc4b1))
* derive Employer Tenure, check CV dates and invisible characters, steadier job capture ([#225](https://github.com/gio-del/sumisura/issues/225)) ([f99cb7f](https://github.com/gio-del/sumisura/commit/f99cb7f54897624ade6ab9109ea7946b3b6eab66))
* esporta le candidature in CSV per il foglio di calcolo ([#244](https://github.com/gio-del/sumisura/issues/244)) ([#255](https://github.com/gio-del/sumisura/issues/255)) ([09d171f](https://github.com/gio-del/sumisura/commit/09d171f4bb6e47f5d6348d060241f771aac56e1b))
* let browsers sign in with a username and password ([#224](https://github.com/gio-del/sumisura/issues/224)) ([c1f8823](https://github.com/gio-del/sumisura/commit/c1f88237a69a966a147c08b668b6e1e658cf811c))
* run Generation on the user's Claude subscription via headless Claude Code ([#215](https://github.com/gio-del/sumisura/issues/215)) ([#227](https://github.com/gio-del/sumisura/issues/227)) ([17ea577](https://github.com/gio-del/sumisura/commit/17ea5770e35bf0b5c2699bcbecab8ae9b7e4d648))
* **tailor-cv:** clean reader-facing prose with the clean-user-facing-text skill ([#230](https://github.com/gio-del/sumisura/issues/230)) ([37ff717](https://github.com/gio-del/sumisura/commit/37ff7179232a547f3293918a2e06a1172901a89e))
* **tailor-cv:** read SUMISURA_API_URL from .env, like the token ([#222](https://github.com/gio-del/sumisura/issues/222)) ([c2e8960](https://github.com/gio-del/sumisura/commit/c2e8960d5b167f2f10105aaa8fa9a8361893efe1))
* text search on the Job Listings list ([#245](https://github.com/gio-del/sumisura/issues/245)) ([#245](https://github.com/gio-del/sumisura/issues/245)) ([#256](https://github.com/gio-del/sumisura/issues/256)) ([7dd836f](https://github.com/gio-del/sumisura/commit/7dd836fbef293fa59ad5818f8bdc9ce3c640ea01))


### Bug fixes

* check ics write error ([#258](https://github.com/gio-del/sumisura/issues/258)) ([#258](https://github.com/gio-del/sumisura/issues/258)) ([#260](https://github.com/gio-del/sumisura/issues/260)) ([99ad05a](https://github.com/gio-del/sumisura/commit/99ad05a0730f5d62f70eded3f2a571aed94ed3e1))
* distinct names for the Master Data usage contract ([#266](https://github.com/gio-del/sumisura/issues/266)) ([#266](https://github.com/gio-del/sumisura/issues/266)) ([#267](https://github.com/gio-del/sumisura/issues/267)) ([a72ed7e](https://github.com/gio-del/sumisura/commit/a72ed7eed60bd7231bec7d7dfe3c50ef3cf4ca1a))
* import Interview, location in populated fixture ([#283](https://github.com/gio-del/sumisura/issues/283)) ([#283](https://github.com/gio-del/sumisura/issues/283)) ([#286](https://github.com/gio-del/sumisura/issues/286)) ([57e8eac](https://github.com/gio-del/sumisura/commit/57e8eacb009f55e8fe28e8f784f71e9f9adac029))
* import Priority in the API client ([#280](https://github.com/gio-del/sumisura/issues/280)) ([#280](https://github.com/gio-del/sumisura/issues/280)) ([#281](https://github.com/gio-del/sumisura/issues/281)) ([062ffe5](https://github.com/gio-del/sumisura/commit/062ffe548b1b43c866f03f90c04bb6dc409bc4ac))
* read the clean-up variables by literal name ([#231](https://github.com/gio-del/sumisura/issues/231)) ([#231](https://github.com/gio-del/sumisura/issues/231)) ([#282](https://github.com/gio-del/sumisura/issues/282)) ([7ed253f](https://github.com/gio-del/sumisura/commit/7ed253fe1503ad80a46a5da4107296605241337c))

## [0.4.0](https://github.com/gio-del/sumisura/compare/v0.3.0...v0.4.0) (2026-09-22)


### Features

* act on what you track without leaving the job board ([#210](https://github.com/gio-del/sumisura/issues/210)) ([a14caff](https://github.com/gio-del/sumisura/commit/a14caffa9a992abeb4cdd669d3c90c33f0e21c0f))
* correct a Job Listing, and say what needs attention ([#211](https://github.com/gio-del/sumisura/issues/211)) ([73271c9](https://github.com/gio-del/sumisura/commit/73271c9dbd659b4d4ab2e75111523198ba5f383c))
* refuse a second Job Listing for a posting you already track ([#207](https://github.com/gio-del/sumisura/issues/207)) ([6c5841d](https://github.com/gio-del/sumisura/commit/6c5841d1fd207c0f598d938f7492045edd825ba4))
* show what you already track before you capture a posting ([#209](https://github.com/gio-del/sumisura/issues/209)) ([6bfb6ac](https://github.com/gio-del/sumisura/commit/6bfb6ac0e7cf50820412968ece4e19babebb14f6))

## [0.3.0](https://github.com/gio-del/sumisura/compare/v0.2.0...v0.3.0) (2026-09-22)


### Features

* finish a shared job on the phone, with Company and Title suggested from the pasted description ([#202](https://github.com/gio-del/sumisura/issues/202)) ([bb34172](https://github.com/gio-del/sumisura/commit/bb34172230fe97c0e912c3a5bf9f8648f4e33158))
* keep an ATS Report on every Generation, with a view of what an ATS sees ([#203](https://github.com/gio-del/sumisura/issues/203)) ([2831645](https://github.com/gio-del/sumisura/commit/2831645bd70e48178501f1a9d0de276e1a154acc))

## [0.2.0](https://github.com/gio-del/sumisura/compare/v0.1.0...v0.2.0) (2026-09-17)


### Features

* add a Certifications Static Section to the profile ([#172](https://github.com/gio-del/sumisura/issues/172)) ([b6e7f4e](https://github.com/gio-del/sumisura/commit/b6e7f4e2ad8a89bee603509aca19926e2ebba260))
* cap and round-robin the derived Tech Stack line ([#177](https://github.com/gio-del/sumisura/issues/177)) ([aafd794](https://github.com/gio-del/sumisura/commit/aafd794d2c637d8c7f8c2a6bb3cd25aa6905ebc3))
* complete a Pending Capture when its posting is captured on the desktop ([#191](https://github.com/gio-del/sumisura/issues/191)) ([3da3d85](https://github.com/gio-del/sumisura/commit/3da3d850dccc0aab4a05a1b7930a038aaa79d87d))
* delete a Generation's files from Generated CVs ([#175](https://github.com/gio-del/sumisura/issues/175)) ([3ac2e2d](https://github.com/gio-del/sumisura/commit/3ac2e2d3b478d153d711f22fd2ddd6355d36173b))
* enter the access token once per device in the web app ([#188](https://github.com/gio-del/sumisura/issues/188)) ([2a58ee4](https://github.com/gio-del/sumisura/commit/2a58ee44746cfe2654d45374516dd67aaaa88e73))
* give Cover Letter Snippets a language ([#176](https://github.com/gio-del/sumisura/issues/176)) ([a110786](https://github.com/gio-del/sumisura/commit/a1107862b3bbfdf96dced874d1983fd83118d74b))
* install Sumisura on Android and share jobs to it ([#193](https://github.com/gio-del/sumisura/issues/193)) ([3d421bf](https://github.com/gio-del/sumisura/commit/3d421bf73692ef5c31a55d816c93b5ea13a80907))
* keep the user's profile.yaml out of git ([#163](https://github.com/gio-del/sumisura/issues/163)) ([0bc63f0](https://github.com/gio-del/sumisura/commit/0bc63f0e33b8da6dd5c5f932e05abaf4e4cc0dc3))
* list every CV generated so far ([#174](https://github.com/gio-del/sumisura/issues/174)) ([09a3ef2](https://github.com/gio-del/sumisura/commit/09a3ef26bcf1088c3b3605f8c5bb81639e3c2b08))
* publish a prebuilt image with the backend serving the frontend ([#179](https://github.com/gio-del/sumisura/issues/179)) ([b160417](https://github.com/gio-del/sumisura/commit/b160417a1db743c95921cba5973e404b033e843a))
* save job links shared from another device to complete later ([#190](https://github.com/gio-del/sumisura/issues/190)) ([454b832](https://github.com/gio-del/sumisura/commit/454b832b7c65cb7200aa04a66cd269ba34bb55bd))
* save shared Greenhouse, Lever and Ashby links straight as Job Listings ([#192](https://github.com/gio-del/sumisura/issues/192)) ([fe73ed5](https://github.com/gio-del/sumisura/commit/fe73ed53833ee4447e946e07349b548b174416f9))
* stop Markdown markup reaching the PDF verbatim ([#178](https://github.com/gio-del/sumisura/issues/178)) ([64cd342](https://github.com/gio-del/sumisura/commit/64cd34224f80d54d069108b76ecc1eb829887c7e))


### Bug fixes

* scrub real employer and client names from tests and fixtures ([#171](https://github.com/gio-del/sumisura/issues/171)) ([4ead8b9](https://github.com/gio-del/sumisura/commit/4ead8b90c280f8dafb9d3cd668da6859b3ef296c))
* send the access token from the browser extension and the tailor-cv skill ([#196](https://github.com/gio-del/sumisura/issues/196)) ([e909f44](https://github.com/gio-del/sumisura/commit/e909f444edd96b243310de650c485ffd5d2f0616))

## 0.1.0 (2026-09-15)

The first public release of **Sumisura** — self-hosted CV tailoring that keeps
every rewritten bullet grounded in what you actually did.

The project was previously called CV Reporter and was never released. This
release is the point at which it becomes something another person can install:
it has a licence, a name, documentation and a version.

### What you get

* **Tailoring.** `/sumisura:tailor-cv` walks Selection → Rewrite → Text Review
  (you approve) → Render → Visual Review (you approve), and produces a one-page
  CV and a matching cover letter for one specific job.
* **A groundedness check** that compares every rewritten bullet against the
  Entry it came from, before you are asked to approve anything — plus page
  count, ATS-parsability and language checks on the rendered PDF.
* **Application tracking**: Job Listings and Applications with status, notes,
  contacts, salary ranges and the Generations produced for each, fed by paste,
  by Greenhouse/Lever/Ashby boards, or by the browser extension on LinkedIn and
  Indeed.
* **Documentation** at https://gio-del.github.io/sumisura/ — quickstart, Master
  Data, tailoring, configuration, LAN mode, upgrading, troubleshooting.
* **AGPL-3.0**, with the name and logo kept as trademarks, and an explicit
  statement that the CVs and cover letters you generate are yours.

### ⚠ BREAKING CHANGES

* **rename to Sumisura** ([#145](https://github.com/gio-del/sumisura/pull/145)).
  Only affects an installation that predates this release: environment
  variables moved from `CV_REPORTER_MODEL_*` to `SUMISURA_MODEL_*`, the LAN
  header is now `X-Sumisura-Token`, and the skill is installed as
  `sumisura@sumisura-local` and invoked as `/sumisura:tailor-cv`. No
  compatibility fallbacks — see
  [ADR-0036](https://github.com/gio-del/sumisura/blob/main/docs/adr/0036-renamed-to-sumisura.md).

### Features

* add the landing page and docs site (Astro + Starlight) ([#147](https://github.com/gio-del/sumisura/issues/147)) ([953fe52](https://github.com/gio-del/sumisura/commit/953fe52e071dbb39b98d4d1e83a85631c93b1557))
* license under AGPL-3.0 and add the community health files ([#144](https://github.com/gio-del/sumisura/issues/144)) ([f638231](https://github.com/gio-del/sumisura/commit/f638231d83881bb2f79597e5f234fba535c42899)), closes [#135](https://github.com/gio-del/sumisura/issues/135)
* redesign the brand identity for Sumisura ([#143](https://github.com/gio-del/sumisura/issues/143)) ([5a0fb9d](https://github.com/gio-del/sumisura/commit/5a0fb9dd5d690cb6a0df422294597cce2bc370db)), closes [#134](https://github.com/gio-del/sumisura/issues/134)
* rename to Sumisura ([#145](https://github.com/gio-del/sumisura/issues/145)) ([bffdd59](https://github.com/gio-del/sumisura/commit/bffdd593f28d61cb22867f914cc91f5a6e8fb8bf)), closes [#136](https://github.com/gio-del/sumisura/issues/136)

### Install

See the [quickstart](https://gio-del.github.io/sumisura/quickstart). You need
Docker, an Anthropic API key, Claude Code, and the `typst` CLI. The browser
extension is attached to this release as a zip; load it unpacked.
