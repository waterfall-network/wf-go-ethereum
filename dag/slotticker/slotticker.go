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

// Package slotticker implements slot ticker and timer-related functions.
package slotticker

import (
	"time"

	"gitlab.waterfall.network/waterfall/protocol/gwat/core/types"
	"gitlab.waterfall.network/waterfall/protocol/gwat/log"
)

// The Ticker interface defines a type which can expose a
// receive-only channel firing slot events.
type Ticker interface {
	C() <-chan uint64
	Done()
}

// SlotTicker is a special ticker for the beacon chain block.
// The channel emits over the slot interval, and ensures that
// the ticks are in line with the genesis time. This means that
// the duration between the ticks and the genesis time are always a
// multiple of the slot duration.
// In addition, the channel returns the new slot number.
type SlotTicker struct {
	c    chan uint64
	done chan struct{}
}

// C returns the ticker channel. Call Cancel afterwards to ensure
// that the goroutine exits cleanly.
func (s *SlotTicker) C() <-chan uint64 {
	return s.c
}

// Done should be called to clean up the ticker.
func (s *SlotTicker) Done() {
	go func() {
		s.done <- struct{}{}
	}()
}

// NewSlotTicker starts and returns a new SlotTicker instance.
func NewSlotTicker(si *types.SlotInfo) *SlotTicker {
	return NewSlotTickerWithOffset(si, 0)
}

// NewSlotTickerWithOffset starts and returns a SlotTicker instance that allows a offset of time from genesis,
// entering a offset greater than the slot duration is not allowed.
func NewSlotTickerWithOffset(si *types.SlotInfo, offset time.Duration) *SlotTicker {
	if si == nil || si.GenesisTime == 0 {
		panic("zero genesis time")
	}
	if offset > time.Duration(si.SecondsPerSlot)*time.Second {
		panic("invalid ticker offset")
	}
	ticker := &SlotTicker{
		c:    make(chan uint64),
		done: make(chan struct{}),
	}
	ticker.start(si, offset, Since, Until, time.After)
	return ticker
}

// start emits slot numbers on the ticker channel at the start time of every slot.
// Tick times are taken from SlotInfo rather than derived from a fixed slot duration,
// so the ticker follows the ForkSlotUpSecondsPerSlot slot duration change.
func (s *SlotTicker) start(
	si *types.SlotInfo,
	offset time.Duration,
	since, until func(time.Time) time.Duration,
	after func(time.Duration) <-chan time.Time) {
	genesisTime := time.Unix(int64(si.GenesisTime), 0)
	go func() {
		var (
			slot         uint64
			nextTickTime time.Time
		)
		sinceGenesis := since(genesisTime.Add(offset))
		if sinceGenesis < time.Duration(si.SecondsPerSlot)*time.Second {
			// Handle when the current time is before the genesis time.
			nextTickTime = genesisTime.Add(offset)
			slot = 0
		} else {
			// tick on the slot following the one the current time belongs to
			slot = si.SlotByTimestamp(uint64(genesisTime.Add(sinceGenesis).Unix())) + 1
			startTime, err := si.StartSlotTime(slot)
			if err != nil {
				log.Error("Slot ticker: start slot time failed", "slot", slot, "err", err)
				return
			}
			nextTickTime = startTime.Add(offset)
		}

		for {
			waitTime := until(nextTickTime)
			select {
			case <-after(waitTime):
				s.c <- slot
				slot++
				startTime, err := si.StartSlotTime(slot)
				if err != nil {
					log.Error("Slot ticker: start slot time failed", "slot", slot, "err", err)
					return
				}
				nextTickTime = startTime.Add(offset)
			case <-s.done:
				return
			}
		}
	}()
}

// Since returns the duration since t.
func Since(t time.Time) time.Duration {
	return Now().Sub(t)
}

// Until returns the duration until t.
func Until(t time.Time) time.Duration {
	return t.Sub(Now())
}

// Now returns the current local time.
func Now() time.Time {
	return time.Now()
}
