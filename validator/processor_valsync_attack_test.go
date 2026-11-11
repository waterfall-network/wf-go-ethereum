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

package validator

import (
	"math"
	"math/big"
	"slices"
	"testing"
	"time"

	"github.com/golang/mock/gomock"
	"gitlab.waterfall.network/waterfall/protocol/gwat/common"
	"gitlab.waterfall.network/waterfall/protocol/gwat/core/rawdb"
	"gitlab.waterfall.network/waterfall/protocol/gwat/core/state"
	"gitlab.waterfall.network/waterfall/protocol/gwat/core/types"
	"gitlab.waterfall.network/waterfall/protocol/gwat/core/vm"
	"gitlab.waterfall.network/waterfall/protocol/gwat/tests/testutils"
	"gitlab.waterfall.network/waterfall/protocol/gwat/validator/operation"
	"gitlab.waterfall.network/waterfall/protocol/gwat/validator/storage"
	"gitlab.waterfall.network/waterfall/protocol/gwat/validator/testmodels"
)

// valSyncAttackEnv prepares processor and mocks to apply an UpdateBalance ValSync tx
// after ForkSlotValSyncProc, where saved (coordinator) data and tx data may differ.
type valSyncAttackEnv struct {
	processor *Processor
	initTx    *types.Transaction
	msg       *Mockmessage
	bc        *Mockblockchain
	procSlot  uint64
	procEpoch uint64
	procEra   uint64
}

func newValSyncAttackEnv(t *testing.T, ctrl *gomock.Controller) *valSyncAttackEnv {
	t.Helper()

	withdrawalOperation, err := operation.NewWithdrawalOperation(testmodels.Addr6, new(big.Int))
	testutils.AssertNoError(t, err)
	initTxData, err := operation.EncodeToBytes(withdrawalOperation)
	testutils.AssertNoError(t, err)
	initTx := types.NewTx(&types.AccessListTx{Data: initTxData})

	sdb, _ := state.New(common.Hash{}, state.NewDatabase(rawdb.NewMemoryDatabase()), nil)

	msg := NewMockmessage(ctrl)
	msg.EXPECT().TxHash().AnyTimes().Return(common.Hash{})

	bc := NewMockblockchain(ctrl)
	bc.EXPECT().Config().Return(testmodels.TestChainConfig).AnyTimes()
	bc.EXPECT().GetSlotInfo().AnyTimes().Return(&types.SlotInfo{
		GenesisTime:    uint64(time.Now().Unix()),
		SecondsPerSlot: testmodels.TestChainConfig.SecondsPerSlot,
		SlotsPerEpoch:  testmodels.TestChainConfig.SlotsPerEpoch,
	})
	bc.EXPECT().GetEraInfo().AnyTimes().Return(eraInfo)
	bc.EXPECT().Database().AnyTimes().Return(rawdb.NewMemoryDatabase())
	bc.EXPECT().GetTransaction(initTxHash).AnyTimes().Return(initTx, common.Hash{}, uint64(0))
	bc.EXPECT().GetTransactionReceipt(initTxHash).AnyTimes().
		Return(&types.Receipt{Status: types.ReceiptStatusSuccessful}, common.Hash{}, uint64(0))

	conf := testmodels.TestChainConfig
	env := &valSyncAttackEnv{
		processor: NewProcessor(ctx, sdb, bc),
		initTx:    initTx,
		msg:       msg,
		bc:        bc,
		procSlot:  conf.ForkSlotValSyncProc,
	}
	env.procEpoch = env.procSlot / conf.SlotsPerEpoch
	env.procEra = env.procEpoch / conf.EpochsPerEra
	env.processor.ctx.Slot = env.procSlot
	env.processor.ctx.Era = env.procEra
	return env
}

