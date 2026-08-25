package pendingtxtracker

//go:generate go tool mockgen -package=mock_pendingtxtracker -source=txkleemfetcher.go -destination=mock/txkleemfetcher.go

import (
	"context"
	"encoding/json"
	"time"

	eth "github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
	ethrpc "github.com/ethereum/go-ethereum/rpc"
	"go.uber.org/zap"

	"github.com/kleemapp/kleem-go/internal/rpc"
	ac "github.com/kleemapp/kleem-go/services/wallet/activity/common"
	"github.com/kleemapp/kleem-go/services/wallet/common"
)

type TxKleemRes struct {
	Kleem ac.TxKleem
	Hash   eth.Hash
}

type TxKleemFetcher interface {
	FetchTxKleem(ctx context.Context, chainID common.ChainID, hashes []eth.Hash) ([]TxKleemRes, error)
}

type BatchTxKleemFetcher struct {
	ethClientGetter rpc.EthClientGetter
	logger          *zap.Logger
}

func NewBatchTxKleemFetcher(ethClientGetter rpc.EthClientGetter, logger *zap.Logger) *BatchTxKleemFetcher {
	return &BatchTxKleemFetcher{
		ethClientGetter: ethClientGetter,
		logger:          logger,
	}
}

// fetchBatchTxKleem returns not pending transactions (confirmed or errored)
// it excludes the still pending or errored request from the result
func (f *BatchTxKleemFetcher) FetchTxKleem(ctx context.Context, chainID common.ChainID, hashes []eth.Hash) ([]TxKleemRes, error) {
	chainClient, err := f.ethClientGetter.EthClient(uint64(chainID))
	if err != nil {
		f.logger.Error("Failed to get chain client", zap.Error(err))
		return nil, err
	}

	reqCtx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()

	batch := make([]ethrpc.BatchElem, 0, len(hashes))
	for _, hash := range hashes {
		batch = append(batch, ethrpc.BatchElem{
			Method: GetTransactionReceiptRPCName,
			Args:   []interface{}{hash},
			Result: new(nullableReceipt),
		})
	}

	err = chainClient.BatchCallContext(reqCtx, batch)
	if err != nil {
		f.logger.Error("Transactions request fail", zap.Error(err))
		return nil, err
	}

	res := make([]TxKleemRes, 0, len(batch))
	for i, b := range batch {
		err := b.Error
		if err != nil {
			f.logger.Error("Failed to get transaction", zap.Stringer("hash", hashes[i]), zap.Error(err))
			continue
		}

		if b.Result == nil {
			f.logger.Error("Transaction not found", zap.Stringer("hash", hashes[i]))
			continue
		}

		receiptWrapper, ok := b.Result.(*nullableReceipt)
		if !ok {
			f.logger.Error("Failed to cast transaction receipt", zap.Stringer("hash", hashes[i]))
			continue
		}

		if receiptWrapper == nil || receiptWrapper.Receipt == nil {
			// the transaction is not available yet
			continue
		}

		receipt := receiptWrapper.Receipt
		isPending := receipt != nil && receipt.BlockNumber == nil
		if !isPending {
			var kleem ac.TxKleem
			if receipt.Kleem == types.ReceiptKleemSuccessful {
				kleem = ac.Success
			} else {
				kleem = ac.Failed
			}
			res = append(res, TxKleemRes{
				Hash:   hashes[i],
				Kleem: kleem,
			})
		}
	}
	return res, nil
}

type nullableReceipt struct {
	*types.Receipt
}

func (nr *nullableReceipt) UnmarshalJSON(data []byte) error {
	transactionNotAvailable := (string(data) == "null")
	if transactionNotAvailable {
		return nil
	}
	return json.Unmarshal(data, &nr.Receipt)
}
