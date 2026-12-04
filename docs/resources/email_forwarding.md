---
page_title: "namecheap_email_forwarding Resource - terraform-provider-namecheap"
subcategory: "DNS"
description: |-
  Manages a domain's entire email forwarding table (mailbox alias -> destination address).
---

# namecheap_email_forwarding (Resource)

Manages a domain's email forwarding rules via the Namecheap [`domains.dns.getEmailForwarding` / `domains.dns.setEmailForwarding`](https://www.namecheap.com/support/api/methods/domains-dns/set-email-forwarding/) API.

~> **Full-ownership resource:** `setEmailForwarding` replaces the domain's **entire** forwarding table in one call, so this resource owns every rule for the domain. Forwarding rules created outside Terraform (e.g. through the dashboard) surface as drift on the next refresh and are **replaced** on the next apply. Destroying this resource clears the table entirely.

~> **Namecheap API side effect:** when the domain's `email_type` is `NONE`, the Namecheap API switches it to `FWD` as soon as this resource writes its rules. The provider cannot prevent this. A [`namecheap_domain_records`](./domain_records.md) resource that sets `email_type = "NONE"` then plans to switch it back, which stops forwarding, so set `email_type = "FWD"` there.

-> **Forwarding needs `email_type = "FWD"`:** on any other mail mode (`MX`, `MXE`, `GMAIL`, `OX`) the rules are saved, but no mail is forwarded until `email_type` on `namecheap_domain_records` is `FWD`. `apply` shows a warning in that case.

## Example Usage

`namecheap_domain_records` in `OVERWRITE` mode writes `email_type` together with its records, so the example declares one `record`.

```terraform
resource "namecheap_domain_records" "example-com" {
  domain     = "example.com"
  mode       = "OVERWRITE"
  email_type = "FWD"

  record {
    hostname = "@"
    type     = "A"
    address  = "203.0.113.10"
  }
}

resource "namecheap_email_forwarding" "example-com" {
  domain = "example.com"

  forwards = {
    info  = "me@example.com"
    sales = "sales-team@example.com"
    # "*" is the catch-all alias
    "*" = "catchall@example.com"
  }

  depends_on = [namecheap_domain_records.example-com]
}
```

## Argument Reference

- `domain` - (Required, Force New) The registered root domain whose email forwarding is managed (e.g. `example.com`). Must be a root domain, not a subdomain. Changing this forces a new resource.
- `forwards` - (Required) Map of mailbox alias to destination email address. Must be non-empty — destroy the resource instead of emptying this map to remove all forwarding. Each key must be a lowercase local alias with no `@` or whitespace (e.g. `info`), or `*` for a catch-all; each value must look like an email address.

## Import

Email forwarding can be imported by domain name, e.g.,

```shell
terraform import namecheap_email_forwarding.example-com example.com
```
