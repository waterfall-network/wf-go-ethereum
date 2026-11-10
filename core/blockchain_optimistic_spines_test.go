// Copyright 2026 Digital Clever Solution LLC
// SPDX-License-Identifier: Apache-2.0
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

package core

import (
	"testing"

	"gitlab.waterfall.network/waterfall/protocol/gwat/common"
	"gitlab.waterfall.network/waterfall/protocol/gwat/tests/testutils"
)

// The optimistic spines cache must keep a long non-finalized range: GetOptimisticSpines
// walks it slot by slot on every call, and an evicted slot is read from the db again.
func TestOptimisticSpinesCacheKeepsLongRange(t *testing.T) {
	bc := newChainWithForkSlotValSyncProc(t, 0)
	defer bc.Stop()

	const slots = 30000 // ~25 h of 3 s slots without finality
	for slot := uint64(1); slot <= slots; slot++ {
		bc.SetOptimisticSpinesToCache(slot, common.HashArray{})
	}
	for _, slot := range []uint64{1, slots / 2, slots} {
		testutils.AssertNotNil(t, bc.GetOptimisticSpinesFromCache(slot))
	}
}
