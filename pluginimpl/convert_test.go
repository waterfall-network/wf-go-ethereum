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

// Package pluginimpl wires gwat's concrete types to the iguazu-types/iface interfaces
// so that gwat can be loaded as a plugin by iguazu-engine.
package pluginimpl

import (
	"math/big"
	"testing"

	wftypes "github.com/LFDT-Iguazu/iguazu-types/blockdag/types"
	gwatcommon "gitlab.waterfall.network/waterfall/protocol/gwat/common"
	gwatcoretypes "gitlab.waterfall.network/waterfall/protocol/gwat/core/types"
	gwatparams "gitlab.waterfall.network/waterfall/protocol/gwat/params"
)

// TestSlotInfoConversionKeepsFork makes sure the slot duration fork settings survive
// the plugin boundary: without them the engine keeps the pre-fork slot timing.
func TestSlotInfoConversionKeepsFork(t *testing.T) {
	gwatSi := &gwatcoretypes.SlotInfo{
		GenesisTime:              1_700_000_000,
		SecondsPerSlot:           6,
		SlotsPerEpoch:            32,
		ForkSlotUpSecondsPerSlot: 100,
		UpSecondsPerSlot:         3,
	}

	wfSi := wfSlotInfo(gwatSi)
	if wfSi.ForkSlotUpSecondsPerSlot != 100 || wfSi.UpSecondsPerSlot != 3 {
		t.Fatalf("wfSlotInfo lost the fork settings: %+v", wfSi)
	}
	if got := wfSi.SecondsPerSlotBySlot(100); got != 3 {
		t.Fatalf("SecondsPerSlotBySlot(100) = %d, want 3", got)
	}

	if back := gwatSlotInfo(wfSi); *back != *gwatSi {
		t.Fatalf("round trip = %+v, want %+v", back, gwatSi)
	}
	if wfSlotInfo(nil) != nil || gwatSlotInfo(nil) != nil {
		t.Fatal("conversion of nil slot info must be nil")
	}
}

// TestChainConfigConversionKeepsFork makes sure the engine gets the fork settings it
// completes the slot info from the coordinator with.
func TestChainConfigConversionKeepsFork(t *testing.T) {
	got := wfChainConfig(&gwatparams.ChainConfig{
		ChainID:                  big.NewInt(1),
		ForkSlotUpSecondsPerSlot: 100,
		UpSecondsPerSlot:         3,
	})
	if got.ForkSlotUpSecondsPerSlot != 100 || got.UpSecondsPerSlot != 3 {
		t.Fatalf("wfChainConfig lost the fork settings: %+v", got)
	}
}

// TestValidatorSyncConversionKeepsStakeAmount makes sure the stake part of a withdrawal
// provided by the coordinator survives the plugin boundary in both directions.
func TestValidatorSyncConversionKeepsStakeAmount(t *testing.T) {
	txHash := gwatcommon.Hash{0x02}
	gwatVs := &gwatcoretypes.ValidatorSync{
		InitTxHash:      gwatcommon.Hash{0x01},
		OpType:          gwatcoretypes.UpdateBalance,
		ProcEpoch:       10,
		Index:           7,
		Creator:         gwatcommon.Address{0xaa},
		Amount:          big.NewInt(1_000),
		TxHash:          &txHash,
		Balance:         big.NewInt(2_000),
		ActivationEpoch: 3,
		ExitEpoch:       9,
		StakeAmount:     big.NewInt(600),
	}

	for name, wfVs := range map[string]*wftypes.ValidatorSync{
		"wfValidatorSync":   wfValidatorSync(gwatVs),
		"toWFValidatorSync": toWFValidatorSync(gwatVs),
	} {
		if wfVs.StakeAmount == nil || wfVs.StakeAmount.Cmp(gwatVs.StakeAmount) != 0 {
			t.Fatalf("%s: StakeAmount = %v, want %v", name, wfVs.StakeAmount, gwatVs.StakeAmount)
		}
		if wfVs.StakeAmount == gwatVs.StakeAmount {
			t.Fatalf("%s: StakeAmount must be copied, not shared", name)
		}
		if back := gwatValidatorSync(wfVs); back.Print() != gwatVs.Print() {
			t.Fatalf("%s: round trip mismatch:\n got %s\nwant %s", name, back.Print(), gwatVs.Print())
		}
	}

	gwatVs.StakeAmount = nil
	if wfVs := wfValidatorSync(gwatVs); wfVs.StakeAmount != nil {
		t.Fatalf("nil StakeAmount converted to %v", wfVs.StakeAmount)
	}
}
