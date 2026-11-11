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
	"math"
	"math/big"
	"testing"

	"github.com/LFDT-Iguazu/iguazu-types/blockdag/iface"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gitlab.waterfall.network/waterfall/protocol/gwat/common"
	"gitlab.waterfall.network/waterfall/protocol/gwat/core/rawdb"
	"gitlab.waterfall.network/waterfall/protocol/gwat/core/state"
	"gitlab.waterfall.network/waterfall/protocol/gwat/core/types"
	"gitlab.waterfall.network/waterfall/protocol/gwat/core/vm"
	"gitlab.waterfall.network/waterfall/protocol/gwat/crypto"
	"gitlab.waterfall.network/waterfall/protocol/gwat/params"
	"gitlab.waterfall.network/waterfall/protocol/gwat/token"
	tokenOp "gitlab.waterfall.network/waterfall/protocol/gwat/token/operation"
	"gitlab.waterfall.network/waterfall/protocol/gwat/validator"
)

// nonceTestEnv is an isolated environment to apply a single message.
type nonceTestEnv struct {
	cfg     *params.ChainConfig
	db      *state.StateDB
	evm     *vm.EVM
	tp      iface.TokenProcessor
	vp      iface.ValidatorProcessor
	gp      *GasPool
	sender  common.Address
	balance *big.Int
}

const (
	nonceTestBaseFee = 10
	nonceTestGasPool = 50_000_000
)

func newNonceTestEnv(t *testing.T, forkActive bool, sender common.Address) *nonceTestEnv {
	t.Helper()

	db, err := state.New(common.Hash{}, state.NewDatabase(rawdb.NewMemoryDatabase()), nil)
	require.NoError(t, err)
	balance := big.NewInt(1e18)
	db.CreateAccount(sender)
	db.SetBalance(sender, new(big.Int).Set(balance))

	cfg := *params.TestChainConfig
	cfg.ValidatorsStateAddress = &common.Address{'1', '2', '3', '4'}
	cfg.ForkSlotValSyncProc = math.MaxUint64
	if forkActive {
		cfg.ForkSlotValSyncProc = 0
	}

	blockCtx := vm.BlockContext{
		CanTransfer: CanTransfer,
		Transfer:    Transfer,
		BaseFee:     big.NewInt(nonceTestBaseFee),
	}
	bc := &BlockChain{chainConfig: &cfg, db: rawdb.NewMemoryDatabase()}

	return &nonceTestEnv{
		cfg:     &cfg,
		db:      db,
		evm:     vm.NewEVM(blockCtx, vm.TxContext{}, db, &cfg, vm.Config{}),
		tp:      NewTokenProcessorAdapter(token.NewProcessor(blockCtx, db, nil)),
		vp:      NewValidatorProcessorAdapter(validator.NewProcessor(blockCtx, db, bc)),
		gp:      new(GasPool).AddGas(nonceTestGasPool),
		sender:  sender,
		balance: balance,
	}
}

func (env *nonceTestEnv) message(to *common.Address, gasLimit uint64, data []byte) types.Message {
	// GasFeeCap=2*baseFee, GasTipCap=0 → the charged fee is gasLimit*baseFee
	return types.NewMessage(env.sender, to, 0, big.NewInt(0), gasLimit,
		big.NewInt(nonceTestBaseFee), big.NewInt(2*nonceTestBaseFee), big.NewInt(0), data, nil, false)
}

func (env *nonceTestEnv) apply(msg types.Message) (*ExecutionResult, error) {
	return ApplyMessage(env.evm, env.tp, env.vp, msg, env.gp)
}

// burnedFee returns the fee for the whole gas limit.
func burnedFee(gasLimit uint64) *big.Int {
	return new(big.Int).Mul(new(big.Int).SetUint64(gasLimit), big.NewInt(nonceTestBaseFee))
}

