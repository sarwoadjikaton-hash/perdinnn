package pimpinan

import (
	"context"
	"database/sql"
	"strings"
	"time"

	"github.com/google/uuid"
)

type Repository interface {
	GetAll(ctx context.Context) ([]Pimpinan, error)
	GetByID(ctx context.Context, id uuid.UUID) (*Pimpinan, error)
	Create(ctx context.Context, p *Pimpinan, pendampings []string) error
	Update(ctx context.Context, p *Pimpinan, pendampings []string) error
	Delete(ctx context.Context, id uuid.UUID) error
	AddPendamping(ctx context.Context, item *PendampingItem) error
	DeletePendamping(ctx context.Context, id uuid.UUID) error
}

type repository struct {
	db *sql.DB
}

func NewRepository(db *sql.DB) Repository {
	return &repository{db: db}
}

func (r *repository) GetAll(ctx context.Context) ([]Pimpinan, error) {
	queryPimpinan := `
		SELECT id, nama, jabatan, COALESCE(username, ''), COALESCE(jabatan_pendamping, 'Pelaksana Biro Umum'), created_at, updated_at
		FROM pimpinan
		ORDER BY 
			CASE 
				WHEN jabatan ILIKE '%sekretaris jenderal%' THEN 1
				WHEN jabatan ILIKE '%staf khusus%' THEN 2
				WHEN jabatan ILIKE '%staf ahli%' THEN 3
				ELSE 4
			END,
			nama ASC
	`
	rows, err := r.db.QueryContext(ctx, queryPimpinan)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var pimpinanList []Pimpinan
	pimpinanMap := make(map[uuid.UUID]int)

	for rows.Next() {
		var p Pimpinan
		var createdAt, updatedAt sql.NullTime
		if err := rows.Scan(&p.ID, &p.Nama, &p.Jabatan, &p.Username, &p.JabatanPendamping, &createdAt, &updatedAt); err != nil {
			return nil, err
		}
		if createdAt.Valid {
			p.CreatedAt = createdAt.Time
		}
		if updatedAt.Valid {
			p.UpdatedAt = updatedAt.Time
		}
		p.PendampingList = []PendampingItem{}
		p.PendampingNames = []string{}
		pimpinanMap[p.ID] = len(pimpinanList)
		pimpinanList = append(pimpinanList, p)
	}

	if len(pimpinanList) == 0 {
		return []Pimpinan{}, nil
	}

	queryPendamping := `
		SELECT id, pimpinan_id, nama, COALESCE(jabatan, 'Pelaksana Biro Umum'), COALESCE(nip, '-'), created_at, updated_at
		FROM pimpinan_pendamping
		ORDER BY created_at ASC
	`
	pRows, err := r.db.QueryContext(ctx, queryPendamping)
	if err != nil {
		return pimpinanList, nil // Return list even if pendamping query fails
	}
	defer pRows.Close()

	for pRows.Next() {
		var item PendampingItem
		var createdAt, updatedAt sql.NullTime
		if err := pRows.Scan(&item.ID, &item.PimpinanID, &item.Nama, &item.Jabatan, &item.NIP, &createdAt, &updatedAt); err != nil {
			continue
		}
		if createdAt.Valid {
			item.CreatedAt = createdAt.Time
		}
		if updatedAt.Valid {
			item.UpdatedAt = updatedAt.Time
		}
		if idx, ok := pimpinanMap[item.PimpinanID]; ok {
			pimpinanList[idx].PendampingList = append(pimpinanList[idx].PendampingList, item)
			pimpinanList[idx].PendampingNames = append(pimpinanList[idx].PendampingNames, item.Nama)
		}
	}

	return pimpinanList, nil
}

func (r *repository) GetByID(ctx context.Context, id uuid.UUID) (*Pimpinan, error) {
	query := `
		SELECT id, nama, jabatan, COALESCE(username, ''), COALESCE(jabatan_pendamping, 'Pelaksana Biro Umum'), created_at, updated_at
		FROM pimpinan
		WHERE id = $1
	`
	var p Pimpinan
	var createdAt, updatedAt sql.NullTime
	err := r.db.QueryRowContext(ctx, query, id).Scan(&p.ID, &p.Nama, &p.Jabatan, &p.Username, &p.JabatanPendamping, &createdAt, &updatedAt)
	if err != nil {
		return nil, err
	}
	if createdAt.Valid {
		p.CreatedAt = createdAt.Time
	}
	if updatedAt.Valid {
		p.UpdatedAt = updatedAt.Time
	}
	p.PendampingList = []PendampingItem{}
	p.PendampingNames = []string{}

	rows, err := r.db.QueryContext(ctx, `
		SELECT id, pimpinan_id, nama, COALESCE(jabatan, 'Pelaksana Biro Umum'), COALESCE(nip, '-'), created_at, updated_at
		FROM pimpinan_pendamping
		WHERE pimpinan_id = $1
		ORDER BY created_at ASC
	`, id)
	if err == nil {
		defer rows.Close()
		for rows.Next() {
			var item PendampingItem
			var cAt, uAt sql.NullTime
			if err := rows.Scan(&item.ID, &item.PimpinanID, &item.Nama, &item.Jabatan, &item.NIP, &cAt, &uAt); err == nil {
				if cAt.Valid {
					item.CreatedAt = cAt.Time
				}
				if uAt.Valid {
					item.UpdatedAt = uAt.Time
				}
				p.PendampingList = append(p.PendampingList, item)
				p.PendampingNames = append(p.PendampingNames, item.Nama)
			}
		}
	}

	return &p, nil
}

