package user

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/kemnaker/perjadin-backend/internal/models"
)

var ErrUsernameAlreadyUsed = errors.New("nama pengguna sudah digunakan akun lain")

type Repository interface {
	CreateUser(user *models.User) error
	GetUserByEmail(email string) (*models.User, error)
	GetUserByID(id uuid.UUID) (*models.User, error)
	UpdateUser(user *models.User) error
	GetUsers() ([]models.User, error)
	DeleteUser(id uuid.UUID) error
	GetNextTelegramID() (string, error)
}

type repository struct {
	d *sql.DB
}

func NewRepository(sqlDB *sql.DB) Repository {
	return &repository{
		d: sqlDB,
	}
}

func toNullString(s string) sql.NullString {
	if strings.TrimSpace(s) == "" {
		return sql.NullString{Valid: false}
	}
	return sql.NullString{String: strings.TrimSpace(s), Valid: true}
}

func fromNullTime(nt sql.NullTime) time.Time {
	if nt.Valid {
		return nt.Time
	}
	return time.Time{}
}

const userSelectQuery = `
SELECT 
	u.id, 
	u.created_at, 
	u.updated_at, 
	u.email, 
	u.password, 
	u.name, 
	u.role, 
	COALESCE(u.nip, ''), 
	COALESCE(u.nomor_hp, ''), 
	COALESCE(u.pangkat, ''), 
	COALESCE(u.golongan, ''), 
	COALESCE(u.jabatan, ''), 
	COALESCE(u.tingkat_biaya, ''), 
	COALESCE(u.session_id, ''), 
	COALESCE(u.demo_password, ''), 
	COALESCE(u.telegram_id, '') AS telegram_id,
	COALESCE(ta.telegram_username, '') AS telegram_username,
	ta.chat_id IS NOT NULL AS telegram_linked
FROM users u
LEFT JOIN telegram_accounts ta ON ta.user_id = u.id
`

func scanUserRow(scanner interface{ Scan(dest ...interface{}) error }) (*models.User, error) {
	var (
		u              models.User
		createdAt      sql.NullTime
		updatedAt      sql.NullTime
		nip            string
		nomorHP        string
		pangkat        string
		golongan       string
		jabatan        string
		tingkatBiaya   string
		sessionID      string
		demoPassword   string
		telegramID     string
		telegramUser   string
		telegramLinked bool
	)

	err := scanner.Scan(
		&u.ID,
		&createdAt,
		&updatedAt,
		&u.Email,
		&u.Password,
		&u.Name,
		&u.Role,
		&nip,
		&nomorHP,
		&pangkat,
		&golongan,
		&jabatan,
		&tingkatBiaya,
		&sessionID,
		&demoPassword,
		&telegramID,
		&telegramUser,
		&telegramLinked,
	)
	if err != nil {
		return nil, err
	}

	u.CreatedAt = fromNullTime(createdAt)
	u.UpdatedAt = fromNullTime(updatedAt)
	u.NIP = nip
	u.NomorHP = nomorHP
	u.Pangkat = pangkat
	u.Golongan = golongan
	u.Jabatan = jabatan
	u.TingkatBiaya = tingkatBiaya
	u.SessionID = sessionID
	u.DemoPassword = demoPassword
	u.TelegramID = telegramID
	u.TelegramUsername = telegramUser
	u.TelegramLinked = telegramLinked

	return &u, nil
}

func (r *repository) GetNextTelegramID() (string, error) {
	ctx := context.Background()
	var maxNum int
	err := r.d.QueryRowContext(ctx, `
		SELECT COALESCE(MAX(SUBSTRING(UPPER(telegram_id) FROM 5)::integer), 0)
		FROM users
		WHERE UPPER(telegram_id) ~ '^TUS-[0-9]+$'
	`).Scan(&maxNum)
	if err != nil {
		return "TUS-001", nil
	}
	return fmt.Sprintf("TUS-%03d", maxNum+1), nil
}

func (r *repository) CreateUser(user *models.User) error {
	ctx := context.Background()
	if user.ID == uuid.Nil {
		user.ID = uuid.New()
	}

	cleanTel := strings.ToUpper(strings.TrimSpace(user.TelegramID))
	if cleanTel == "" || cleanTel == "AUTO" {
		nextID, err := r.GetNextTelegramID()
		if err == nil && nextID != "" {
			user.TelegramID = nextID
		} else {
			user.TelegramID = "TUS-001"
		}
	} else {
		user.TelegramID = cleanTel
	}

	const insertQuery = `
	INSERT INTO users (
		id, email, password, name, role, nip, nomor_hp, pangkat, golongan, jabatan, tingkat_biaya, session_id, demo_password, telegram_id
	) VALUES (
		$1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14
	) RETURNING created_at, updated_at
	`

	var createdAt, updatedAt sql.NullTime
	err := r.d.QueryRowContext(ctx, insertQuery,
		user.ID,
		user.Email,
		user.Password,
		user.Name,
		user.Role,
		toNullString(user.NIP),
		toNullString(user.NomorHP),
		toNullString(user.Pangkat),
		toNullString(user.Golongan),
		toNullString(user.Jabatan),
		toNullString(user.TingkatBiaya),
		toNullString(user.SessionID),
		toNullString(user.DemoPassword),
		toNullString(user.TelegramID),
	).Scan(&createdAt, &updatedAt)
	if err != nil {
		if strings.Contains(strings.ToLower(err.Error()), "duplicate key") || strings.Contains(err.Error(), "23505") {
			return ErrUsernameAlreadyUsed
		}
		return err
	}

	user.CreatedAt = fromNullTime(createdAt)
	user.UpdatedAt = fromNullTime(updatedAt)

	// If a numeric chat ID was explicitly provided, link it in telegram_accounts.
	// Otherwise, check if telegram_accounts already has a link for this user.
	if chatID, err := strconv.ParseInt(cleanTel, 10, 64); err == nil && chatID > 100000 {
		_, _ = r.d.ExecContext(ctx, `DELETE FROM telegram_accounts WHERE chat_id = $1 AND user_id <> $2`, chatID, user.ID)
		_, _ = r.d.ExecContext(ctx, `
			INSERT INTO telegram_accounts (user_id, chat_id, linked_at)
			VALUES ($1, $2, NOW())
			ON CONFLICT (user_id) DO UPDATE SET chat_id = EXCLUDED.chat_id, linked_at = NOW()
		`, user.ID, chatID)
		user.TelegramLinked = true
	} else {
		var linked bool
		_ = r.d.QueryRowContext(ctx, `SELECT EXISTS(SELECT 1 FROM telegram_accounts WHERE user_id = $1)`, user.ID).Scan(&linked)
		user.TelegramLinked = linked
	}

	return nil
}

