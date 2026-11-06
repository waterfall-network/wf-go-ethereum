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

package dag

import (
	"context"
	"testing"
	"time"

	"github.com/golang/mock/gomock"
	"gitlab.waterfall.network/waterfall/protocol/gwat/common"
	"gitlab.waterfall.network/waterfall/protocol/gwat/core/rawdb"
	"gitlab.waterfall.network/waterfall/protocol/gwat/core/types"
	"gitlab.waterfall.network/waterfall/protocol/gwat/eth/downloader"
	"gitlab.waterfall.network/waterfall/protocol/gwat/ethdb"
	"gitlab.waterfall.network/waterfall/protocol/gwat/params"
	"gitlab.waterfall.network/waterfall/protocol/gwat/tests/testutils"
)

func TestHandleGetOptimisticSpines(t *testing.T) {
	ctrl := gomock.NewController(t)
	db := rawdb.NewMemoryDatabase()
	prepareTestBlocks(t, db)

	down := NewMockethDownloader(ctrl)
	down.EXPECT().Synchronising().Return(false)

	backend := NewMockBackend(ctrl)
	backend.EXPECT().Downloader().Return(&downloader.Downloader{}).AnyTimes()

	bc := NewMockblockChain(ctrl)
	bc.EXPECT().Database().AnyTimes().Return(db)
	bc.EXPECT().GetBlock(context.Background(), spineBlockTest.Hash()).Return(spineBlockTest).AnyTimes()
	bc.EXPECT().GetSlotInfo().Return(&types.SlotInfo{
		GenesisTime:    uint64(time.Now().Unix() - 60),
		SecondsPerSlot: 4,
		SlotsPerEpoch:  32,
	}).AnyTimes()

	bc.EXPECT().GetHeaderByHash(spineBlockTest.Hash()).AnyTimes().Return(spineBlockTest.Header())
	bc.EXPECT().GetOptimisticSpines(spineBlockTest.Slot()).Return([]common.HashArray{{block.Hash()}, {block3.Hash()}, {block5.Hash(), block6.Hash()}, {block7.Hash()}}, nil)
	for _, testBlock := range testBlocks {
		bc.EXPECT().GetBlock(context.Background(), testBlock.Hash()).Return(testBlock).AnyTimes()
	}

	dag := Dag{eth: backend, bc: bc, downloader: down}
	result := dag.HandleGetOptimisticSpines(spineBlockTest.Hash())

	expectedResult := types.OptimisticSpinesResult{
		Data:  []common.HashArray{{block.Hash()}, {block3.Hash()}, {block5.Hash(), block6.Hash()}, {block7.Hash()}},
		Error: nil,
	}
	testutils.AssertEqual(t, expectedResult, *result)

	//	Check if downloader is synchronising
	bc.EXPECT().GetBlock(context.Background(), spineBlockTest.Hash()).Return(spineBlockTest).AnyTimes()
	down.EXPECT().Synchronising().Return(true)
	result = dag.HandleGetOptimisticSpines(spineBlockTest.Hash())
	expectedErr := errSynchronization.Error()
	expectedResult = types.OptimisticSpinesResult{
		Error: &expectedErr,
	}
	testutils.AssertEqual(t, expectedResult, *result)
}

func prepareTestBlocks(t *testing.T, db ethdb.Database) {
	blocksBySlots, err := testBlocks.GroupBySlot()
	testutils.AssertNoError(t, err)

	for slot, blocks := range blocksBySlots {
		rawdb.WriteSlotBlocksHashes(db, slot, *blocks.GetHashes())
	}
}

func TestIsCpUnacceptable(t *testing.T) {
	ctrl := gomock.NewController(t)

	down := NewMockethDownloader(ctrl)

	backend := NewMockBackend(ctrl)

	bc := NewMockblockChain(ctrl)
	bc.EXPECT().Config().AnyTimes().Return(&params.ChainConfig{
		AcceptCpRootOnFinEpoch: map[common.Hash][]uint64{common.Hash{0x11}: {456, 457}},
	})
	dag := Dag{eth: backend, bc: bc, downloader: down}

	var cp *types.Checkpoint

	// case: cp == nil (true)
	result := dag.isCpUnacceptable(cp)
	testutils.AssertEqual(t, true, result)

	// case: accepted cp (false)
	cp = &types.Checkpoint{
		FinEpoch: 456,
		Root:     common.Hash{0x11},
	}
	result = dag.isCpUnacceptable(cp)
	testutils.AssertEqual(t, false, result)

	// case: accepted cp (false)
	cp.FinEpoch = 457
	result = dag.isCpUnacceptable(cp)
	testutils.AssertEqual(t, false, result)

	// case: unaccepted cp (true)
	cp.FinEpoch = 458
	result = dag.isCpUnacceptable(cp)
	testutils.AssertEqual(t, true, result)

	// case: not defined root (false)
	cp.Root = common.Hash{0x22}
	result = dag.isCpUnacceptable(cp)
	testutils.AssertEqual(t, false, result)
}

