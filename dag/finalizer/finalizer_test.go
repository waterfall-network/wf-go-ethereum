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

package finalizer

import (
	"testing"

	"github.com/golang/mock/gomock"
	"gitlab.waterfall.network/waterfall/protocol/gwat/common"
	"gitlab.waterfall.network/waterfall/protocol/gwat/core/types"
	"gitlab.waterfall.network/waterfall/protocol/gwat/tests/testutils"
)

func TestSetSpineState(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()
	bc := NewMockBlockChain(ctrl)
	backend := NewMockBackend(ctrl)
	finalizer := &Finalizer{
		bc:  bc,
		eth: backend,
	}

	spineHash := common.HexToHash("0x56e81f171bcc55a6ff8345e692c0f86e5b48e01b996cadc001622fb5e363b421")
	lfNr := uint64(59)
	header := &types.Header{
		Number: &lfNr,
		Root:   spineHash,
	}
	num := uint64(50)
	num1 := uint64(60)
	num2 := uint64(61)
	num3 := uint64(62)
	unloaded := map[common.Hash]*types.Header{
		common.HexToHash("0x448172babe559718913088c08e2e28a04423ec9cac88e4d2eb58c7b907f9d9c5"): &types.Header{
			ParentHashes:  common.HashArray{common.HexToHash("0xea24f85eb3e8ffe7d0c1eb562bf56909495834ed766a4e2e08aec396643e81a9")},
			Slot:          3,
			Era:           0,
			Height:        1,
			Coinbase:      common.HexToAddress("0xa7062A2Bd7270740f1d15ab70B3Dee189A87b6DE"),
			TxHash:        common.HexToHash("0xad51b9a26e5b255d0e443389e598bcbcf2138fd2044dc2573d6d6fe00d383ec2"),
			BodyHash:      common.HexToHash("0x7e0c7bd288836a2c3b4672e3e75fdc94ee50204d79f406139be82149599e6e48"),
			CpHash:        common.HexToHash("0xea24f85eb3e8ffe7d0c1eb562bf56909495834ed766a4e2e08aec396643e81a9"),
			CpNumber:      0,
			CpRoot:        common.HexToHash("0x9230e5a1b66ae52a5249d2fee31149faa58d468abf184cc393a8cf296dad694d"),
			CpReceiptHash: common.HexToHash("0x56e81f171bcc55a6ff8345e692c0f86e5b48e01b996cadc001622fb5e363b421"),
			Number:        &num1,
			Root:          common.HexToHash("0x677c095ac4ea629570d2df78cc21123d83cd8287d0a347d2eb330db5c69b87f6"),
			ReceiptHash:   common.HexToHash("0x25e6b7af647c519a27cc13276a1e6abc46154b51414d174b072698df1f6c19df"),
		},
		common.HexToHash("0xad51b9a26e5b255d0e443389e598bcbcf2138fd2044dc2573d6d6fe00d383ec2"): &types.Header{
			ParentHashes:  common.HashArray{common.HexToHash("0xea24f85eb3e8ffe7d0c1eb562bf56909495834ed766a4e2e08aec396643e81a9")},
			Slot:          3,
			Era:           0,
			Height:        1,
			Coinbase:      common.HexToAddress("0xa7062A2Bd7270740f1d15ab70B3Dee189A87b6DE"),
			TxHash:        common.HexToHash("0x448172babe559718913088c08e2e28a04423ec9cac88e4d2eb58c7b907f9d9c5"),
			BodyHash:      common.HexToHash("0x7e0c7bd288836a2c3b4672e3e75fdc94ee50204d79f406139be82149599e6e48"),
			CpHash:        common.HexToHash("0xea24f85eb3e8ffe7d0c1eb562bf56909495834ed766a4e2e08aec396643e81a9"),
			CpNumber:      0,
			CpRoot:        common.HexToHash("0x9230e5a1b66ae52a5249d2fee31149faa58d468abf184cc393a8cf296dad694d"),
			CpReceiptHash: common.HexToHash("0x56e81f171bcc55a6ff8345e692c0f86e5b48e01b996cadc001622fb5e363b421"),
			Number:        &num2,
			Root:          common.HexToHash("0x677c095ac4ea629570d2df78cc21123d83cd8287d0a347d2eb330db5c69b87f6"),
			ReceiptHash:   common.HexToHash("0x25e6b7af647c519a27cc13276a1e6abc46154b51414d174b072698df1f6c19df"),
		},
		common.HexToHash("0x25e6b7af647c519a27cc13276a1e6abc46154b51414d174b072698df1f6c19df"): &types.Header{
			ParentHashes:  common.HashArray{common.HexToHash("0xea24f85eb3e8ffe7d0c1eb562bf56909495834ed766a4e2e08aec396643e81a9")},
			Slot:          3,
			Era:           0,
			Height:        1,
			Coinbase:      common.HexToAddress("0xa7062A2Bd7270740f1d15ab70B3Dee189A87b6DE"),
			TxHash:        common.HexToHash("0x448172babe559718913088c08e2e28a04423ec9cac88e4d2eb58c7b907f9d9c5"),
			BodyHash:      common.HexToHash("0x7e0c7bd288836a2c3b4672e3e75fdc94ee50204d79f406139be82149599e6e48"),
			CpHash:        common.HexToHash("0xea24f85eb3e8ffe7d0c1eb562bf56909495834ed766a4e2e08aec396643e81a9"),
			CpNumber:      0,
			CpRoot:        common.HexToHash("0x9230e5a1b66ae52a5249d2fee31149faa58d468abf184cc393a8cf296dad694d"),
			CpReceiptHash: common.HexToHash("0x56e81f171bcc55a6ff8345e692c0f86e5b48e01b996cadc001622fb5e363b421"),
			Number:        &num3,
			Root:          common.HexToHash("0x677c095ac4ea629570d2df78cc21123d83cd8287d0a347d2eb330db5c69b87f6"),
			ReceiptHash:   common.HexToHash("0xad51b9a26e5b255d0e443389e598bcbcf2138fd2044dc2573d6d6fe00d383ec2"),
		},
	}

	block := types.NewBlock(header, nil, nil, nil)
	bc.EXPECT().GetBlock(spineHash).AnyTimes().Return(block)
	bc.EXPECT().GetLastFinalizedBlock().AnyTimes().Return(block)
	bc.EXPECT().GetLastFinalizedHeader().AnyTimes().Return(header)
	bc.EXPECT().RollbackFinalization(gomock.AssignableToTypeOf(spineHash), gomock.AssignableToTypeOf(uint64(0))).AnyTimes()

	err := finalizer.SetSpineState(&spineHash, lfNr)
	testutils.AssertNoError(t, err)

	err = finalizer.SetSpineState(nil, lfNr)
	testutils.AssertError(t, err, ErrBadParams)

	bc.EXPECT().GetHeaderByNumber(gomock.AssignableToTypeOf(num)).AnyTimes().Return(header)
	bc.EXPECT().GetBlockDag(header.Hash()).AnyTimes().Return(nil)
	bc.EXPECT().CollectAncestorsAftCpByTips(gomock.AssignableToTypeOf(common.HashArray{}), gomock.AssignableToTypeOf(common.Hash{})).AnyTimes().Return(true, unloaded, nil, nil)
	bc.EXPECT().GetHeader(gomock.AssignableToTypeOf(common.Hash{})).AnyTimes().Return(header)
	bc.EXPECT().SaveBlockDag(gomock.AssignableToTypeOf(&types.BlockDAG{})).AnyTimes()

	err = finalizer.SetSpineState(&spineHash, num3)
	testutils.AssertNoError(t, err)
}

