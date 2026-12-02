package namecheap_provider

import (
	"context"
	"fmt"
	"os"
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
	"github.com/namecheap/go-namecheap-sdk/v2/namecheap"
)

// TestAccNamecheapEmailForwarding runs create -> update -> import -> drift ->
// destroy for namecheap_email_forwarding against the live API. Every apply
// must leave an empty plan: the rules written are read back through
// getEmailForwarding, both by the resource's Read and by
// testAccCheckEmailForwardingAPI.
//
// It leaves the zone's mail mode alone. The rules are stored whatever the mode
// is, so the round trip holds on any zone; on a NONE zone the first
// setEmailForwarding also switches it to FWD, and destroy keeps that mode.
func TestAccNamecheapEmailForwarding(t *testing.T) {
	captureAndRestoreEmailForwarding(t)
	const resourceName = "namecheap_email_forwarding.test"

	resource.Test(t, resource.TestCase{
		PreCheck:          func() { testAccPreCheck(t) },
		ProviderFactories: testAccProviderFactories,
		CheckDestroy:      testAccCheckEmailForwardingAPI(map[string]string{}),
		Steps: []resource.TestStep{
			{
				Config: testAccEmailForwardingConfig(map[string]string{
					"info": "info-dest@example.com",
				}),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(resourceName, "forwards.%", "1"),
					resource.TestCheckResourceAttr(resourceName, "forwards.info", "info-dest@example.com"),
					testAccCheckEmailForwardingAPI(map[string]string{"info": "info-dest@example.com"}),
				),
			},
			{
				// Change a destination and add a rule: the full-table replace
				// must round-trip more than one rule.
				Config: testAccEmailForwardingConfig(map[string]string{
					"info":  "changed-dest@example.com",
					"sales": "sales-dest@example.com",
				}),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(resourceName, "forwards.%", "2"),
					testAccCheckEmailForwardingAPI(map[string]string{
						"info":  "changed-dest@example.com",
						"sales": "sales-dest@example.com",
					}),
				),
			},
			{
				ResourceName:      resourceName,
				ImportState:       true,
				ImportStateId:     *testAccDomain,
				ImportStateVerify: true,
			},
			{
				// A rule added outside Terraform must show up as drift.
				PreConfig: func() {
					testAccSetEmailForwarding(t, []namecheap.EmailForward{
						{Mailbox: "info", ForwardTo: "changed-dest@example.com"},
						{Mailbox: "sales", ForwardTo: "sales-dest@example.com"},
						{Mailbox: "extra", ForwardTo: "extra-dest@example.com"},
					})
				},
				Config: testAccEmailForwardingConfig(map[string]string{
					"info":  "changed-dest@example.com",
					"sales": "sales-dest@example.com",
				}),
				PlanOnly:           true,
				ExpectNonEmptyPlan: true,
			},
		},
	})
}

func testAccEmailForwardingConfig(forwards map[string]string) string {
	var lines string
	for mailbox, dest := range forwards {
		lines += fmt.Sprintf("    %s = %q\n", mailbox, dest)
	}
	return fmt.Sprintf(`
resource "namecheap_email_forwarding" "test" {
  domain = %q

  forwards = {
%s  }
}
`, *testAccDomain, lines)
}

// testAccSetEmailForwarding writes rules to the test domain through the SDK,
// as a change made outside Terraform.
func testAccSetEmailForwarding(t *testing.T, rules []namecheap.EmailForward) {
	t.Helper()
	if _, err := namecheapSDKClient.DomainsDNS.SetEmailForwardingWithContext(context.Background(), *testAccDomain, rules); err != nil {
		t.Fatalf("setEmailForwarding on %q: %v", *testAccDomain, err)
	}
}

// captureAndRestoreEmailForwarding snapshots the test domain's current email
// forwarding table and registers a t.Cleanup that writes it back, so a live
// run leaves the shared sandbox domain's forwarding data as it found it. It
// is a no-op unless the acceptance environment is fully configured (the test
// itself skips in that case, via testAccPreCheck).
func captureAndRestoreEmailForwarding(t *testing.T) {
	t.Helper()
	if os.Getenv("TF_ACC") == "" || os.Getenv("NAMECHEAP_API_KEY") == "" || *testAccDomain == "" {
		return
	}

	original, err := namecheapSDKClient.DomainsDNS.GetEmailForwardingWithContext(context.Background(), *testAccDomain)
	if err != nil {
		t.Fatalf("failed to capture existing email forwarding for %q before the test: %v", *testAccDomain, err)
	}

	var originalForwards []namecheap.EmailForward
	if original != nil && original.DomainDNSGetEmailForwardingResult != nil && original.DomainDNSGetEmailForwardingResult.Forwards != nil {
		originalForwards = *original.DomainDNSGetEmailForwardingResult.Forwards
	}

	t.Cleanup(func() {
		_, err := namecheapSDKClient.DomainsDNS.SetEmailForwardingWithContext(context.Background(), *testAccDomain, originalForwards)
		if err != nil {
			t.Errorf("failed to restore original email forwarding for %q: %v", *testAccDomain, err)
		}
	})
}

// testAccCheckEmailForwardingAPI reads the test domain's forwarding table
// through the SDK and fails unless it equals want exactly. A response with no
// result element is a failure too: it is what an SDK that cannot decode the
// response returns.
func testAccCheckEmailForwardingAPI(want map[string]string) resource.TestCheckFunc {
	return func(*terraform.State) error {
		resp, err := namecheapSDKClient.DomainsDNS.GetEmailForwardingWithContext(context.Background(), *testAccDomain)
		if err != nil {
			return fmt.Errorf("getEmailForwarding %q: %w", *testAccDomain, err)
		}
		if resp == nil || resp.DomainDNSGetEmailForwardingResult == nil {
			return fmt.Errorf("getEmailForwarding %q: response has no result element", *testAccDomain)
		}

		var forwards []namecheap.EmailForward
		if resp.DomainDNSGetEmailForwardingResult.Forwards != nil {
			forwards = *resp.DomainDNSGetEmailForwardingResult.Forwards
		}
		got := forwardsSliceToMap(forwards)
		if len(got) != len(want) {
			return fmt.Errorf("email forwarding table for %q = %v, want %v", *testAccDomain, got, want)
		}
		for mailbox, dest := range want {
			if got[mailbox] != dest {
				return fmt.Errorf("email forwarding %q for %q = %q, want %q", mailbox, *testAccDomain, got[mailbox], dest)
			}
		}
		return nil
	}
}
