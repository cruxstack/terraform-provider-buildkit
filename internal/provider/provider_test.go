// Copyright (c) CruxStack
// SPDX-License-Identifier: Apache-2.0

package provider

import (
	"regexp"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/providerserver"
	"github.com/hashicorp/terraform-plugin-go/tfprotov6"
)

// testAccProtoV6ProviderFactories wires the provider for acceptance tests.
var testAccProtoV6ProviderFactories = map[string]func() (tfprotov6.ProviderServer, error){
	"buildkit": providerserver.NewProtocol6WithError(New("test")()),
}

// testAccPreCheck validates that the environment is ready for acceptance tests.
// acceptance tests require a reachable BuildKit endpoint (via auto-discovery,
// BUILDKIT_HOST, or buildkit_address).
func testAccPreCheck(t *testing.T) {
	t.Helper()
	// no required env vars yet; auto-discovery covers the common local case.
}

// regexpSHA256 matches a "sha256:<hex>" digest string.
func regexpSHA256() *regexp.Regexp {
	return regexp.MustCompile(`^sha256:[0-9a-f]{64}$`)
}