func (r *repository) Create(ctx context.Context, p *Pimpinan, pendampings []string) error {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()

	if p.ID == uuid.Nil {
		p.ID = uuid.New()
	}
	now := time.Now()
	p.CreatedAt = now
	p.UpdatedAt = now

	if p.JabatanPendamping == "" {
		p.JabatanPendamping = "Pelaksana Biro Umum"
	}

	query := `
		INSERT INTO pimpinan (id, nama, jabatan, username, jabatan_pendamping, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7)
	`
	_, err = tx.ExecContext(ctx, query, p.ID, p.Nama, p.Jabatan, p.Username, p.JabatanPendamping, p.CreatedAt, p.UpdatedAt)
	if err != nil {
		return err
	}

	for _, name := range pendampings {
		trimmed := strings.TrimSpace(name)
		if trimmed == "" {
			continue
		}
		item := PendampingItem{
			ID:         uuid.New(),
			PimpinanID: p.ID,
			Nama:       trimmed,
			Jabatan:    p.JabatanPendamping,
			NIP:        "-",
			CreatedAt:  now,
			UpdatedAt:  now,
		}
		_, err = tx.ExecContext(ctx, `
			INSERT INTO pimpinan_pendamping (id, pimpinan_id, nama, jabatan, nip, created_at, updated_at)
			VALUES ($1, $2, $3, $4, $5, $6, $7)
		`, item.ID, item.PimpinanID, item.Nama, item.Jabatan, item.NIP, item.CreatedAt, item.UpdatedAt)
		if err != nil {
			return err
		}
		p.PendampingList = append(p.PendampingList, item)
		p.PendampingNames = append(p.PendampingNames, trimmed)
	}

	return tx.Commit()
}

func (r *repository) Update(ctx context.Context, p *Pimpinan, pendampings []string) error {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()

	now := time.Now()
	p.UpdatedAt = now
	if p.JabatanPendamping == "" {
		p.JabatanPendamping = "Pelaksana Biro Umum"
	}

	query := `
		UPDATE pimpinan
		SET nama = $1, jabatan = $2, username = $3, jabatan_pendamping = $4, updated_at = $5
		WHERE id = $6
	`
	_, err = tx.ExecContext(ctx, query, p.Nama, p.Jabatan, p.Username, p.JabatanPendamping, p.UpdatedAt, p.ID)
	if err != nil {
		return err
	}

	if pendampings != nil {
		_, err = tx.ExecContext(ctx, `DELETE FROM pimpinan_pendamping WHERE pimpinan_id = $1`, p.ID)
		if err != nil {
			return err
		}

		p.PendampingList = []PendampingItem{}
		p.PendampingNames = []string{}

		for _, name := range pendampings {
			trimmed := strings.TrimSpace(name)
			if trimmed == "" {
				continue
			}
			item := PendampingItem{
				ID:         uuid.New(),
				PimpinanID: p.ID,
				Nama:       trimmed,
				Jabatan:    p.JabatanPendamping,
				NIP:        "-",
				CreatedAt:  now,
				UpdatedAt:  now,
			}
			_, err = tx.ExecContext(ctx, `
				INSERT INTO pimpinan_pendamping (id, pimpinan_id, nama, jabatan, nip, created_at, updated_at)
				VALUES ($1, $2, $3, $4, $5, $6, $7)
			`, item.ID, item.PimpinanID, item.Nama, item.Jabatan, item.NIP, item.CreatedAt, item.UpdatedAt)
			if err != nil {
				return err
			}
			p.PendampingList = append(p.PendampingList, item)
			p.PendampingNames = append(p.PendampingNames, trimmed)
		}
	}

	return tx.Commit()
}

func (r *repository) Delete(ctx context.Context, id uuid.UUID) error {
	_, err := r.db.ExecContext(ctx, `DELETE FROM pimpinan WHERE id = $1`, id)
	return err
}

func (r *repository) AddPendamping(ctx context.Context, item *PendampingItem) error {
	if item.ID == uuid.Nil {
		item.ID = uuid.New()
	}
	now := time.Now()
	item.CreatedAt = now
	item.UpdatedAt = now
	if item.Jabatan == "" {
		item.Jabatan = "Pelaksana Biro Umum"
	}
	if item.NIP == "" {
		item.NIP = "-"
	}
	_, err := r.db.ExecContext(ctx, `
		INSERT INTO pimpinan_pendamping (id, pimpinan_id, nama, jabatan, nip, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7)
	`, item.ID, item.PimpinanID, item.Nama, item.Jabatan, item.NIP, item.CreatedAt, item.UpdatedAt)
	return err
}

func (r *repository) DeletePendamping(ctx context.Context, id uuid.UUID) error {
	_, err := r.db.ExecContext(ctx, `DELETE FROM pimpinan_pendamping WHERE id = $1`, id)
	return err
}