type testDag struct {
	byHash map[common.Hash]*types.Header
	byNr   map[uint64]*types.Header
	lfNr   uint64
}

func newTestDag() *testDag {
	return &testDag{byHash: map[common.Hash]*types.Header{}, byNr: map[uint64]*types.Header{}}
}

// add creates block by slot and parents.
func (d *testDag) add(slot uint64, parents ...*types.Header) *types.Header {
	h := &types.Header{Slot: slot, ParentHashes: common.HashArray{}}
	for _, p := range parents {
		h.ParentHashes = append(h.ParentHashes, p.Hash())
		if p.Height >= h.Height {
			h.Height = p.Height + 1
		}
	}
	d.byHash[h.Hash()] = h
	return h
}

// finalize sets finalized numbers in passed order.
func (d *testDag) finalize(headers ...*types.Header) {
	for _, h := range headers {
		d.lfNr++
		nr := d.lfNr
		h.Number = &nr
		d.byNr[nr] = h
	}
}

func (d *testDag) finalizer(ctrl *gomock.Controller) *Finalizer {
	bc := NewMockBlockChain(ctrl)
	bc.EXPECT().GetLastFinalizedNumber().AnyTimes().DoAndReturn(func() uint64 { return d.lfNr })
	bc.EXPECT().GetHeader(gomock.Any()).AnyTimes().DoAndReturn(func(h common.Hash) *types.Header { return d.byHash[h] })
	bc.EXPECT().GetHeaderByNumber(gomock.Any()).AnyTimes().DoAndReturn(func(nr uint64) *types.Header { return d.byNr[nr] })
	return &Finalizer{bc: bc}
}

func assertForwardFinalization(t *testing.T, f *Finalizer, spines common.HashArray, base common.Hash, wantBase common.Hash, wantRes common.HashArray) {
	t.Helper()
	res, bSpine, err := f.ForwardFinalization(spines, base)
	testutils.AssertNoError(t, err)
	if bSpine != wantBase {
		t.Fatalf("base spine: got %#x, want %#x", bSpine, wantBase)
	}
	if len(res) != len(wantRes) || (len(res) > 0 && !res.IsEqualTo(wantRes)) {
		t.Fatalf("spines: got %v, want %v", res, wantRes)
	}
}

