// Copyright 2026 Digital Clever Solution LLC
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

package slotticker

import (
	"testing"
	"time"

	"gitlab.waterfall.network/waterfall/protocol/gwat/core/types"
)

var _ Ticker = (*SlotTicker)(nil)

var genesisTime = time.Date(2018, 1, 1, 0, 0, 0, 0, time.UTC)

func testSlotInfo(secondsPerSlot uint64) *types.SlotInfo {
	return &types.SlotInfo{
		GenesisTime:    uint64(genesisTime.Unix()),
		SecondsPerSlot: secondsPerSlot,
		SlotsPerEpoch:  32,
	}
}

func TestSlotTicker(t *testing.T) {
	ticker := &SlotTicker{
		c:    make(chan uint64),
		done: make(chan struct{}),
	}
	defer ticker.Done()

	var sinceDuration time.Duration
	since := func(time.Time) time.Duration {
		return sinceDuration
	}

	var untilDuration time.Duration
	until := func(time.Time) time.Duration {
		return untilDuration
	}

	var tick chan time.Time
	after := func(time.Duration) <-chan time.Time {
		return tick
	}

	// Test when the ticker starts immediately after genesis time.
	sinceDuration = 1 * time.Second
	untilDuration = 7 * time.Second
	// Make this a buffered channel to prevent a deadlock since
	// the other goroutine calls a function in this goroutine.
	tick = make(chan time.Time, 2)
	ticker.start(testSlotInfo(8), 0, since, until, after)

	// Tick once.
	tick <- time.Now()
	slot := <-ticker.C()
	if slot != 0 {
		t.Fatalf("Expected %d, got %d", 0, slot)
	}

	// Tick twice.
	tick <- time.Now()
	slot = <-ticker.C()
	if slot != 1 {
		t.Fatalf("Expected %d, got %d", 1, slot)
	}

	// Tick thrice.
	tick <- time.Now()
	slot = <-ticker.C()
	if slot != 2 {
		t.Fatalf("Expected %d, got %d", 2, slot)
	}
}

func TestSlotTickerGenesis(t *testing.T) {
	ticker := &SlotTicker{
		c:    make(chan uint64),
		done: make(chan struct{}),
	}
	defer ticker.Done()

	var sinceDuration time.Duration
	since := func(time.Time) time.Duration {
		return sinceDuration
	}

	var untilDuration time.Duration
	until := func(time.Time) time.Duration {
		return untilDuration
	}

	var tick chan time.Time
	after := func(time.Duration) <-chan time.Time {
		return tick
	}

	// Test when the ticker starts before genesis time.
	sinceDuration = -1 * time.Second
	untilDuration = 1 * time.Second
	// Make this a buffered channel to prevent a deadlock since
	// the other goroutine calls a function in this goroutine.
	tick = make(chan time.Time, 2)
	ticker.start(testSlotInfo(8), 0, since, until, after)

	// Tick once.
	tick <- time.Now()
	slot := <-ticker.C()
	if slot != 0 {
		t.Fatalf("Expected %d, got %d", 0, slot)
	}

	// Tick twice.
	tick <- time.Now()
	slot = <-ticker.C()
	if slot != 1 {
		t.Fatalf("Expected %d, got %d", 1, slot)
	}
}

// TestSlotTickerStartsFromCurrentSlot makes sure a ticker started in the middle of the
// chain resumes from the slot following the current one.
func TestSlotTickerStartsFromCurrentSlot(t *testing.T) {
	ticker := &SlotTicker{
		c:    make(chan uint64),
		done: make(chan struct{}),
	}
	defer ticker.Done()

	since := func(time.Time) time.Duration { return 33 * time.Second }
	until := func(time.Time) time.Duration { return 0 }
	tick := make(chan time.Time, 2)
	after := func(time.Duration) <-chan time.Time { return tick }

	// 33 seconds after genesis is slot 4 of 8 seconds, so the next tick is slot 5.
	ticker.start(testSlotInfo(8), 0, since, until, after)

	tick <- time.Now()
	if slot := <-ticker.C(); slot != 5 {
		t.Fatalf("Expected %d, got %d", 5, slot)
	}
	tick <- time.Now()
	if slot := <-ticker.C(); slot != 6 {
		t.Fatalf("Expected %d, got %d", 6, slot)
	}
}

// TestSlotTickerUpSecondsPerSlotFork checks that tick times follow the slot duration
// change instead of a slot duration fixed at ticker creation.
func TestSlotTickerUpSecondsPerSlotFork(t *testing.T) {
	ticker := &SlotTicker{
		c:    make(chan uint64),
		done: make(chan struct{}),
	}
	defer ticker.Done()

	si := testSlotInfo(8)
	si.ForkSlotUpSecondsPerSlot = 3
	si.UpSecondsPerSlot = 2

	since := func(time.Time) time.Duration { return 1 * time.Second }
	// until is called with the tick time of the slot which is about to be emitted,
	// collect them to compare with the expected timeline.
	tickTimes := make(chan time.Time, 8)
	until := func(tm time.Time) time.Duration {
		tickTimes <- tm
		return 0
	}
	tick := make(chan time.Time, 2)
	after := func(time.Duration) <-chan time.Time { return tick }

	ticker.start(si, 0, since, until, after)

	// slots 0..2 last 8 seconds, the fork slot 3 starts 24 seconds after genesis
	// and every slot from it on lasts 2 seconds.
	wantOffsets := []int64{0, 8, 16, 24, 26, 28}
	for slot, wantOffset := range wantOffsets {
		tick <- time.Now()
		if got := <-ticker.C(); got != uint64(slot) {
			t.Fatalf("Expected slot %d, got %d", slot, got)
		}
		got := <-tickTimes
		if want := genesisTime.Add(time.Duration(wantOffset) * time.Second); !got.Equal(want) {
			t.Fatalf("slot %d tick time = %v, want %v", slot, got.UTC(), want.UTC())
		}
	}
}

func TestGetSlotTickerWithOffset_OK(t *testing.T) {
	si := &types.SlotInfo{
		GenesisTime:    uint64(time.Now().Unix()),
		SecondsPerSlot: 4,
		SlotsPerEpoch:  32,
	}
	offset := time.Duration(si.SecondsPerSlot/2) * time.Second

	offsetTicker := NewSlotTickerWithOffset(si, offset)
	normalTicker := NewSlotTicker(si)

	firstTicked := 0
	for {
		select {
		case <-offsetTicker.C():
			if firstTicked != 1 {
				t.Fatal("Expected other ticker to tick first")
			}
			return
		case <-normalTicker.C():
			if firstTicked != 0 {
				t.Fatal("Expected normal ticker to tick first")
			}
			firstTicked = 1
		}
	}
}
