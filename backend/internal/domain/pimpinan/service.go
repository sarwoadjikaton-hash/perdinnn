package pimpinan

import (
	"context"
	"errors"
	"strings"

	"github.com/google/uuid"
)

type Service interface {
	GetAll(ctx context.Context) ([]Pimpinan, error)
	GetByID(ctx context.Context, id uuid.UUID) (*Pimpinan, error)
	Create(ctx context.Context, req *CreatePimpinanRequest) (*Pimpinan, error)
	Update(ctx context.Context, id uuid.UUID, req *UpdatePimpinanRequest) (*Pimpinan, error)
	Delete(ctx context.Context, id uuid.UUID) error
	AddPendamping(ctx context.Context, pimpinanID uuid.UUID, req *AddPendampingRequest) (*PendampingItem, error)
	DeletePendamping(ctx context.Context, id uuid.UUID) error
}

type service struct {
	repo Repository
}

func NewService(repo Repository) Service {
	return &service{repo: repo}
}

func (s *service) GetAll(ctx context.Context) ([]Pimpinan, error) {
	return s.repo.GetAll(ctx)
}

func (s *service) GetByID(ctx context.Context, id uuid.UUID) (*Pimpinan, error) {
	return s.repo.GetByID(ctx, id)
}

func (s *service) Create(ctx context.Context, req *CreatePimpinanRequest) (*Pimpinan, error) {
	if strings.TrimSpace(req.Nama) == "" {
		return nil, errors.New("nama pimpinan wajib diisi")
	}
	if strings.TrimSpace(req.Jabatan) == "" {
		return nil, errors.New("jabatan pimpinan wajib diisi")
	}

	p := &Pimpinan{
		Nama:              strings.TrimSpace(req.Nama),
		Jabatan:           strings.TrimSpace(req.Jabatan),
		Username:          strings.TrimSpace(req.Username),
		JabatanPendamping: strings.TrimSpace(req.JabatanPendamping),
	}
	if p.JabatanPendamping == "" {
		p.JabatanPendamping = "Pelaksana Biro Umum"
	}

	if err := s.repo.Create(ctx, p, req.Pendamping); err != nil {
		return nil, err
	}
	return p, nil
}

func (s *service) Update(ctx context.Context, id uuid.UUID, req *UpdatePimpinanRequest) (*Pimpinan, error) {
	p, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}

	if strings.TrimSpace(req.Nama) != "" {
		p.Nama = strings.TrimSpace(req.Nama)
	}
	if strings.TrimSpace(req.Jabatan) != "" {
		p.Jabatan = strings.TrimSpace(req.Jabatan)
	}
	if req.Username != "" {
		p.Username = strings.TrimSpace(req.Username)
	}
	if req.JabatanPendamping != "" {
		p.JabatanPendamping = strings.TrimSpace(req.JabatanPendamping)
	}

	if err := s.repo.Update(ctx, p, req.Pendamping); err != nil {
		return nil, err
	}
	return p, nil
}

func (s *service) Delete(ctx context.Context, id uuid.UUID) error {
	return s.repo.Delete(ctx, id)
}

func (s *service) AddPendamping(ctx context.Context, pimpinanID uuid.UUID, req *AddPendampingRequest) (*PendampingItem, error) {
	if strings.TrimSpace(req.Nama) == "" {
		return nil, errors.New("nama pendamping wajib diisi")
	}
	item := &PendampingItem{
		PimpinanID: pimpinanID,
		Nama:       strings.TrimSpace(req.Nama),
		Jabatan:    strings.TrimSpace(req.Jabatan),
		NIP:        strings.TrimSpace(req.NIP),
	}
	if item.Jabatan == "" {
		item.Jabatan = "Pelaksana Biro Umum"
	}
	if err := s.repo.AddPendamping(ctx, item); err != nil {
		return nil, err
	}
	return item, nil
}

func (s *service) DeletePendamping(ctx context.Context, id uuid.UUID) error {
	return s.repo.DeletePendamping(ctx, id)
}