// apply sets the coordinator's saved data (savedActEpoch, savedExitEpoch) and applies
// a tx built by the block creator with arbitrary (txActEpoch, txExitEpoch).
func (env *valSyncAttackEnv) apply(t *testing.T, savedActEpoch, savedExitEpoch, txActEpoch, txExitEpoch uint64) {
	t.Helper()

	amount, _ := new(big.Int).SetString("200000000000000000000", 10)
	balance, _ := new(big.Int).SetString("3100000000000000000000", 10)

	op, err := operation.NewValidatorSyncOperation(
		operation.Ver2,
		types.UpdateBalance,
		initTxHash,
		env.procEpoch,
		0,
		testmodels.Addr6,
		amount,
		&withdrawalAddress,
		balance,
		txActEpoch,
		txExitEpoch,
		new(big.Int),
	)
	testutils.AssertNoError(t, err)

	// data received from coordinator
	env.bc.EXPECT().GetValidatorSyncData(initTxHash).AnyTimes().Return(&types.ValidatorSync{
		InitTxHash:      initTxHash,
		OpType:          types.UpdateBalance,
		ProcEpoch:       env.procEpoch,
		Index:           0,
		Creator:         testmodels.Addr6,
		Amount:          amount,
		Balance:         balance,
		ActivationEpoch: savedActEpoch,
		ExitEpoch:       savedExitEpoch,
		StakeAmount:     new(big.Int),
	})

	opData, err := operation.EncodeToBytes(op)
	testutils.AssertNoError(t, err)
	env.msg.EXPECT().Data().AnyTimes().Return(opData)

	to := env.processor.GetValidatorsStateAddress()
	call(t, env.processor, vm.AccountRef(withdrawalAddress), to, value, env.msg, []error{nil})
}

const ffEpoch = uint64(math.MaxUint64)

// epochs of activation/exit
type actExitEpochs struct {
	act, exit uint64
}

// TestValSyncFix_Activation checks the fix of lost activation while UpdateBalance:
// the validator is not activated in gwat; epochs are taken from coordinator data only.
// Test config: ForkSlotValSyncProc=10000 (epoch 312), ValidatorOpExpireSlots=100,
// so the lost op is expired if its epoch <= 309.
func TestValSyncFix_Activation(t *testing.T) {
	cases := []struct {
		name      string
		saved     actExitEpochs // coordinator data
		tx        actExitEpochs // set by block creator
		activated bool
	}{
		{name: "lost activation", saved: actExitEpochs{100, ffEpoch}, tx: actExitEpochs{100, ffEpoch}, activated: true},
		{name: "forged tx epochs are ignored: activation", saved: actExitEpochs{100, ffEpoch}, tx: actExitEpochs{ffEpoch, ffEpoch}, activated: true},
		{name: "forged tx epochs are ignored: not activated", saved: actExitEpochs{ffEpoch, ffEpoch}, tx: actExitEpochs{1, ffEpoch}},
		{name: "activated and exited", saved: actExitEpochs{100, 200}, tx: actExitEpochs{100, 200}},
		{name: "not expired", saved: actExitEpochs{310, ffEpoch}, tx: actExitEpochs{310, ffEpoch}},
		{name: "future epoch", saved: actExitEpochs{400, ffEpoch}, tx: actExitEpochs{400, ffEpoch}},
		{name: "zero epoch", saved: actExitEpochs{0, ffEpoch}, tx: actExitEpochs{0, ffEpoch}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			ctrl := gomock.NewController(t)
			env := newValSyncAttackEnv(t, ctrl)

			v := storage.NewValidator(pubKey, testmodels.Addr6, &withdrawalAddress)
			v.SetVersion(storage.Ver1)
			// insufficient deposit of the init tx sender
			depositor, _ := types.Sender(types.LatestSigner(testmodels.TestChainConfig), env.initTx)
			stake, _ := new(big.Int).SetString("300000000000000000000", 10)
			v.AddStake(depositor, stake)
			v.SetWithdrawalTx(&initTxHash) // pending refund
			testutils.AssertNoError(t, env.processor.Storage().SetValidator(env.processor.state, v))

			env.apply(t, c.saved.act, c.saved.exit, c.tx.act, c.tx.exit)

			val, err := env.processor.Storage().GetValidator(env.processor.state, testmodels.Addr6)
			testutils.AssertNoError(t, err)
			inList := slices.Contains(env.processor.Storage().GetValidatorsList(env.processor.state), testmodels.Addr6)
			if c.activated {
				testutils.AssertEqual(t, env.procEra+postpone, val.ActivationEra)
				testutils.AssertEqual(t, true, inList)
			} else {
				testutils.AssertEqual(t, ffEpoch, val.ActivationEra)
				testutils.AssertEqual(t, false, inList)
			}
		})
	}
}