func (r *repository) GetUserByEmail(email string) (*models.User, error) {
	ctx := context.Background()
	query := userSelectQuery + ` WHERE u.email = $1 AND u.deleted_at IS NULL LIMIT 1`
	row := r.d.QueryRowContext(ctx, query, email)
	return scanUserRow(row)
}

func (r *repository) GetUserByID(id uuid.UUID) (*models.User, error) {
	ctx := context.Background()
	query := userSelectQuery + ` WHERE u.id = $1 AND u.deleted_at IS NULL LIMIT 1`
	row := r.d.QueryRowContext(ctx, query, id)
	return scanUserRow(row)
}

func (r *repository) UpdateUser(user *models.User) error {
	ctx := context.Background()
	cleanEmail := strings.TrimSpace(user.Email)
	user.Email = cleanEmail

	var exists bool
	if err := r.d.QueryRowContext(ctx, `
		SELECT EXISTS(
			SELECT 1 FROM users
			WHERE LOWER(email) = LOWER($1)
			  AND id <> $2
			  AND deleted_at IS NULL
		)
	`, cleanEmail, user.ID).Scan(&exists); err == nil && exists {
		return ErrUsernameAlreadyUsed
	}

	cleanTel := strings.ToUpper(strings.TrimSpace(user.TelegramID))
	user.TelegramID = cleanTel

	const updateQuery = `
	UPDATE users SET
		email = $2,
		password = $3,
		name = $4,
		role = $5,
		nip = $6,
		nomor_hp = $7,
		pangkat = $8,
		golongan = $9,
		jabatan = $10,
		tingkat_biaya = $11,
		session_id = $12,
		demo_password = $13,
		telegram_id = $14,
		updated_at = CURRENT_TIMESTAMP
	WHERE id = $1 AND deleted_at IS NULL
	RETURNING updated_at
	`

	var updatedAt sql.NullTime
	err := r.d.QueryRowContext(ctx, updateQuery,
		user.ID,
		user.Email,
		user.Password,
		user.Name,
		user.Role,
		toNullString(user.NIP),
		toNullString(user.NomorHP),
		toNullString(user.Pangkat),
		toNullString(user.Golongan),
		toNullString(user.Jabatan),
		toNullString(user.TingkatBiaya),
		toNullString(user.SessionID),
		toNullString(user.DemoPassword),
		toNullString(user.TelegramID),
	).Scan(&updatedAt)
	if err != nil {
		if strings.Contains(strings.ToLower(err.Error()), "duplicate key") || strings.Contains(err.Error(), "23505") {
			return ErrUsernameAlreadyUsed
		}
		return err
	}

	user.UpdatedAt = fromNullTime(updatedAt)

	if cleanTel == "" {
		// Admin completely cleared Telegram ID, remove link
		_, _ = r.d.ExecContext(ctx, `DELETE FROM telegram_accounts WHERE user_id = $1`, user.ID)
		user.TelegramLinked = false
	} else if chatID, err := strconv.ParseInt(cleanTel, 10, 64); err == nil && chatID > 100000 {
		_, _ = r.d.ExecContext(ctx, `DELETE FROM telegram_accounts WHERE chat_id = $1 AND user_id <> $2`, chatID, user.ID)
		_, _ = r.d.ExecContext(ctx, `
			INSERT INTO telegram_accounts (user_id, chat_id, linked_at)
			VALUES ($1, $2, NOW())
			ON CONFLICT (user_id) DO UPDATE SET chat_id = EXCLUDED.chat_id, linked_at = NOW()
		`, user.ID, chatID)
		user.TelegramLinked = true
	} else {
		var linked bool
		_ = r.d.QueryRowContext(ctx, `SELECT EXISTS(SELECT 1 FROM telegram_accounts WHERE user_id = $1)`, user.ID).Scan(&linked)
		user.TelegramLinked = linked
	}

	return nil
}

func (r *repository) GetUsers() ([]models.User, error) {
	ctx := context.Background()
	query := userSelectQuery + ` WHERE u.deleted_at IS NULL ORDER BY u.created_at DESC`
	rows, err := r.d.QueryContext(ctx, query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var users []models.User
	for rows.Next() {
		u, err := scanUserRow(rows)
		if err != nil {
			return nil, err
		}
		users = append(users, *u)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	if users == nil {
		users = []models.User{}
	}

	return users, nil
}

func (r *repository) DeleteUser(id uuid.UUID) error {
	ctx := context.Background()
	_, err := r.d.ExecContext(ctx, `UPDATE users SET deleted_at = CURRENT_TIMESTAMP WHERE id = $1`, id)
	return err
}
