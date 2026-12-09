package gup

import (
	"context"
	"database/sql"
	"errors"
	"net/url"
	"strings"
	"time"

	"github.com/google/uuid"
)

type Repository interface {
	List(ctx context.Context) ([]Transaction, error)
	GetByID(ctx context.Context, id uuid.UUID) (*Transaction, error)
	Create(ctx context.Context, input SaveInput) (*Transaction, error)
	Update(
		ctx context.Context,
		id uuid.UUID,
		input SaveInput,
	) (*Transaction, error)
	Delete(ctx context.Context, id uuid.UUID) error

	GetProcurementTypes(
		ctx context.Context,
	) ([]ProcurementType, error)

	GetAccountCodes(
		ctx context.Context,
	) ([]AccountCode, error)

	CreateProcurementType(
		ctx context.Context,
		name string,
		accountCodeID *uuid.UUID,
		code string,
		mak string,
	) (*ProcurementType, error)

	UpdateProcurementType(
		ctx context.Context,
		id uuid.UUID,
		name string,
		accountCodeID *uuid.UUID,
		code string,
		mak string,
	) (*ProcurementType, error)

	DeleteProcurementType(
		ctx context.Context,
		id uuid.UUID,
	) error

	GetFundingSources(
		ctx context.Context,
		year int,
	) ([]FundingSource, error)
}

type repository struct {
	db *sql.DB
}

func NewRepository(db *sql.DB) Repository {
	return &repository{db: db}
}

const transactionSelect = `
SELECT
	gt.id,
	gt.business_id,
	gt.payment_description,
	gt.procurement_type_id,
	pt.name,
	ac.code,
	ac.mak,
	gt.funding_source_id,
	COALESCE(fs.gup_label, ''),
	gt.value_amount::BIGINT,
	gt.paid_amount::BIGINT,
	gt.tax_amount::BIGINT,
	gt.difference_amount::BIGINT,
	gt.receipt_date,
	COALESCE(gt.recipient, ''),
	COALESCE(gt.pum, ''),
	COALESCE(gt.document_filename, ''),
	COALESCE(gt.document_original_name, ''),
	COALESCE(gt.document_mime, ''),
	COALESCE(gt.document_size, 0)::BIGINT,
	gt.created_at,
	gt.updated_at
FROM gup_transactions gt
JOIN procurement_types pt
	ON pt.id = gt.procurement_type_id
JOIN account_codes ac
	ON ac.id = pt.account_code_id
LEFT JOIN funding_sources fs
	ON fs.id = gt.funding_source_id
`

type rowScanner interface {
	Scan(dest ...any) error
}

func scanTransaction(scanner rowScanner) (*Transaction, error) {
	var result Transaction
	var fundingSourceID uuid.NullUUID
	var receiptDate sql.NullTime

	err := scanner.Scan(
		&result.ID,
		&result.BusinessID,
		&result.PaymentDescription,
		&result.ProcurementTypeID,
		&result.ProcurementTypeName,
		&result.AccountCode,
		&result.MAK,
		&fundingSourceID,
		&result.FundingSourceLabel,
		&result.ValueAmount,
		&result.PaidAmount,
		&result.TaxAmount,
		&result.DifferenceAmount,
		&receiptDate,
		&result.Recipient,
		&result.PUM,
		&result.DocumentFilename,
		&result.DocumentOriginalName,
		&result.DocumentMIME,
		&result.DocumentSize,
		&result.CreatedAt,
		&result.UpdatedAt,
	)

	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrNotFound
	}

	if err != nil {
		return nil, err
	}

	if fundingSourceID.Valid {
		id := fundingSourceID.UUID
		result.FundingSourceID = &id
	}

	if receiptDate.Valid {
		result.ReceiptDate = receiptDate.Time.Format("2006-01-02")
	}

	if result.DocumentFilename != "" {
		result.DocumentURL = "/uploads/gup/" +
			url.PathEscape(result.DocumentFilename)
	}

	return &result, nil
}

