// Copyright 2017 Mario Trangoni
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
// http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.

package collector

import (
	"maps"
	"strconv"
	"strings"
	"testing"

	"github.com/prometheus/common/promslog"
)

const testFloatingLicense = "  floating license"

// TestGatherQueuedWithPID covers queued checkouts printed by lmutil v11.19.7,
// which end with a ", PID: N " suffix (including the trailing space). Without
// the suffix in the queued regex these lines were dropped, so
// flexlm_feature_used lost every queued request.
func TestGatherQueuedWithPID(t *testing.T) {
	status := strings.Join([]string{
		"Users of demo:  (Total of 2 licenses issued;  Total of 2 licenses in use)",
		testFloatingLicense,
		"    user1 host-01 _1001 2029.01 (v2029.01) (SERVER1/1717 50001), start " + testCheckoutStart + ", PID: 1001 ",
		"    user2 host-02 _1002 2029.01 (v2029.01) (SERVER1/1717 50002), start " + testCheckoutStart + ", PID: 1002 ",
		"    user1 host-03 _1003 2029.01 (v2029.01) (SERVER1/1717 50003) queued for 1 license, PID: 1003 ",
		"    user1 host-03 _1004 2029.01 (v2029.01) (SERVER1/1717 50004) queued for 2 licenses, PID: 1004 ",
	}, "\n")

	metrics := gatherLmstatMetrics(t, status, false)

	// 2 in use plus 3 queued.
	wantUsage := map[string]float64{"app=" + testLicenseName + ",name=demo,type=floating": 5}
	if got := metrics["flexlm_feature_used"]; !maps.Equal(got, wantUsage) {
		t.Errorf("feature usage: got %v, want %v", got, wantUsage)
	}
}

// TestGatherUserWithBareVersion covers Siemens (saltd) checkouts, where a bare
// copy of the version sits between the display and "(vX)":
//
//	user2 host-02 _1002 2029.01 (v2029.01) (SERVER1/1717 50002), start ...
//
// The greedy user group used to swallow the host, reporting "user2 host-02".
func TestGatherUserWithBareVersion(t *testing.T) {
	status := strings.Join([]string{
		"Users of demo:  (Total of 8 licenses issued;  Total of 5 licenses in use)",
		testFloatingLicense,
		"    user1 host-01 _1001 2029.01 (v2029.01) (SERVER1/1717 50001), start " + testCheckoutStart + ", PID: 1001 ",
		"    user1 host-01 _1002 2029.01 (v2029.01) (SERVER1/1717 50002), start " + testCheckoutStart + ", PID: 1002 ",
		"    user2 host-02 :3_1003 2029.01 (v2029.01) (SERVER1/1717 50003), start " + testCheckoutStart,
		// A different client version has no bare copy; this was already parsed right.
		"    user2 host-03 _1004 (v2024.09) (SERVER1/1717 50004), start " + testCheckoutStart + ", PID: 1004 ",
		// Usernames with spaces must keep working.
		"    first last host-04 host-04:0.0 (v1.0) (SERVER1/1717 50005), start " + testCheckoutStart,
	}, "\n")

	metrics := gatherLmstatMetrics(t, status, false)

	logger := promslog.New(&promslog.Config{})
	since := strconv.FormatInt(convertLmstatTimeToUnixTime(testCheckoutStart, logger).Unix(), 10)

	wantUsers := map[string]float64{
		userSeriesLabels("demo", since, testUser1):    2,
		userSeriesLabels("demo", since, testUser2):    2,
		userSeriesLabels("demo", since, "first last"): 1,
	}
	if got := metrics[featureUsersName]; !maps.Equal(got, wantUsers) {
		t.Errorf("%s series: got %v, want %v", featureUsersName, got, wantUsers)
	}
}