// TestForwardFinalization reproduces the mainnet case when the chain of a spine
// contains ancestors from a parallel branch with slots greater than the previous spine slot.
func TestForwardFinalization(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	d := newTestDag()
	genesis := d.add(0)
	d.finalize(genesis)
	base := d.add(184, genesis)
	a1 := d.add(96, genesis)
	a2 := d.add(120, a1)
	a3 := d.add(152, a2)
	a4 := d.add(216, a3)
	s1 := d.add(280, a4)
	s2 := d.add(376, base)
	s3 := d.add(440, a1, base)
	s4 := d.add(568, s3)
	s5 := d.add(696, s2)
	d.finalize(base, a1, a2, a3, a4, s1, s2, s3, s4, s5)
	// not finalized spines
	s6 := d.add(728, s4, s5)
	notFinSpine := d.add(200, a3)
	unknown := common.HexToHash("0x01")

	f := d.finalizer(ctrl)
	finSpines := common.HashArray{s1.Hash(), s2.Hash(), s3.Hash(), s4.Hash(), s5.Hash()}

	t.Run("all spines finalized", func(t *testing.T) {
		assertForwardFinalization(t, f, finSpines, base.Hash(), s5.Hash(), common.HashArray{})
	})
	t.Run("last spine not finalized", func(t *testing.T) {
		assertForwardFinalization(t, f, append(finSpines.Copy(), s6.Hash()), base.Hash(), s5.Hash(), common.HashArray{s6.Hash()})
	})
	t.Run("spines partially finalized", func(t *testing.T) {
		assertForwardFinalization(t, f, common.HashArray{s1.Hash(), s2.Hash(), s6.Hash()}, base.Hash(), s2.Hash(), common.HashArray{s6.Hash()})
	})
	t.Run("unknown spine", func(t *testing.T) {
		assertForwardFinalization(t, f, common.HashArray{unknown, s1.Hash()}, base.Hash(), base.Hash(), common.HashArray{unknown, s1.Hash()})
	})
	t.Run("spine slot passed by finalized blocks", func(t *testing.T) {
		assertForwardFinalization(t, f, common.HashArray{notFinSpine.Hash(), s1.Hash()}, base.Hash(), base.Hash(), common.HashArray{notFinSpine.Hash(), s1.Hash()})
	})
}

// TestForwardFinalizationRollback checks that mismatched finalization is detected
// and the base spine is not moved forward (so rollback will be performed).
func TestForwardFinalizationRollback(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	build := func() (d *testDag, base, p1, q1, s *types.Header) {
		d = newTestDag()
		genesis := d.add(0)
		d.finalize(genesis)
		base = d.add(100, genesis)
		d.finalize(base)
		q1 = d.add(120, base)
		p1 = d.add(150, base)
		s = d.add(300, p1, q1)
		return d, base, p1, q1, s
	}

	t.Run("correct order", func(t *testing.T) {
		d, base, p1, q1, s := build()
		d.finalize(q1, p1, s)
		assertForwardFinalization(t, d.finalizer(ctrl), common.HashArray{s.Hash()}, base.Hash(), s.Hash(), common.HashArray{})
	})
	t.Run("extra local spine changes order", func(t *testing.T) {
		// p1 was finalized as a spine locally, so q1 got greater number
		d, base, p1, q1, s := build()
		d.finalize(p1, q1, s)
		assertForwardFinalization(t, d.finalizer(ctrl), common.HashArray{s.Hash()}, base.Hash(), base.Hash(), common.HashArray{s.Hash()})
	})
	t.Run("not ancestor finalized", func(t *testing.T) {
		d, base, p1, q1, s := build()
		z := d.add(130, base)
		d.finalize(q1, z, p1, s)
		assertForwardFinalization(t, d.finalizer(ctrl), common.HashArray{s.Hash()}, base.Hash(), base.Hash(), common.HashArray{s.Hash()})
	})
	t.Run("same slot order", func(t *testing.T) {
		d := newTestDag()
		genesis := d.add(0)
		d.finalize(genesis)
		base := d.add(100, genesis)
		d.finalize(base)
		r1 := d.add(150, base)
		r2 := d.add(150, genesis)
		s := d.add(300, r1, r2)
		sorted := types.OptimisticSortSlotHeaders([]*types.Header{r1, r2})
		first, second := d.byHash[sorted[0]], d.byHash[sorted[1]]

		d.finalize(second, first, s)
		assertForwardFinalization(t, d.finalizer(ctrl), common.HashArray{s.Hash()}, base.Hash(), base.Hash(), common.HashArray{s.Hash()})

		d.lfNr = base.Nr()
		d.finalize(first, second, s)
		assertForwardFinalization(t, d.finalizer(ctrl), common.HashArray{s.Hash()}, base.Hash(), s.Hash(), common.HashArray{})
	})
}
