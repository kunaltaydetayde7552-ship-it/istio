// Copyright Istio Authors
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//     http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.

package ipset

import (
	"net/netip"
	"testing"
)

func TestIPv6OperationsAreNoOpWhenIPv6SetIsDisabled(t *testing.T) {
	// A nil dependency is intentional: disabled IPv6 operations must not try
	// to address an empty ipset name or invoke netlink at all.
	set := IPSet{}
	ip := netip.MustParseAddr("2001:db8::1")

	if err := set.AddIP(ip, 0, "pod", false); err != nil {
		t.Fatalf("AddIP returned unexpected error: %v", err)
	}
	if err := set.DeleteIP(ip, 0); err != nil {
		t.Fatalf("DeleteIP returned unexpected error: %v", err)
	}
	if err := set.ClearEntriesWithIP(ip); err != nil {
		t.Fatalf("ClearEntriesWithIP returned unexpected error: %v", err)
	}
	if result, err := set.ClearEntriesWithIPAndComment(ip, "pod"); err != nil || result != "" {
		t.Fatalf("ClearEntriesWithIPAndComment returned (%q, %v), want (empty, nil)", result, err)
	}
}
