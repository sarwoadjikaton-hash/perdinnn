package record

import (
	"context"
	"sort"

	"github.com/kemnaker/perjadin-backend/internal/models"
)

func (h *Handler) getGroupRecordsSorted(spdNumber string) []models.TravelRecord {
	records, err := h.svc.GetRecords(context.Background(), map[string]interface{}{"spd": spdNumber})
	if err != nil {
		return []models.TravelRecord{}
	}

	// [ANTI-OOM BYPASS]: Fetch full data for each record to recover stripped documentation images (Files/Base64)
	for i := range records {
		fullRec, err := h.svc.GetRecordByID(context.Background(), records[i].ID)
		if err == nil && fullRec != nil {
			records[i] = *fullRec
		}
	}

	// Staff yang mengajukan pertama kali (Creator / urutan sequence terkecil / waktu pengajuan terawal) adalah berkas #1.
	sort.Slice(records, func(i, j int) bool {
		if records[i].SequenceNumber > 0 && records[j].SequenceNumber > 0 && records[i].SequenceNumber != records[j].SequenceNumber {
			return records[i].SequenceNumber < records[j].SequenceNumber
		}
		isCreatorI := records[i].CreatorID != [16]byte{} && records[i].EmployeeID == records[i].CreatorID
		isCreatorJ := records[j].CreatorID != [16]byte{} && records[j].EmployeeID == records[j].CreatorID
		if isCreatorI != isCreatorJ {
			return isCreatorI
		}
		if !records[i].CreatedAt.Equal(records[j].CreatedAt) {
			return records[i].CreatedAt.Before(records[j].CreatedAt)
		}
		return records[i].ID.String() < records[j].ID.String()
	})

	return records
}