// TestHandleSyncSlotInfo checks that slot settings coming from the coordinating network
// are matched against the local ones and completed with the local slot duration fork
// settings, which the coordinator never reports.
func TestHandleSyncSlotInfo(t *testing.T) {
	const genesisTime = uint64(1_700_000_000)

	config := &params.ChainConfig{
		SecondsPerSlot:           6,
		SlotsPerEpoch:            32,
		ForkSlotUpSecondsPerSlot: 100,
		UpSecondsPerSlot:         3,
	}
	localSi := types.NewSlotInfo(genesisTime, config)

	coordSi := func(secondsPerSlot uint64) types.SlotInfo {
		return types.SlotInfo{
			GenesisTime:    genesisTime,
			SecondsPerSlot: secondsPerSlot,
			SlotsPerEpoch:  32,
		}
	}

	t.Run("coordinator params match the local ones", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		bc := NewMockblockChain(ctrl)
		bc.EXPECT().GetSlotInfo().AnyTimes().Return(localSi.Copy())
		dag := Dag{eth: NewMockBackend(ctrl), bc: bc, downloader: NewMockethDownloader(ctrl)}

		ok, err := dag.HandleSyncSlotInfo(coordSi(6))
		testutils.AssertNoError(t, err)
		testutils.AssertEqual(t, true, ok)
	})

	t.Run("mismatched coordinator params are rejected", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		bc := NewMockblockChain(ctrl)
		bc.EXPECT().GetSlotInfo().AnyTimes().Return(localSi.Copy())
		backend := NewMockBackend(ctrl)
		backend.EXPECT().IsDevMode().Return(false)
		dag := Dag{eth: backend, bc: bc, downloader: NewMockethDownloader(ctrl)}

		ok, err := dag.HandleSyncSlotInfo(coordSi(4))
		testutils.AssertNoError(t, err)
		testutils.AssertEqual(t, false, ok)
	})

	t.Run("initial slot info keeps the local fork settings", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		bc := NewMockblockChain(ctrl)
		bc.EXPECT().GetSlotInfo().AnyTimes().Return(nil)
		bc.EXPECT().Config().AnyTimes().Return(config)

		var stored *types.SlotInfo
		bc.EXPECT().SetSlotInfo(gomock.Any()).DoAndReturn(func(si *types.SlotInfo) error {
			stored = si
			return nil
		})
		dag := Dag{eth: NewMockBackend(ctrl), bc: bc, downloader: NewMockethDownloader(ctrl)}

		ok, err := dag.HandleSyncSlotInfo(coordSi(6))
		testutils.AssertNoError(t, err)
		testutils.AssertEqual(t, true, ok)
		testutils.AssertEqual(t, localSi, stored)
	})

	t.Run("dev mode overrides slot info keeping the local fork settings", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		bc := NewMockblockChain(ctrl)
		bc.EXPECT().GetSlotInfo().AnyTimes().Return(localSi.Copy())
		bc.EXPECT().Config().AnyTimes().Return(config)
		backend := NewMockBackend(ctrl)
		backend.EXPECT().IsDevMode().Return(true)

		var stored *types.SlotInfo
		bc.EXPECT().SetSlotInfo(gomock.Any()).DoAndReturn(func(si *types.SlotInfo) error {
			stored = si
			return nil
		})
		dag := Dag{eth: backend, bc: bc, downloader: NewMockethDownloader(ctrl)}

		ok, err := dag.HandleSyncSlotInfo(coordSi(4))
		testutils.AssertNoError(t, err)
		testutils.AssertEqual(t, true, ok)
		testutils.AssertEqual(t, uint64(4), stored.SecondsPerSlot)
		testutils.AssertEqual(t, config.ForkSlotUpSecondsPerSlot, stored.ForkSlotUpSecondsPerSlot)
		testutils.AssertEqual(t, config.UpSecondsPerSlot, stored.UpSecondsPerSlot)
	})
}

func TestIsCpUnacceptable_NoConfParam(t *testing.T) {
	ctrl := gomock.NewController(t)

	down := NewMockethDownloader(ctrl)

	backend := NewMockBackend(ctrl)

	bc := NewMockblockChain(ctrl)
	bc.EXPECT().Config().AnyTimes().Return(&params.ChainConfig{})
	dag := Dag{eth: backend, bc: bc, downloader: down}

	var cp *types.Checkpoint

	// case: cp == nil (true)
	result := dag.isCpUnacceptable(cp)
	testutils.AssertEqual(t, true, result)

	// case: accepted cp (false)
	cp = &types.Checkpoint{
		FinEpoch: 456,
		Root:     common.Hash{0x11},
	}
	result = dag.isCpUnacceptable(cp)
	testutils.AssertEqual(t, false, result)
}