// TestTransitionDbNonceConsumedAfterBuyGas verifies that after ValSyncProc fork
// a tx which passed the pre-check (the fee has been charged) consumes its nonce
// whatever the outcome, and the burned gas is reported as used.
func TestTransitionDbNonceConsumedAfterBuyGas(t *testing.T) {
	const gasLimit = 10_000_000

	recipient := common.BytesToAddress([]byte{0xbb, 0xbb})
	// GetOpCode is ok, but the op is not decodable
	badTokenCreate := []byte{tokenOp.Prefix, tokenOp.CreateCode}
	badValidatorOp := []byte{0x01, 0x02, 0x03}

	consensusErrCases := []struct {
		name    string
		to      func(env *nonceTestEnv) *common.Address
		data    []byte
		wantErr error // nil: any non-nil error
	}{
		{
			name:    "ErrMaxInitCodeSizeExceeded",
			to:      func(*nonceTestEnv) *common.Address { return nil },
			data:    make([]byte, params.MaxInitCodeSize+1),
			wantErr: vm.ErrMaxInitCodeSizeExceeded,
		},
		{
			name: "token op decode error",
			to:   func(*nonceTestEnv) *common.Address { return nil },
			data: badTokenCreate,
		},
		{
			name: "invalid validator tx type",
			to:   func(env *nonceTestEnv) *common.Address { return env.cfg.ValidatorsStateAddress },
			data: badValidatorOp,
		},
	}

	for _, c := range consensusErrCases {
		t.Run(c.name+"/fork_active", func(t *testing.T) {
			env := newNonceTestEnv(t, true, common.BytesToAddress([]byte{0xaa, 0x01}))
			res, err := env.apply(env.message(c.to(env), gasLimit, c.data))
			require.Error(t, err)
			if c.wantErr != nil {
				assert.ErrorIs(t, err, c.wantErr)
			}
			assert.Equal(t, uint64(1), env.db.GetNonce(env.sender), "nonce must be consumed")

			require.NotNil(t, res)
			assert.ErrorIs(t, res.Err, err)
			assert.True(t, res.Failed())
			assert.Equal(t, uint64(gasLimit), res.UsedGas, "the whole purchased gas is burned")
			assert.Equal(t, uint64(nonceTestGasPool-gasLimit), env.gp.Gas())
			wantBalance := new(big.Int).Sub(env.balance, burnedFee(gasLimit))
			assert.Equal(t, wantBalance, env.db.GetBalance(env.sender))

			// the same tx can not be applied (and charged) again
			_, err = env.apply(env.message(c.to(env), gasLimit, c.data))
			assert.ErrorIs(t, err, ErrNonceTooLow)
			assert.Equal(t, wantBalance, env.db.GetBalance(env.sender))
		})
	}

	t.Run("token op decode error/fork_inactive/legacy", func(t *testing.T) {
		env := newNonceTestEnv(t, false, common.BytesToAddress([]byte{0xaa, 0x02}))
		res, err := env.apply(env.message(nil, gasLimit, badTokenCreate))
		require.Error(t, err)
		assert.Nil(t, res)
		assert.Equal(t, uint64(0), env.db.GetNonce(env.sender))
	})

	t.Run("ErrIntrinsicGas/fork_active", func(t *testing.T) {
		env := newNonceTestEnv(t, true, common.BytesToAddress([]byte{0xaa, 0x03}))
		res, err := env.apply(env.message(&recipient, 100, nil))
		assert.ErrorIs(t, err, ErrIntrinsicGas)
		assert.Equal(t, uint64(1), env.db.GetNonce(env.sender))
		require.NotNil(t, res)
		assert.Equal(t, uint64(100), res.UsedGas)
	})

	t.Run("pre-check error/fork_active/nothing charged", func(t *testing.T) {
		env := newNonceTestEnv(t, true, common.BytesToAddress([]byte{0xaa, 0x04}))
		env.db.SetBalance(env.sender, big.NewInt(1))
		res, err := env.apply(env.message(&recipient, gasLimit, nil))
		assert.ErrorIs(t, err, ErrInsufficientFunds)
		assert.Nil(t, res)
		assert.Equal(t, uint64(0), env.db.GetNonce(env.sender))
		assert.Equal(t, uint64(nonceTestGasPool), env.gp.Gas())
	})

	t.Run("transfer/fork_active/nonce consumed once", func(t *testing.T) {
		env := newNonceTestEnv(t, true, common.BytesToAddress([]byte{0xaa, 0x05}))
		// processRewards fails as coinbase is not a validator: the gas is already refunded
		res, err := env.apply(env.message(&recipient, params.TxGas, nil))
		require.Error(t, err)
		assert.Equal(t, uint64(1), env.db.GetNonce(env.sender))
		require.NotNil(t, res)
		assert.Equal(t, params.TxGas, res.UsedGas)
		assert.Equal(t, new(big.Int).Sub(env.balance, burnedFee(params.TxGas)), env.db.GetBalance(env.sender))
	})

	t.Run("contract creation/fork_active/nonce consumed once", func(t *testing.T) {
		env := newNonceTestEnv(t, true, common.BytesToAddress([]byte{0xaa, 0x06}))
		_, _ = env.apply(env.message(nil, gasLimit, []byte{0x00}))
		assert.Equal(t, uint64(1), env.db.GetNonce(env.sender))
	})
}

