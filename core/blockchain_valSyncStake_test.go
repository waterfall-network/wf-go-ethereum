// Copyright 2024   Blue Wave Inc.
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
	"math/big"
	"strconv"
	"testing"

	"gitlab.waterfall.network/waterfall/protocol/gwat/common"
	"gitlab.waterfall.network/waterfall/protocol/gwat/core/rawdb"
	"gitlab.waterfall.network/waterfall/protocol/gwat/core/types"
	"gitlab.waterfall.network/waterfall/protocol/gwat/tests/testutils"
)

func newUpdateBalanceValSync(initTxHash common.Hash, stakeAmount *big.Int) *types.ValidatorSync {
	return &types.ValidatorSync{
		InitTxHash:      initTxHash,
		OpType:          types.UpdateBalance,
		ProcEpoch:       1,
		Index:           1,
		Creator:         common.HexToAddress(strconv.Itoa(1)),
		Amount:          big.NewInt(0).SetUint64(1_000 * 1e9),
		Balance:         big.NewInt(0).SetUint64(31_000 * 1e9),
		ActivationEpoch: 5,
		ExitEpoch:       10,
		StakeAmount:     stakeAmount,
	}
}

// TestAppendNotProcessedValidatorSyncData_FillStakeAmount checks that the stake amount
// is filled for an op received before it has been provided by coordinator,
// and is never overwritten after that.
func TestAppendNotProcessedValidatorSyncData_FillStakeAmount(t *testing.T) {
	bc := initValSyncOpChain(t)
	initTxHash := *testutils.RandomHash()

	// received from coordinator without stake amount
	bc.AppendNotProcessedValidatorSyncData([]*types.ValidatorSync{newUpdateBalanceValSync(initTxHash, nil)})
	testutils.AssertNil(t, bc.GetValidatorSyncData(initTxHash).StakeAmount)

	// received again with stake amount
	stake := big.NewInt(0).SetUint64(400 * 1e9)
	bc.AppendNotProcessedValidatorSyncData([]*types.ValidatorSync{newUpdateBalanceValSync(initTxHash, stake)})

	testutils.AssertEqual(t, 0, bc.GetValidatorSyncData(initTxHash).StakeAmount.Cmp(stake))
	testutils.AssertEqual(t, 0, rawdb.ReadValidatorSync(bc.db, initTxHash).StakeAmount.Cmp(stake))
	testutils.AssertEqual(t, 0, bc.GetNotProcessedValidatorSyncData()[initTxHash].StakeAmount.Cmp(stake))

	// the first received stake amount is kept
	otherStake := big.NewInt(0).SetUint64(500 * 1e9)
	bc.AppendNotProcessedValidatorSyncData([]*types.ValidatorSync{newUpdateBalanceValSync(initTxHash, otherStake)})
	testutils.AssertEqual(t, 0, bc.GetValidatorSyncData(initTxHash).StakeAmount.Cmp(stake))
	testutils.AssertEqual(t, 0, rawdb.ReadValidatorSync(bc.db, initTxHash).StakeAmount.Cmp(stake))
}

// TestKeepCoordinatorValSyncData checks that the data provided by coordinator only
// is not lost while saving the tx based validator sync data.
func TestKeepCoordinatorValSyncData(t *testing.T) {
	bc := initValSyncOpChain(t)
	initTxHash := *testutils.RandomHash()
	stake := big.NewInt(0).SetUint64(400 * 1e9)
	saved := newUpdateBalanceValSync(initTxHash, stake)
	bc.AppendNotProcessedValidatorSyncData([]*types.ValidatorSync{saved})

	txHash := common.Hash{0x11}
	txValSync := &types.ValidatorSync{
		InitTxHash: initTxHash,
		OpType:     saved.OpType,
		ProcEpoch:  saved.ProcEpoch,
		Index:      saved.Index,
		Creator:    saved.Creator,
		Amount:     saved.Amount,
		TxHash:     &txHash,
	}
	bc.keepCoordinatorValSyncData(txValSync)
	bc.SetValidatorSyncData(txValSync)

	for _, res := range []*types.ValidatorSync{bc.GetValidatorSyncData(initTxHash), rawdb.ReadValidatorSync(bc.db, initTxHash)} {
		testutils.AssertEqual(t, txHash, *res.TxHash)
		testutils.AssertEqual(t, 0, res.StakeAmount.Cmp(stake))
		testutils.AssertEqual(t, 0, res.Balance.Cmp(saved.Balance))
		testutils.AssertEqual(t, saved.ActivationEpoch, res.ActivationEpoch)
		testutils.AssertEqual(t, saved.ExitEpoch, res.ExitEpoch)
	}

	// no saved data: nothing to keep
	unknown := &types.ValidatorSync{InitTxHash: *testutils.RandomHash(), TxHash: &txHash}
	bc.keepCoordinatorValSyncData(unknown)
	testutils.AssertNil(t, unknown.StakeAmount)
	testutils.AssertNil(t, unknown.Balance)
}
