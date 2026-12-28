# Changelog

## [2.10.5](https://github.com/namecheap/terraform-provider-namecheap/compare/v2.10.4...v2.10.5) (2026-12-28)


### Bug Fixes

* **deps:** bump github.com/namecheap/go-namecheap-sdk/v2 from 2.11.3 to 2.11.4 ([#422](https://github.com/namecheap/terraform-provider-namecheap/issues/422)) ([9ab6ec4](https://github.com/namecheap/terraform-provider-namecheap/commit/9ab6ec46b83732d71445d018aa46bc99cdbbbd6f))
* **deps:** bump github.com/namecheap/go-namecheap-sdk/v2 from 2.11.4 to 2.11.5 ([#427](https://github.com/namecheap/terraform-provider-namecheap/issues/427)) ([c1c0d1e](https://github.com/namecheap/terraform-provider-namecheap/commit/c1c0d1ef539dcd85f3b0f36a7f158e0b115b5405))
* **docs:** show how to run the provider through a proxy in CI ([#425](https://github.com/namecheap/terraform-provider-namecheap/issues/425)) ([c9c32e8](https://github.com/namecheap/terraform-provider-namecheap/commit/c9c32e828926d13dc6bb10a4e2aaacad6edded05))

## [2.10.4](https://github.com/namecheap/terraform-provider-namecheap/compare/v2.10.3...v2.10.4) (2026-12-17)


### Bug Fixes

* **deps:** bump github.com/namecheap/go-namecheap-sdk/v2 from 2.11.2 to 2.11.3 ([#419](https://github.com/namecheap/terraform-provider-namecheap/issues/419)) ([cde4fd3](https://github.com/namecheap/terraform-provider-namecheap/commit/cde4fd36af2949f0bb9e73413ad31a4a34c8b757))

## [2.10.3](https://github.com/namecheap/terraform-provider-namecheap/compare/v2.10.2...v2.10.3) (2026-12-04)


### Bug Fixes

* **docs:** explain how email forwarding depends on the mail mode ([#416](https://github.com/namecheap/terraform-provider-namecheap/issues/416)) ([f66a1cd](https://github.com/namecheap/terraform-provider-namecheap/commit/f66a1cdf6ef33b66b1db1fa81c925006a1459385))

## [2.10.2](https://github.com/namecheap/terraform-provider-namecheap/compare/v2.10.1...v2.10.2) (2026-12-02)


### Bug Fixes

* read email forwarding rules back from the API ([#414](https://github.com/namecheap/terraform-provider-namecheap/issues/414)) ([d399ba2](https://github.com/namecheap/terraform-provider-namecheap/commit/d399ba207c918d6fe9b7b43c7e17113ab0b9abd3))

## [2.10.1](https://github.com/namecheap/terraform-provider-namecheap/compare/v2.10.0...v2.10.1) (2026-11-26)


### Bug Fixes

* **deps:** bump github.com/hashicorp/terraform-plugin-sdk/v2 from 2.40.1 to 2.41.1 ([#401](https://github.com/namecheap/terraform-provider-namecheap/issues/401)) ([158329e](https://github.com/namecheap/terraform-provider-namecheap/commit/158329e3562b324a44ef3aa231e29835ceb36770))
* **deps:** bump Go toolchain to 1.26.11 ([#407](https://github.com/namecheap/terraform-provider-namecheap/issues/407)) ([f306251](https://github.com/namecheap/terraform-provider-namecheap/commit/f306251132934dd2e889924368459ca12b84f660))

## [2.10.0](https://github.com/namecheap/terraform-provider-namecheap/compare/v2.9.11...v2.10.0) (2026-11-18)


### Features

* import namecheap_domain_records with the ID example.com/zone to store every record of the zone, for a configuration that declares the whole zone; an OVERWRITE configuration imported by the plain domain name now fails its plan and names this ID ([442f138](https://github.com/namecheap/terraform-provider-namecheap/commit/442f1384fb60272c6aa3a8167798e7a50ef9f19e))
* nameservers of namecheap_domain_records is the domain's whole list in MERGE mode, as it already is in OVERWRITE. After upgrading, a MERGE configuration that declares only some of a domain's nameservers plans the removal of the others, and one without nameservers on a domain delegated outside Terraform plans the return to Namecheap DNS; the first refresh warns and prints the nameservers line that keeps the domain as it is. Declare a domain's nameservers in one resource ([1ba2965](https://github.com/namecheap/terraform-provider-namecheap/commit/1ba29658a2e5777c2008f5b21bfca2ff9dec3d95))


### Bug Fixes

* a domain spelled in another case than the one in state no longer plans a replacement of namecheap_domain_records ([442f138](https://github.com/namecheap/terraform-provider-namecheap/commit/442f1384fb60272c6aa3a8167798e7a50ef9f19e))
* a MERGE namecheap_domain_records with email_type and no records sets the mail mode on the first apply instead of the second ([442f138](https://github.com/namecheap/terraform-provider-namecheap/commit/442f1384fb60272c6aa3a8167798e7a50ef9f19e))
* a nameserver added to a domain outside Terraform now shows in the plan of a MERGE namecheap_domain_records as removed ([1ba2965](https://github.com/namecheap/terraform-provider-namecheap/commit/1ba29658a2e5777c2008f5b21bfca2ff9dec3d95))
* a plan that changes records on a domain delegated in the dashboard now lists the nameservers the apply removes; a MERGE apply used to move the domain back to Namecheap DNS with only the records in the plan ([1ba2965](https://github.com/namecheap/terraform-provider-namecheap/commit/1ba29658a2e5777c2008f5b21bfca2ff9dec3d95))
* a plan that switches namecheap_domain_records from MERGE to OVERWRITE now fails while the zone holds records that are neither in the configuration nor in state, instead of deleting them during the apply; the error lists each record as a paste-ready record block ([442f138](https://github.com/namecheap/terraform-provider-namecheap/commit/442f1384fb60272c6aa3a8167798e7a50ef9f19e))
* declaring a nameserver the domain already uses no longer fails with "Duplicate nameserver" ([1ba2965](https://github.com/namecheap/terraform-provider-namecheap/commit/1ba29658a2e5777c2008f5b21bfca2ff9dec3d95))
* terraform import of namecheap_domain_records by the domain name (example.com) no longer stores the zone's records, so the first apply of a MERGE configuration no longer deletes the records it does not declare ([442f138](https://github.com/namecheap/terraform-provider-namecheap/commit/442f1384fb60272c6aa3a8167798e7a50ef9f19e))

## [2.9.11](https://github.com/namecheap/terraform-provider-namecheap/compare/v2.9.10...v2.9.11) (2026-11-12)


### Bug Fixes

* adopt live records that match config in MERGE mode instead of refusing or duplicating ([#391](https://github.com/namecheap/terraform-provider-namecheap/issues/391)) ([b1dd77a](https://github.com/namecheap/terraform-provider-namecheap/commit/b1dd77af6df2a95073a74c8ab71f6de48c112bd5))

## [2.9.10](https://github.com/namecheap/terraform-provider-namecheap/compare/v2.9.9...v2.9.10) (2026-11-05)


### Bug Fixes

* removing email_type from a namecheap_domain_records configuration no longer plans a change; leaving it out keeps the domain's mail mode, and every refresh reads that mode into state. After upgrading, the first refresh records the current mode in each namecheap_domain_records state that leaves email_type out; Terraform reports that as a change made outside Terraform only when something references email_type ([502e326](https://github.com/namecheap/terraform-provider-namecheap/commit/502e3269d3f51d35e87d78c782b7b8e172eae1b0))
* terraform import of namecheap_domain_records now stores the domain's mail mode (email_type), so the first plan after importing a Private Email or Google Workspace domain no longer proposes a change ([502e326](https://github.com/namecheap/terraform-provider-namecheap/commit/502e3269d3f51d35e87d78c782b7b8e172eae1b0))

## [2.9.9](https://github.com/namecheap/terraform-provider-namecheap/compare/v2.9.8...v2.9.9) (2026-11-03)


### Bug Fixes

* a plan with email_type = "MXE" and no MXE record now fails instead of leaving the domain with no mail server ([048ef56](https://github.com/namecheap/terraform-provider-namecheap/commit/048ef5669054c039c89d65ad90d7778f0168129f))
* **deps:** bump go-namecheap-sdk to v2.10.8 ([048ef56](https://github.com/namecheap/terraform-provider-namecheap/commit/048ef5669054c039c89d65ad90d7778f0168129f))
* **docs:** mark MX and MXE as unsupported in namecheap_domain_host_record ([#383](https://github.com/namecheap/terraform-provider-namecheap/issues/383)) ([0d2f418](https://github.com/namecheap/terraform-provider-namecheap/commit/0d2f418aefbe73065c6acd9cd3e67585b640dc4c))
* keep the domain's mail mode (EmailType) when namecheap_domain_records has no email_type; a record change in OVERWRITE mode no longer switches Private Email, Google Workspace or forwarding domains to "No email service" ([048ef56](https://github.com/namecheap/terraform-provider-namecheap/commit/048ef5669054c039c89d65ad90d7778f0168129f))
* namecheap_domain_host_record warns when a write moves the domain's mail mode, such as MX to MXE ([048ef56](https://github.com/namecheap/terraform-provider-namecheap/commit/048ef5669054c039c89d65ad90d7778f0168129f))
* removing email_type, the last MX record or the whole namecheap_domain_records resource no longer changes the domain's mail mode; set email_type = "NONE" to turn mail off ([048ef56](https://github.com/namecheap/terraform-provider-namecheap/commit/048ef5669054c039c89d65ad90d7778f0168129f))

## [2.9.8](https://github.com/namecheap/terraform-provider-namecheap/compare/v2.9.7...v2.9.8) (2026-10-29)


### Bug Fixes

* **docs:** describe is_locked as the Namecheap lock, not the registrar lock ([#379](https://github.com/namecheap/terraform-provider-namecheap/issues/379)) ([1df5a70](https://github.com/namecheap/terraform-provider-namecheap/commit/1df5a70d87ccd3333dfbb08365d90caa01050443))

## [2.9.7](https://github.com/namecheap/terraform-provider-namecheap/compare/v2.9.6...v2.9.7) (2026-10-26)


### Bug Fixes

* render unparseable API dates as empty and cover the real date formats ([#374](https://github.com/namecheap/terraform-provider-namecheap/issues/374)) ([ee8f2ae](https://github.com/namecheap/terraform-provider-namecheap/commit/ee8f2ae07df1b79354314aed94f7ed5432da30f7))

## [2.9.6](https://github.com/namecheap/terraform-provider-namecheap/compare/v2.9.5...v2.9.6) (2026-10-22)


### Bug Fixes

* **deps:** bump Go toolchain to 1.26.10 ([#371](https://github.com/namecheap/terraform-provider-namecheap/issues/371)) ([08310f3](https://github.com/namecheap/terraform-provider-namecheap/commit/08310f31473ab676458dc927d730f9d53c8f5bf8))

## [2.9.5](https://github.com/namecheap/terraform-provider-namecheap/compare/v2.9.4...v2.9.5) (2026-10-12)


### Bug Fixes

* **deps:** bump Go toolchain to 1.26.9 and golang.org/x/net to v0.60.0 ([#363](https://github.com/namecheap/terraform-provider-namecheap/issues/363)) ([83990e6](https://github.com/namecheap/terraform-provider-namecheap/commit/83990e6a62ef75873206605eb15733d575cbaeaf))

## [2.9.4](https://github.com/namecheap/terraform-provider-namecheap/compare/v2.9.3...v2.9.4) (2026-10-02)


### Bug Fixes

* **deps:** bump github.com/namecheap/go-namecheap-sdk/v2 from 2.10.3 to 2.10.4 ([#351](https://github.com/namecheap/terraform-provider-namecheap/issues/351)) ([0546224](https://github.com/namecheap/terraform-provider-namecheap/commit/0546224cc17426af1e80f7196445318b76589f78))
* reuse the getList response when reading custom nameservers ([#357](https://github.com/namecheap/terraform-provider-namecheap/issues/357)) ([35df7bb](https://github.com/namecheap/terraform-provider-namecheap/commit/35df7bbeb23d676fb31c20e82615129b7d948a28))

## [2.9.3](https://github.com/namecheap/terraform-provider-namecheap/compare/v2.9.2...v2.9.3) (2026-09-09)


### Bug Fixes

* **deps:** bump google.golang.org/grpc from 1.83.1 to 1.83.2 ([#348](https://github.com/namecheap/terraform-provider-namecheap/issues/348)) ([68b5768](https://github.com/namecheap/terraform-provider-namecheap/commit/68b57680284a42be7b4bea92cb196b955bcc7b84))

## [2.9.2](https://github.com/namecheap/terraform-provider-namecheap/compare/v2.9.1...v2.9.2) (2026-08-31)


### Bug Fixes

* **deps:** bump go-namecheap-sdk from v2.10.2 to v2.10.3 ([#345](https://github.com/namecheap/terraform-provider-namecheap/issues/345)) ([0bf159f](https://github.com/namecheap/terraform-provider-namecheap/commit/0bf159f7426dd541cbb1a139b5f420bbdc6f3e44))

## [2.9.1](https://github.com/namecheap/terraform-provider-namecheap/compare/v2.9.0...v2.9.1) (2026-08-25)


### Bug Fixes

* **deps:** bump github.com/namecheap/go-namecheap-sdk/v2 from 2.10.1 to 2.10.2 ([#326](https://github.com/namecheap/terraform-provider-namecheap/issues/326)) ([df69f75](https://github.com/namecheap/terraform-provider-namecheap/commit/df69f75706f7e0d1a20e774acad395932c5b15a0))
* **deps:** bump github.com/stretchr/testify from 1.11.1 to 1.12.0 ([#322](https://github.com/namecheap/terraform-provider-namecheap/issues/322)) ([7abe284](https://github.com/namecheap/terraform-provider-namecheap/commit/7abe2843860c15895d09849f3896e79b7d90a41d))
* **deps:** bump golang.org/x/mod to v0.40.0 and update golang.org/x family ([#325](https://github.com/namecheap/terraform-provider-namecheap/issues/325)) ([79e3743](https://github.com/namecheap/terraform-provider-namecheap/commit/79e374399188ca65d7303abfd5fd17e0d5cce9fa))

## [2.9.0](https://github.com/namecheap/terraform-provider-namecheap/compare/v2.8.0...v2.9.0) (2026-08-14)


### Features

* read the full domain info from getInfo and expose privacy, ownership, and rights attributes ([#320](https://github.com/namecheap/terraform-provider-namecheap/issues/320)) ([b42b1a7](https://github.com/namecheap/terraform-provider-namecheap/commit/b42b1a715febbba1e19228290ab2566955735bea))

## [2.8.0](https://github.com/namecheap/terraform-provider-namecheap/compare/v2.7.0...v2.8.0) (2026-08-12)


### Features

* add namecheap_dns_record for per-record DNS management ([#310](https://github.com/namecheap/terraform-provider-namecheap/issues/310)) ([889c7f9](https://github.com/namecheap/terraform-provider-namecheap/commit/889c7f9610d85d9d26981821df6d98bf98e7f406))


### Bug Fixes

* **deps:** bump github.com/go-git/go-git/v5 from 5.19.1 to 5.19.2 ([#316](https://github.com/namecheap/terraform-provider-namecheap/issues/316)) ([1aa7b58](https://github.com/namecheap/terraform-provider-namecheap/commit/1aa7b5839f7dd02fc2e1d3687e5024849bc5008b))
* **deps:** bump github.com/hashicorp/terraform-plugin-log from 0.10.0 to 0.11.0 ([#311](https://github.com/namecheap/terraform-provider-namecheap/issues/311)) ([c06e9b9](https://github.com/namecheap/terraform-provider-namecheap/commit/c06e9b9ba97c2c140711b2c9ba1516cd88265162))

## [2.7.0](https://github.com/namecheap/terraform-provider-namecheap/compare/v2.6.2...v2.7.0) (2026-08-01)


### Features

* add namecheap_account_balance and namecheap_tld_pricing data sources ([#305](https://github.com/namecheap/terraform-provider-namecheap/issues/305)) ([0a0328a](https://github.com/namecheap/terraform-provider-namecheap/commit/0a0328aa1ba3fa76b362dc6bf1b8ead1d98d256d))
* expose retry_base_delay and retry_max_delay provider options ([#307](https://github.com/namecheap/terraform-provider-namecheap/issues/307)) ([6bee275](https://github.com/namecheap/terraform-provider-namecheap/commit/6bee27561aaa40a8de422ccfeab3573211b5d36c))

## [2.6.2](https://github.com/namecheap/terraform-provider-namecheap/compare/v2.6.1...v2.6.2) (2026-07-29)


### Bug Fixes

* **deps:** bump github.com/namecheap/go-namecheap-sdk/v2 from 2.7.0 to 2.7.1 ([#301](https://github.com/namecheap/terraform-provider-namecheap/issues/301)) ([be35f2b](https://github.com/namecheap/terraform-provider-namecheap/commit/be35f2b6ab825d67a2fe409472bd325c6c599798))

## [2.6.1](https://github.com/namecheap/terraform-provider-namecheap/compare/v2.6.0...v2.6.1) (2026-07-22)


### Bug Fixes

* **deps:** bump golang.org/x/text to 0.39.0 and google.golang.org/grpc to 1.82.1 ([#296](https://github.com/namecheap/terraform-provider-namecheap/issues/296)) ([cffc8c5](https://github.com/namecheap/terraform-provider-namecheap/commit/cffc8c52283f5589f08e73a8832789093790c5b5))

## [2.6.0](https://github.com/namecheap/terraform-provider-namecheap/compare/v2.5.0...v2.6.0) (2026-07-13)


### Features

* add namecheap_email_forwarding resource ([#289](https://github.com/namecheap/terraform-provider-namecheap/issues/289)) ([66c8e65](https://github.com/namecheap/terraform-provider-namecheap/commit/66c8e65e4f23fe59b906381532c4d8b298342480))
* warn before OVERWRITE mode deletes unmanaged DNS records ([#288](https://github.com/namecheap/terraform-provider-namecheap/issues/288)) ([825256a](https://github.com/namecheap/terraform-provider-namecheap/commit/825256a2caf948a964f731a3508a68a9f603ca9d))

## [2.5.0](https://github.com/namecheap/terraform-provider-namecheap/compare/v2.4.0...v2.5.0) (2026-07-10)


### Features

* add namecheap_domain_contacts resource (WHOIS contact management) ([#285](https://github.com/namecheap/terraform-provider-namecheap/issues/285)) ([2006dc9](https://github.com/namecheap/terraform-provider-namecheap/commit/2006dc9cde922d646548b76803de1502178ae76d))
* add namecheap_domain, namecheap_domains, namecheap_domain_records data sources ([#286](https://github.com/namecheap/terraform-provider-namecheap/issues/286)) ([517b525](https://github.com/namecheap/terraform-provider-namecheap/commit/517b52573e79813d649d906362782394b1618eda))
* add namecheap_nameserver resource (register personal nameservers) ([#284](https://github.com/namecheap/terraform-provider-namecheap/issues/284)) ([47a251f](https://github.com/namecheap/terraform-provider-namecheap/commit/47a251ff28e10f8bb1e75150fcb1f735b6fd9200))

## [2.4.0](https://github.com/namecheap/terraform-provider-namecheap/compare/v2.3.5...v2.4.0) (2026-07-08)


### Features

* add retry, rate-limit and timeout provider options ([#247](https://github.com/namecheap/terraform-provider-namecheap/issues/247)) ([#265](https://github.com/namecheap/terraform-provider-namecheap/issues/265)) ([ab85e93](https://github.com/namecheap/terraform-provider-namecheap/commit/ab85e93b9b81e9d9b3977168bbd0bd25c8e68784))
* auto-detect client_ip when unset ([#247](https://github.com/namecheap/terraform-provider-namecheap/issues/247)) ([#267](https://github.com/namecheap/terraform-provider-namecheap/issues/267)) ([fd8d33b](https://github.com/namecheap/terraform-provider-namecheap/commit/fd8d33b5e18fd18170e8daf486027861885541eb))
* bridge SDK request logging into tflog ([#247](https://github.com/namecheap/terraform-provider-namecheap/issues/247)) ([#269](https://github.com/namecheap/terraform-provider-namecheap/issues/269)) ([9b4f159](https://github.com/namecheap/terraform-provider-namecheap/commit/9b4f1592f35dda4536a54150e0862c076fa31471))
* map Namecheap API errors to actionable diagnostics ([#247](https://github.com/namecheap/terraform-provider-namecheap/issues/247)) ([#264](https://github.com/namecheap/terraform-provider-namecheap/issues/264)) ([ffaefdf](https://github.com/namecheap/terraform-provider-namecheap/commit/ffaefdf3c6fbf2c9af72f87b97cfb42f35362f0e))


### Bug Fixes

* filter default parking records in readRecordsOverwrite ([#262](https://github.com/namecheap/terraform-provider-namecheap/issues/262)) ([392b847](https://github.com/namecheap/terraform-provider-namecheap/commit/392b847d16c8a5d2fad3208242350fa237a9eb41))

## [2.3.5](https://github.com/namecheap/terraform-provider-namecheap/compare/v2.3.4...v2.3.5) (2026-06-17)


### Bug Fixes

* **deps:** bump hc-install to v0.9.5 and terraform-exec to v0.25.2 ([#231](https://github.com/namecheap/terraform-provider-namecheap/issues/231)) ([3dfc098](https://github.com/namecheap/terraform-provider-namecheap/commit/3dfc09844da3fdde97a7615aec8b904a8b89c320))