// TestValSyncFix_Deactivation checks the fix of lost deactivation while UpdateBalance:
// epochs are taken from coordinator data only.
func TestValSyncFix_Deactivation(t *testing.T) {
	cases := []struct {
		name     string
		actEra   int64 // gwat activation era relative to the current one
		exitEra  uint64
		saved    actExitEpochs // coordinator data
		tx       actExitEpochs // set by block creator
		expExits bool
	}{
		{name: "lost deactivation", actEra: -1, exitEra: ffEpoch, saved: actExitEpochs{100, 200}, tx: actExitEpochs{100, 200}, expExits: true},
		{name: "forged tx epochs are ignored: deactivation", actEra: -1, exitEra: ffEpoch, saved: actExitEpochs{100, 200}, tx: actExitEpochs{100, ffEpoch}, expExits: true},
		{name: "forged tx epochs are ignored: active", actEra: -1, exitEra: ffEpoch, saved: actExitEpochs{100, ffEpoch}, tx: actExitEpochs{100, 1}},
		{name: "not expired", actEra: -1, exitEra: ffEpoch, saved: actExitEpochs{100, 310}, tx: actExitEpochs{100, 310}},
		{name: "future epoch", actEra: -1, exitEra: ffEpoch, saved: actExitEpochs{100, 400}, tx: actExitEpochs{100, 400}},
		{name: "zero epoch", actEra: -1, exitEra: ffEpoch, saved: actExitEpochs{100, 0}, tx: actExitEpochs{100, 0}},
		{name: "not activated by coordinator", actEra: -1, exitEra: ffEpoch, saved: actExitEpochs{ffEpoch, 200}, tx: actExitEpochs{ffEpoch, 200}},
		{name: "activation era is not reached", actEra: 0, exitEra: ffEpoch, saved: actExitEpochs{100, 200}, tx: actExitEpochs{100, 200}},
		{name: "already exited", actEra: -1, exitEra: 10, saved: actExitEpochs{100, 200}, tx: actExitEpochs{100, 200}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			ctrl := gomock.NewController(t)
			env := newValSyncAttackEnv(t, ctrl)

			v := storage.NewValidator(pubKey, testmodels.Addr6, &withdrawalAddress)
			v.SetVersion(storage.Ver1)
			v.SetActivationEra(uint64(int64(env.procEra) + c.actEra))
			v.SetExitEra(c.exitEra)
			v.SetWithdrawalTx(&initTxHash) // pending withdrawal
			testutils.AssertNoError(t, env.processor.Storage().SetValidator(env.processor.state, v))

			env.apply(t, c.saved.act, c.saved.exit, c.tx.act, c.tx.exit)

			val, err := env.processor.Storage().GetValidator(env.processor.state, testmodels.Addr6)
			testutils.AssertNoError(t, err)
			if c.expExits {
				testutils.AssertEqual(t, env.procEra+postpone, val.ExitEra)
			} else {
				testutils.AssertEqual(t, c.exitEra, val.ExitEra)
			}
		})
	}
}

type delegateUpdateBalanceCase struct {
	version      operation.VersionValSyncOp
	amount       *big.Int
	txBalance    *big.Int
	txStake      *big.Int // stake amount set by block creator
	savedBalance *big.Int
	savedStake   *big.Int // stake amount received from coordinator
	errs         []error
	beforeFork   bool // apply before ForkSlotValSyncProc
}

