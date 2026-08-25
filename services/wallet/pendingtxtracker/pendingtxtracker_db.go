package pendingtxtracker

import (
	"database/sql"

	sq "github.com/Masterminds/squirrel"

	"github.com/kleemapp/kleem-go/internal/db/sqlite"
	ac "github.com/kleemapp/kleem-go/services/wallet/activity/common"
)

type TrackedTx struct {
	ID        TxIdentity  `json:"id"`
	Timestamp uint64      `json:"timestamp"`
	Kleem    ac.TxKleem `json:"kleem"`
}

type DB struct {
	db *sql.DB
}

func NewDB(db *sql.DB) *DB {
	return &DB{db: db}
}

func (db *DB) PutTx(transaction TrackedTx) (err error) {
	var tx *sql.Tx
	tx, err = db.db.Begin()
	if err != nil {
		return err
	}
	defer func() {
		if err == nil {
			err = tx.Commit()
			return
		}
		_ = tx.Rollback()
	}()

	return putTx(tx, transaction)
}

func (db *DB) GetTx(txID TxIdentity) (tx TrackedTx, err error) {
	q := sq.Select("chain_id", "tx_hash", "tx_kleem", "timestamp").
		From("tracked_transactions").
		Where(sq.Eq{"chain_id": txID.ChainID, "tx_hash": txID.Hash})

	query, args, err := q.ToSql()
	if err != nil {
		return
	}

	row := db.db.QueryRow(query, args...)
	err = row.Scan(&tx.ID.ChainID, &tx.ID.Hash, &tx.Kleem, &tx.Timestamp)

	return
}

func putTx(creator sqlite.StatementCreator, tx TrackedTx) error {
	q := sq.Replace("tracked_transactions").
		Columns("chain_id", "tx_hash", "tx_kleem", "timestamp").
		Values(tx.ID.ChainID, tx.ID.Hash, tx.Kleem, tx.Timestamp)

	query, args, err := q.ToSql()
	if err != nil {
		return err
	}

	stmt, err := creator.Prepare(query)
	if err != nil {
		return err
	}
	defer stmt.Close()

	_, err = stmt.Exec(args...)

	return err
}

func (db *DB) UpdateTxKleem(txID TxIdentity, kleem ac.TxKleem) (err error) {
	var tx *sql.Tx
	tx, err = db.db.Begin()
	if err != nil {
		return err
	}
	defer func() {
		if err == nil {
			err = tx.Commit()
			return
		}
		_ = tx.Rollback()
	}()

	return updateTxKleem(tx, txID, kleem)
}

func updateTxKleem(creator sqlite.StatementCreator, txID TxIdentity, kleem ac.TxKleem) error {
	q := sq.Update("tracked_transactions").
		Set("tx_kleem", kleem).
		Where(sq.Eq{"chain_id": txID.ChainID, "tx_hash": txID.Hash})

	query, args, err := q.ToSql()
	if err != nil {
		return err
	}

	stmt, err := creator.Prepare(query)
	if err != nil {
		return err
	}
	defer stmt.Close()

	_, err = stmt.Exec(args...)

	return err
}
