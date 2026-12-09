package pimpinan

import (
	"time"

	"github.com/google/uuid"
)

type PendampingItem struct {
	ID         uuid.UUID `json:"id"`
	PimpinanID uuid.UUID `json:"pimpinanId"`
	Nama       string    `json:"nama"`
	Jabatan    string    `json:"jabatan"`
	NIP        string    `json:"nip"`
	CreatedAt  time.Time `json:"createdAt"`
	UpdatedAt  time.Time `json:"updatedAt"`
}

type Pimpinan struct {
	ID                uuid.UUID        `json:"id"`
	Nama              string           `json:"nama"`
	Jabatan           string           `json:"jabatan"`
	Username          string           `json:"username"`
	JabatanPendamping string           `json:"jabatanPendamping"`
	PendampingList    []PendampingItem `json:"pendampingList"`
	PendampingNames   []string         `json:"pendampingNames"`
	CreatedAt         time.Time        `json:"createdAt"`
	UpdatedAt         time.Time        `json:"updatedAt"`
}

type CreatePimpinanRequest struct {
	Nama              string   `json:"nama"`
	Jabatan           string   `json:"jabatan"`
	Username          string   `json:"username"`
	JabatanPendamping string   `json:"jabatanPendamping"`
	Pendamping        []string `json:"pendamping"`
}

type UpdatePimpinanRequest struct {
	Nama              string   `json:"nama"`
	Jabatan           string   `json:"jabatan"`
	Username          string   `json:"username"`
	JabatanPendamping string   `json:"jabatanPendamping"`
	Pendamping        []string `json:"pendamping"`
}

type AddPendampingRequest struct {
	Nama    string `json:"nama"`
	Jabatan string `json:"jabatan"`
	NIP     string `json:"nip"`
}