// runDelegateUpdateBalance applies an UpdateBalance tx of a delegating validator
// after ForkSlotValSyncProc and returns the amounts paid out to profit and stake share addresses.
func runDelegateUpdateBalance(t *testing.T, c delegateUpdateBalanceCase) (profitPaid, stakePaid *big.Int) {
	t.Helper()

	dsProfitShare, dsStakeShare, dsExit, dsWithdrawal := operation.TestParamsDelegatingStakeRules()
	rules := operation.NewDelegatingStakeRules(dsProfitShare, dsStakeShare, dsExit, dsWithdrawal)
	delegateData, err := operation.NewDelegatingStakeData(rules, 2, rules)
	testutils.AssertNoError(t, err)

	ctrl := gomock.NewController(t)
	env := newValSyncAttackEnv(t, ctrl)
	if c.beforeFork {
		env.processor.ctx.Slot = env.procSlot - 1
	}

	v := storage.NewValidator(pubKey, testmodels.Addr6, &withdrawalAddress)
	v.SetVersion(storage.Ver1)
	v.DelegatingStake = delegateData
	v.SetActivationEra(env.procEra + 1) // activated, trial period
	v.SetWithdrawalTx(&initTxHash)
	testutils.AssertNoError(t, env.processor.Storage().SetValidator(env.processor.state, v))

	op, err := operation.NewValidatorSyncOperation(
		c.version, types.UpdateBalance, initTxHash, env.procEpoch, 0, testmodels.Addr6,
		c.amount, &withdrawalAddress, c.txBalance, 0, 0, c.txStake,
	)
	testutils.AssertNoError(t, err)
	env.bc.EXPECT().GetValidatorSyncData(initTxHash).AnyTimes().Return(&types.ValidatorSync{
		InitTxHash:  initTxHash,
		OpType:      types.UpdateBalance,
		ProcEpoch:   env.procEpoch,
		Creator:     testmodels.Addr6,
		Amount:      c.amount,
		Balance:     c.savedBalance,
		StakeAmount: c.savedStake,
	})
	opData, err := operation.EncodeToBytes(op)
	testutils.AssertNoError(t, err)
	env.msg.EXPECT().Data().AnyTimes().Return(opData)

	total := func(shares map[common.Address]uint8) *big.Int {
		sum := new(big.Int)
		for a := range shares {
			sum.Add(sum, env.processor.state.GetBalance(a))
		}
		return sum
	}
	profitBefore, stakeBefore := total(rules.ProfitShare()), total(rules.StakeShare())
	errs := c.errs
	if errs == nil {
		errs = []error{nil}
	}
	call(t, env.processor, vm.AccountRef(withdrawalAddress), env.processor.GetValidatorsStateAddress(), value, env.msg, errs)
	return new(big.Int).Sub(total(rules.ProfitShare()), profitBefore), new(big.Int).Sub(total(rules.StakeShare()), stakeBefore)
}

func wat(v int64) *big.Int {
	return new(big.Int).Mul(big.NewInt(v), common.BigWat)
}

// TestValSyncAttack_ForgedBalance checks that a forged Balance does not affect the payout:
// before the fix it minted Balance-EffectiveBalance to profit share addresses.
// Op ver2 has no balance at all (the passed value is ignored).
func TestValSyncAttack_ForgedBalance(t *testing.T) {
	amount := wat(200)
	profitPaid, stakePaid := runDelegateUpdateBalance(t, delegateUpdateBalanceCase{
		version:      operation.Ver2,
		amount:       amount,
		txBalance:    wat(1000000), // forged
		txStake:      wat(0),
		savedBalance: wat(3200),
		savedStake:   wat(0),
	})
	paid := new(big.Int).Add(profitPaid, stakePaid)
	if paid.Cmp(amount) != 0 {
		t.Errorf("VULNERABLE: forged Balance paid out %s wei, withdrawal amount is %s wei", paid, amount)
	}
}