func (r *repository) List(
	ctx context.Context,
) ([]Transaction, error) {
	query := transactionSelect + `
		ORDER BY gt.receipt_date DESC NULLS LAST,
		gt.created_at DESC
	`

	rows, err := r.db.QueryContext(ctx, query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	results := make([]Transaction, 0)

	for rows.Next() {
		transaction, err := scanTransaction(rows)
		if err != nil {
			return nil, err
		}

		results = append(results, *transaction)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return results, nil
}

func (r *repository) GetByID(
	ctx context.Context,
	id uuid.UUID,
) (*Transaction, error) {
	query := transactionSelect + `
		WHERE gt.id = $1
	`

	return scanTransaction(
		r.db.QueryRowContext(ctx, query, id),
	)
}

func (r *repository) Create(
	ctx context.Context,
	input SaveInput,
) (*Transaction, error) {
	query := `
		INSERT INTO gup_transactions (
			business_id,
			payment_description,
			procurement_type_id,
			funding_source_id,
			value_amount,
			paid_amount,
			tax_amount,
			receipt_date,
			recipient,
			pum,
			document_filename,
			document_original_name,
			document_mime,
			document_size
		)
		VALUES (
			$1, $2, $3, $4, $5, $6, $7,
			$8, $9, $10, $11, $12, $13, $14
		)
		RETURNING id
	`

	var id uuid.UUID

	err := r.db.QueryRowContext(
		ctx,
		query,
		input.BusinessID,
		input.PaymentDescription,
		input.ProcurementTypeID,
		nullableUUID(input.FundingSourceID),
		input.ValueAmount,
		input.PaidAmount,
		input.TaxAmount,
		input.ReceiptDate,
		nullableString(input.Recipient),
		nullableString(input.PUM),
		nullableString(input.DocumentFilename),
		nullableString(input.DocumentOriginal),
		nullableString(input.DocumentMIME),
		nullableDocumentSize(
			input.DocumentFilename,
			input.DocumentSize,
		),
	).Scan(&id)

	if err != nil {
		return nil, err
	}

	return r.GetByID(ctx, id)
}

func (r *repository) Update(
	ctx context.Context,
	id uuid.UUID,
	input SaveInput,
) (*Transaction, error) {
	query := `
		UPDATE gup_transactions
		SET
			payment_description = $1,
			procurement_type_id = $2,
			funding_source_id = $3,
			value_amount = $4,
			paid_amount = $5,
			tax_amount = $6,
			receipt_date = $7,
			recipient = $8,
			pum = $9,
			document_filename = $10,
			document_original_name = $11,
			document_mime = $12,
			document_size = $13,
			updated_at = CURRENT_TIMESTAMP
		WHERE id = $14
	`

	result, err := r.db.ExecContext(
		ctx,
		query,
		input.PaymentDescription,
		input.ProcurementTypeID,
		nullableUUID(input.FundingSourceID),
		input.ValueAmount,
		input.PaidAmount,
		input.TaxAmount,
		input.ReceiptDate,
		nullableString(input.Recipient),
		nullableString(input.PUM),
		nullableString(input.DocumentFilename),
		nullableString(input.DocumentOriginal),
		nullableString(input.DocumentMIME),
		nullableDocumentSize(
			input.DocumentFilename,
			input.DocumentSize,
		),
		id,
	)

	if err != nil {
		return nil, err
	}

	affected, err := result.RowsAffected()
	if err != nil {
		return nil, err
	}

	if affected == 0 {
		return nil, ErrNotFound
	}

	return r.GetByID(ctx, id)
}

func (r *repository) Delete(
	ctx context.Context,
	id uuid.UUID,
) error {
	result, err := r.db.ExecContext(
		ctx,
		`DELETE FROM gup_transactions WHERE id = $1`,
		id,
	)

	if err != nil {
		return err
	}

	affected, err := result.RowsAffected()
	if err != nil {
		return err
	}

	if affected == 0 {
		return ErrNotFound
	}

	return nil
}

func (r *repository) GetProcurementTypes(
	ctx context.Context,
) ([]ProcurementType, error) {
	query := `
		SELECT
			pt.id,
			pt.name,
			pt.account_code_id,
			ac.code,
			ac.mak
		FROM procurement_types pt
		JOIN account_codes ac
			ON ac.id = pt.account_code_id
		WHERE pt.is_active = TRUE
		ORDER BY ac.code, pt.name
	`

	rows, err := r.db.QueryContext(ctx, query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	results := make([]ProcurementType, 0)

	for rows.Next() {
		var item ProcurementType

		if err := rows.Scan(
			&item.ID,
			&item.Name,
			&item.AccountCodeID,
			&item.AccountCode,
			&item.MAK,
		); err != nil {
			return nil, err
		}

		results = append(results, item)
	}

	return results, rows.Err()
}

func (r *repository) GetAccountCodes(
	ctx context.Context,
) ([]AccountCode, error) {
	rows, err := r.db.QueryContext(ctx, `
		SELECT id, code, mak, COALESCE(description, '')
		FROM account_codes
		ORDER BY code
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	results := make([]AccountCode, 0)
	for rows.Next() {
		var item AccountCode
		if err := rows.Scan(&item.ID, &item.Code, &item.MAK, &item.Description); err != nil {
			return nil, err
		}
		results = append(results, item)
	}
	return results, rows.Err()
}

func (r *repository) resolveOrUpsertAccountCode(
	ctx context.Context,
	tx *sql.Tx,
	accountCodeID *uuid.UUID,
	code string,
	mak string,
) (uuid.UUID, string, string, error) {
	if accountCodeID != nil && *accountCodeID != uuid.Nil {
		var resolvedCode, resolvedMAK string
		err := tx.QueryRowContext(ctx, `
			SELECT code, mak FROM account_codes WHERE id = $1
		`, *accountCodeID).Scan(&resolvedCode, &resolvedMAK)
		if errors.Is(err, sql.ErrNoRows) {
			return uuid.Nil, "", "", &ValidationError{Message: "Kode akun yang dipilih tidak ditemukan"}
		}
		if err != nil {
			return uuid.Nil, "", "", err
		}
		return *accountCodeID, resolvedCode, resolvedMAK, nil
	}

	cleanCode := strings.TrimSpace(code)
	cleanMAK := strings.TrimSpace(mak)
	if cleanCode == "" {
		return uuid.Nil, "", "", &ValidationError{Message: "Kode akun wajib dipilih atau diisi"}
	}
	if cleanMAK == "" {
		cleanMAK = cleanCode
	}

	var id uuid.UUID
	var resolvedCode, resolvedMAK string
	err := tx.QueryRowContext(ctx, `
		INSERT INTO account_codes (code, mak)
		VALUES ($1, $2)
		ON CONFLICT (code) DO UPDATE SET mak = EXCLUDED.mak
		RETURNING id, code, mak
	`, cleanCode, cleanMAK).Scan(&id, &resolvedCode, &resolvedMAK)
	if err != nil {
		return uuid.Nil, "", "", err
	}
	return id, resolvedCode, resolvedMAK, nil
}

func (r *repository) CreateProcurementType(
	ctx context.Context,
	name string,
	accountCodeID *uuid.UUID,
	code string,
	mak string,
) (*ProcurementType, error) {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()

	acID, acCode, acMAK, err := r.resolveOrUpsertAccountCode(ctx, tx, accountCodeID, code, mak)
	if err != nil {
		return nil, err
	}

	var ptID uuid.UUID
	var ptName string
	err = tx.QueryRowContext(ctx, `
		INSERT INTO procurement_types (account_code_id, name, is_active)
		VALUES ($1, $2, TRUE)
		ON CONFLICT (name) DO UPDATE
		SET account_code_id = EXCLUDED.account_code_id,
			is_active = TRUE
		RETURNING id, name
	`, acID, name).Scan(&ptID, &ptName)
	if err != nil {
		return nil, err
	}

	// Pastikan baris pagu (budgets) tahun berjalan tersedia dengan nilai awal 0 (tidak menimpa jika sudah ada)
	_, _ = tx.ExecContext(ctx, `
		INSERT INTO budgets (year, procurement_type_id, amount)
		VALUES ($1, $2, 0)
		ON CONFLICT (year, procurement_type_id) DO NOTHING
	`, time.Now().Year(), ptID)

	if err := tx.Commit(); err != nil {
		return nil, err
	}

	return &ProcurementType{
		ID:            ptID,
		Name:          ptName,
		AccountCodeID: acID,
		AccountCode:   acCode,
		MAK:           acMAK,
	}, nil
}

func (r *repository) UpdateProcurementType(
	ctx context.Context,
	id uuid.UUID,
	name string,
	accountCodeID *uuid.UUID,
	code string,
	mak string,
) (*ProcurementType, error) {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()

	acID, acCode, acMAK, err := r.resolveOrUpsertAccountCode(ctx, tx, accountCodeID, code, mak)
	if err != nil {
		return nil, err
	}

	var ptID uuid.UUID
	var ptName string
	err = tx.QueryRowContext(ctx, `
		UPDATE procurement_types
		SET name = $2, account_code_id = $3, is_active = TRUE
		WHERE id = $1
		RETURNING id, name
	`, id, name, acID).Scan(&ptID, &ptName)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, err
	}

	if err := tx.Commit(); err != nil {
		return nil, err
	}

	return &ProcurementType{
		ID:            ptID,
		Name:          ptName,
		AccountCodeID: acID,
		AccountCode:   acCode,
		MAK:           acMAK,
	}, nil
}

func (r *repository) DeleteProcurementType(
	ctx context.Context,
	id uuid.UUID,
) error {
	var txCount int
	if err := r.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM gup_transactions WHERE procurement_type_id = $1`, id).Scan(&txCount); err != nil {
		return err
	}

	var budgetNonZero int
	if err := r.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM budgets WHERE procurement_type_id = $1 AND amount > 0`, id).Scan(&budgetNonZero); err != nil {
		return err
	}

	if txCount > 0 || budgetNonZero > 0 {
		res, err := r.db.ExecContext(ctx, `UPDATE procurement_types SET is_active = FALSE WHERE id = $1`, id)
		if err != nil {
			return err
		}
		if aff, _ := res.RowsAffected(); aff == 0 {
			return ErrNotFound
		}
		return nil
	}

	_, _ = r.db.ExecContext(ctx, `DELETE FROM budgets WHERE procurement_type_id = $1 AND amount = 0`, id)
	res, err := r.db.ExecContext(ctx, `DELETE FROM procurement_types WHERE id = $1`, id)
	if err != nil {
		return err
	}
	if aff, _ := res.RowsAffected(); aff == 0 {
		return ErrNotFound
	}
	return nil
}

func ensureFundingSourcesYear(ctx context.Context, db *sql.DB, year int) error {
	if year < 2020 || year > 2100 {
		return nil
	}
	const seedQuery = `
		INSERT INTO funding_sources (year, month_number, month_name, gup_label)
		VALUES
			($1, 1, 'Januari', 'GUP 1'),
			($1, 2, 'Februari', 'GUP 2'),
			($1, 3, 'Maret', 'GUP 3'),
			($1, 4, 'April', 'GUP 4'),
			($1, 5, 'Mei', 'GUP 5'),
			($1, 6, 'Juni', 'GUP 6'),
			($1, 7, 'Juli', 'GUP 7'),
			($1, 8, 'Agustus', 'GUP 8'),
			($1, 9, 'September', 'GUP 9'),
			($1, 10, 'Oktober', 'GUP 10'),
			($1, 11, 'November', 'GUP 11'),
			($1, 12, 'Desember', 'GUP 12')
		ON CONFLICT (year, month_number) DO NOTHING
	`
	_, err := db.ExecContext(ctx, seedQuery, year)
	return err
}

func (r *repository) GetFundingSources(
	ctx context.Context,
	year int,
) ([]FundingSource, error) {
	if err := ensureFundingSourcesYear(ctx, r.db, year); err != nil {
		return nil, err
	}
	query := `
		SELECT
			id,
			year,
			month_number,
			month_name,
			gup_label
		FROM funding_sources
		WHERE year = $1
		ORDER BY month_number
	`

	rows, err := r.db.QueryContext(ctx, query, year)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	results := make([]FundingSource, 0)

	for rows.Next() {
		var item FundingSource

		if err := rows.Scan(
			&item.ID,
			&item.Year,
			&item.MonthNumber,
			&item.MonthName,
			&item.GUPLabel,
		); err != nil {
			return nil, err
		}

		results = append(results, item)
	}

	return results, rows.Err()
}

func nullableUUID(id *uuid.UUID) any {
	if id == nil {
		return nil
	}

	return *id
}

func nullableString(value string) any {
	if value == "" {
		return nil
	}

	return value
}

func nullableDocumentSize(
	filename string,
	size int64,
) any {
	if filename == "" {
		return nil
	}

	return size
}