// TestApplyTransactionReceiptOfConsensusError verifies the receipt of a tx
// failed with a consensus error after the gas has been bought.
func TestApplyTransactionReceiptOfConsensusError(t *testing.T) {
	const gasLimit = 10_000_000

	key, err := crypto.GenerateKey()
	require.NoError(t, err)
	sender := crypto.PubkeyToAddress(key.PublicKey)

	applyTx := func(t *testing.T, env *nonceTestEnv, txGas uint64, data []byte) (*types.Receipt, uint64, error) {
		t.Helper()
		tx, err := types.SignNewTx(key, types.MakeSigner(env.cfg), &types.DynamicFeeTx{
			ChainID:   env.cfg.ChainID,
			Nonce:     0,
			GasTipCap: big.NewInt(0),
			GasFeeCap: big.NewInt(2 * nonceTestBaseFee),
			Gas:       txGas,
			To:        nil,
			Data:      data,
		})
		require.NoError(t, err)
		header := &types.Header{BaseFee: big.NewInt(nonceTestBaseFee), GasLimit: nonceTestGasPool}
		var usedGas uint64
		receipt, err := applyTransaction(tx, env.cfg, header, env.db, env.gp, &usedGas, env.evm, env.tp, env.vp)
		return receipt, usedGas, err
	}

	t.Run("fork_active/burned gas reported", func(t *testing.T) {
		env := newNonceTestEnv(t, true, sender)
		receipt, usedGas, err := applyTx(t, env, gasLimit, make([]byte, params.MaxInitCodeSize+1))
		assert.ErrorIs(t, err, vm.ErrMaxInitCodeSizeExceeded)
		require.NotNil(t, receipt)
		assert.Equal(t, types.ReceiptStatusFailed, receipt.Status)
		assert.Equal(t, uint64(gasLimit), receipt.GasUsed)
		assert.Equal(t, uint64(gasLimit), receipt.CumulativeGasUsed)
		assert.Equal(t, uint64(gasLimit), usedGas)
		assert.Equal(t, uint64(1), env.db.GetNonce(sender))
		assert.Equal(t, new(big.Int).Sub(env.balance, burnedFee(gasLimit)), env.db.GetBalance(sender))
	})

	t.Run("fork_inactive/legacy", func(t *testing.T) {
		env := newNonceTestEnv(t, false, sender)
		// gas < intrinsic gas
		receipt, usedGas, err := applyTx(t, env, 100, nil)
		assert.ErrorIs(t, err, ErrIntrinsicGas)
		require.NotNil(t, receipt)
		assert.Equal(t, types.ReceiptStatusFailed, receipt.Status)
		assert.Equal(t, uint64(0), receipt.GasUsed)
		assert.Equal(t, uint64(0), usedGas)
		assert.Equal(t, uint64(0), env.db.GetNonce(sender))
	})
}