// TestValSyncAttack_ForgedStakeAmount checks that the block creator is not able
// to change the split between stake and rewards.
func TestValSyncAttack_ForgedStakeAmount(t *testing.T) {
	cases := []struct {
		name       string
		txStake    *big.Int
		savedStake *big.Int
	}{
		{name: "stake shifted to rewards", txStake: wat(0), savedStake: wat(400)},
		{name: "rewards shifted to stake", txStake: wat(500), savedStake: wat(400)},
		{name: "no coordinator stake amount", txStake: wat(0), savedStake: nil},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			profitPaid, stakePaid := runDelegateUpdateBalance(t, delegateUpdateBalanceCase{
				version:      operation.Ver2,
				amount:       wat(500),
				txBalance:    wat(2800),
				txStake:      c.txStake,
				savedBalance: wat(2800),
				savedStake:   c.savedStake,
				errs:         []error{ErrMismatchValSyncOp},
			})
			testutils.AssertEqual(t, 0, profitPaid.Sign())
			testutils.AssertEqual(t, 0, stakePaid.Sign())
		})
	}
}

// TestValSyncAttack_OldOpVersion checks that after the fork the op without stake amount (Ver1) is rejected.
func TestValSyncAttack_OldOpVersion(t *testing.T) {
	profitPaid, stakePaid := runDelegateUpdateBalance(t, delegateUpdateBalanceCase{
		version:      operation.Ver1,
		amount:       wat(500),
		txBalance:    wat(2800),
		savedBalance: wat(2800),
		savedStake:   wat(400),
		errs:         []error{ErrInvalidOpVersion},
	})
	testutils.AssertEqual(t, 0, profitPaid.Sign())
	testutils.AssertEqual(t, 0, stakePaid.Sign())
}

// TestValSyncAttack_Ver2BeforeFork checks that op ver2 (without balance)
// applied before the fork fails instead of panic in the legacy payout formula.
func TestValSyncAttack_Ver2BeforeFork(t *testing.T) {
	profitPaid, stakePaid := runDelegateUpdateBalance(t, delegateUpdateBalanceCase{
		version:      operation.Ver2,
		amount:       wat(500),
		txStake:      wat(400),
		savedBalance: wat(2800),
		savedStake:   wat(400),
		errs:         []error{operation.ErrNoBalance},
		beforeFork:   true,
	})
	testutils.AssertEqual(t, 0, profitPaid.Sign())
	testutils.AssertEqual(t, 0, stakePaid.Sign())
}

// TestDelegateRules_DeactivatedWithdrawalSplit checks payouts of a deactivated validator
// with coordinator data: the stake amount is calculated by coordinator (rewards are withdrawn first).
func TestDelegateRules_DeactivatedWithdrawalSplit(t *testing.T) {
	// EffectiveBalance of test config = 3200 wat; balance before withdrawal = 3300 wat
	cases := []struct {
		name    string
		amount  *big.Int
		stake   *big.Int
		balance *big.Int // after debit
	}{
		{name: "full withdrawal (op.Amount=0 on coordinator)", amount: wat(3300), stake: wat(3200), balance: wat(0)},
		{name: "partial: rewards+stake", amount: wat(500), stake: wat(400), balance: wat(2800)},
		{name: "partial: part of rewards", amount: wat(20), stake: wat(0), balance: wat(3280)},
		{name: "partial: part of rewards (larger)", amount: wat(90), stake: wat(0), balance: wat(3210)},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			profitPaid, stakePaid := runDelegateUpdateBalance(t, delegateUpdateBalanceCase{
				version:      operation.Ver2,
				amount:       c.amount,
				txBalance:    c.balance,
				txStake:      c.stake,
				savedBalance: c.balance,
				savedStake:   c.stake,
			})
			expProfit := new(big.Int).Sub(c.amount, c.stake)
			if profitPaid.Cmp(expProfit) != 0 || stakePaid.Cmp(c.stake) != 0 {
				t.Errorf("paid rewards=%s stake=%s, expected rewards=%s stake=%s", profitPaid, stakePaid, expProfit, c.stake)
			}
		})
	}
}
