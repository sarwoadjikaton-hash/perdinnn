package financereport

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/redis/go-redis/v9"
)

type Repository struct {
	db          *sql.DB
	redisClient *redis.Client
}

func NewRepository(db *sql.DB) *Repository {
	return &Repository{db: db}
}

func (r *Repository) SetRedisClient(rdb *redis.Client) {
	r.redisClient = rdb
}

func (r *Repository) EnsureTable(ctx context.Context) error {
	_, err := r.db.ExecContext(ctx, `
		CREATE TABLE IF NOT EXISTS travel_finance_report_meta (
			travel_record_id UUID PRIMARY KEY REFERENCES travel_records(id) ON DELETE CASCADE,
			spm_number VARCHAR(100) NOT NULL DEFAULT '',
			spm_date DATE NULL,
			drpp_number VARCHAR(100) NOT NULL DEFAULT '',
			origin_city VARCHAR(120) NOT NULL DEFAULT 'Jakarta',
			transport_carrier VARCHAR(255) NOT NULL DEFAULT '',
			hotel_name VARCHAR(255) NOT NULL DEFAULT '',
			ticket_go_number VARCHAR(120) NOT NULL DEFAULT '',
			ticket_back_number VARCHAR(120) NOT NULL DEFAULT '',
			hotel_30_nights INT NOT NULL DEFAULT 0,
			hotel_30_base_rate DOUBLE PRECISION NOT NULL DEFAULT 0,
			representation_rate DOUBLE PRECISION NOT NULL DEFAULT 0,
			representation_days INT NOT NULL DEFAULT 0,
			received_amount DOUBLE PRECISION NOT NULL DEFAULT 0,
			refund_date DATE NULL,
			refund_amount DOUBLE PRECISION NOT NULL DEFAULT 0,
			updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
		)
	`)
	return err
}

func extractRomanGol(golongan string) string {
	g := strings.TrimSpace(golongan)
	if g == "" || g == "-" {
		return "-"
	}
	if idx := strings.Index(g, "/"); idx > 0 {
		return strings.TrimSpace(g[:idx])
	}
	return g
}

func (r *Repository) ListReport(ctx context.Context, filter Filter) (*ReportResponse, error) {
	if err := r.EnsureTable(ctx); err != nil {
		return nil, fmt.Errorf("ensure finance report meta table: %w", err)
	}

	args := []interface{}{}
	where := []string{"tr.deleted_at IS NULL"}
	argIdx := 1

	if filter.Year > 0 {
		where = append(where, fmt.Sprintf("EXTRACT(YEAR FROM tr.start_date) = $%d", argIdx))
		args = append(args, filter.Year)
		argIdx++
	}
	if filter.Month > 0 && filter.Month <= 12 {
		where = append(where, fmt.Sprintf("EXTRACT(MONTH FROM tr.start_date) = $%d", argIdx))
		args = append(args, filter.Month)
		argIdx++
	}
	if strings.TrimSpace(filter.FinanceSourceID) != "" {
		where = append(where, fmt.Sprintf("tr.finance_source_id::text = $%d", argIdx))
		args = append(args, strings.TrimSpace(filter.FinanceSourceID))
		argIdx++
	}
	if strings.TrimSpace(filter.Status) != "" && strings.ToLower(filter.Status) != "all" {
		where = append(where, fmt.Sprintf("tr.status = $%d", argIdx))
		args = append(args, strings.TrimSpace(filter.Status))
		argIdx++
	}
	if strings.TrimSpace(filter.UserID) != "" {
		where = append(where, fmt.Sprintf("(tr.employee_id::text = $%d OR tr.creator_id::text = $%d)", argIdx, argIdx))
		args = append(args, strings.TrimSpace(filter.UserID))
		argIdx++
	}
	if strings.TrimSpace(filter.Search) != "" {
		like := "%" + strings.ToLower(strings.TrimSpace(filter.Search)) + "%"
		where = append(where, fmt.Sprintf(`(
			LOWER(COALESCE(tr.spd_number, '')) LIKE $%d OR
			LOWER(COALESCE(tr.surat_tugas_number, '')) LIKE $%d OR
			LOWER(COALESCE(tr.purpose, '')) LIKE $%d OR
			LOWER(COALESCE(tr.agenda, '')) LIKE $%d OR
			LOWER(COALESCE(tr.location, '')) LIKE $%d OR
			LOWER(COALESCE(tr.province, '')) LIKE $%d OR
			LOWER(COALESCE(u.name, '')) LIKE $%d OR
			LOWER(COALESCE(u.nip, '')) LIKE $%d OR
			LOWER(COALESCE(m.spm_number, '')) LIKE $%d OR
			LOWER(COALESCE(m.drpp_number, '')) LIKE $%d
		)`, argIdx, argIdx, argIdx, argIdx, argIdx, argIdx, argIdx, argIdx, argIdx, argIdx))
		args = append(args, like)
		argIdx++
	}

	query := fmt.Sprintf(`
		SELECT
			tr.id::text,
			COALESCE(tr.spd_number, ''),
			COALESCE(tr.status, ''),
			COALESCE(tr.payment_status, ''),
			COALESCE(tr.budget_source, ''),
			COALESCE(tr.finance_source_id::text, ''),
			COALESCE(NULLIF(TRIM(CONCAT(fs.code, ' - ', fs.name)), '-'), ''),
			COALESCE(tr.surat_tugas_number, ''),
			tr.surat_tugas_date,
			COALESCE(tr.purpose, ''),
			COALESCE(tr.stakeholder, ''),
			COALESCE(tr.agenda, ''),
			COALESCE(tr.location, ''),
			COALESCE(tr.province, ''),
			tr.start_date,
			tr.end_date,
			COALESCE(u.name, ''),
			COALESCE(u.nip, ''),
			COALESCE(u.golongan, ''),
			COALESCE(u.jabatan, ''),
			COALESCE(tc.transport_mode, ''),
			COALESCE(tc.transport_amount, 0),
			COALESCE(tc.local_transport, 0),
			COALESCE(tc.regional_transport, 0),
			COALESCE(tc.ticket_go, 0),
			COALESCE(tc.ticket_back, 0),
			COALESCE(tc.hotel_rate, 0),
			COALESCE(tc.hotel_days, 0),
			COALESCE(tc.daily_allowance_rate, 0),
			COALESCE(tc.daily_allowance_days, 0),
			COALESCE(tc.other_cost, 0),
			COALESCE(tc.other_cost_desc, ''),
			tc.details,
			tc.additional_costs,
			COALESCE(m.spm_number, ''),
			m.spm_date,
			COALESCE(m.drpp_number, ''),
			COALESCE(NULLIF(m.origin_city, ''), 'Jakarta'),
			COALESCE(m.transport_carrier, ''),
			COALESCE(m.hotel_name, ''),
			COALESCE(m.ticket_go_number, ''),
			COALESCE(m.ticket_back_number, ''),
			COALESCE(m.hotel_30_nights, 0),
			COALESCE(m.hotel_30_base_rate, 0),
			COALESCE(m.representation_rate, 0),
			COALESCE(m.representation_days, 0),
			COALESCE(m.received_amount, 0),
			m.refund_date,
			COALESCE(m.refund_amount, 0)
		FROM travel_records tr
		LEFT JOIN users u ON u.id = tr.employee_id
		LEFT JOIN travel_costs tc ON tc.travel_record_id = tr.id
		LEFT JOIN travel_finance_report_meta m ON m.travel_record_id = tr.id
		LEFT JOIN finance_sources fs ON fs.id = tr.finance_source_id
		WHERE %s
		ORDER BY tr.start_date ASC, tr.sequence_number ASC, tr.created_at ASC
	`, strings.Join(where, " AND "))

	rows, err := r.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("query finance report rows: %w", err)
	}
	defer rows.Close()

	result := make([]Row, 0)
	summary := Summary{}
	idx := 0

	for rows.Next() {
		var (
			recID, spd, status, paymentStatus, budgetSource, finSrcID, finSrcLabel string
			stNum, purpose, stakeholder, agenda, loc, prov                         string
			stDate, startDateNull, endDateNull                                     sql.NullTime
			empName, empNIP, empGol, empPos                                        string
			transportMode                                                          string
			transportAmt, localTr, regionalTr, ticketGo, ticketBack                float64
			hotelRate, dailyRate, otherCost                                        float64
			hotelDays, dailyDays                                                   int
			otherDesc                                                              string
			detailsRaw, addCostsRaw                                                []byte
			spmNum, drppNum, originCity, carrier, hotelName                        string
			spmDate, refundDate                                                    sql.NullTime
			ticketGoNum, ticketBackNum                                             string
			hotel30Nights, repDays                                                 int
			hotel30Base, repRate, receivedAmt, refundAmt                           float64
		)

		if err := rows.Scan(
			&recID, &spd, &status, &paymentStatus, &budgetSource, &finSrcID, &finSrcLabel,
			&stNum, &stDate, &purpose, &stakeholder, &agenda, &loc, &prov,
			&startDateNull, &endDateNull,
			&empName, &empNIP, &empGol, &empPos,
			&transportMode, &transportAmt, &localTr, &regionalTr, &ticketGo, &ticketBack,
			&hotelRate, &hotelDays, &dailyRate, &dailyDays, &otherCost, &otherDesc,
			&detailsRaw, &addCostsRaw,
			&spmNum, &spmDate, &drppNum, &originCity, &carrier, &hotelName,
			&ticketGoNum, &ticketBackNum,
			&hotel30Nights, &hotel30Base, &repRate, &repDays,
			&receivedAmt, &refundDate, &refundAmt,
		); err != nil {
			return nil, fmt.Errorf("scan finance report row: %w", err)
		}

		// Parse rich tc.details when flat summary columns are not populated
		type costDetailJSON struct {
			TransportMode         string  `json:"transportMode"`
			RegionalTransportType string  `json:"regionalTransportType"`
			TicketGo              float64 `json:"ticketGo"`
			TicketBack            float64 `json:"ticketBack"`
			HotelDays             int     `json:"hotelDays"`
			HotelRate             float64 `json:"hotelRate"`
			TransportAmount       float64 `json:"transportAmount"`
			LocalTransportAmount  float64 `json:"localTransportAmount"`
			DailyAllowanceRate    float64 `json:"dailyAllowanceRate"`
			DailyAllowanceDays    int     `json:"dailyAllowanceDays"`
			AdditionalCosts       []struct {
				Name       string  `json:"name"`
				Category   string  `json:"category"`
				Amount     float64 `json:"amount"`
				TicketGo   float64 `json:"ticketGo"`
				TicketBack float64 `json:"ticketBack"`
				HotelDays  int     `json:"hotelDays"`
				HotelRate  float64 `json:"hotelRate"`
			} `json:"additionalCosts"`
		}
		var details []costDetailJSON
		if len(detailsRaw) > 0 {
			_ = json.Unmarshal(detailsRaw, &details)
		}
		if len(details) > 0 {
			var detTicketGo, detTicketBack, detHotelTotal, detTaxi, detOther float64
			var detHotelDays int
			var detCarrier string
			for _, d := range details {
				if detCarrier == "" && strings.TrimSpace(d.TransportMode) != "" {
					detCarrier = strings.TrimSpace(d.TransportMode)
				}
				detHotelDays += d.HotelDays
				detHotelTotal += float64(d.HotelDays) * d.HotelRate
				isCarMode := d.TransportMode == "Mobil"
				if !isCarMode {
					detTicketGo += d.TicketGo
					detTicketBack += d.TicketBack
				}
				isRegAtCost := d.RegionalTransportType == "at_cost" || d.RegionalTransportType == "add_cost"
				detTaxi += d.LocalTransportAmount
				if !isRegAtCost {
					detTaxi += d.TransportAmount
				}
				for _, ac := range d.AdditionalCosts {
					switch ac.Name {
					case "Extend Penginapan":
						detHotelDays += ac.HotelDays
						detHotelTotal += float64(ac.HotelDays) * ac.HotelRate
					case "Extend Tiket":
						if !isCarMode {
							if ac.TicketGo > 0 || ac.TicketBack > 0 {
								detTicketGo += ac.TicketGo
								detTicketBack += ac.TicketBack
							} else {
								detTicketGo += ac.Amount
							}
						}
					default:
						if ac.Category == "mobil" {
							if isCarMode {
								detTaxi += ac.Amount
							}
						} else if isRegAtCost {
							detTaxi += ac.Amount
						} else {
							detOther += ac.Amount
						}
					}
				}
			}
			if transportMode == "" && detCarrier != "" {
				transportMode = detCarrier
			}
			if ticketGo == 0 && ticketBack == 0 && (detTicketGo > 0 || detTicketBack > 0) {
				ticketGo = detTicketGo
				ticketBack = detTicketBack
			}
			if hotelDays == 0 && hotelRate == 0 && detHotelTotal > 0 {
				if detHotelDays > 0 {
					hotelDays = detHotelDays
					hotelRate = math.Round(detHotelTotal / float64(detHotelDays))
				}
			}
			if localTr+regionalTr+transportAmt == 0 && detTaxi > 0 {
				localTr = detTaxi
			}
			if otherCost == 0 && detOther > 0 {
				otherCost = detOther
			}
		}
		if otherCost == 0 && len(addCostsRaw) > 0 {
			var addCosts []struct {
				Amount     float64 `json:"amount"`
				TicketGo   float64 `json:"ticketGo"`
				TicketBack float64 `json:"ticketBack"`
				HotelDays  int     `json:"hotelDays"`
				HotelRate  float64 `json:"hotelRate"`
			}
			if errAdd := json.Unmarshal(addCostsRaw, &addCosts); errAdd == nil {
				for _, ac := range addCosts {
					otherCost += ac.Amount + ac.TicketGo + ac.TicketBack + (float64(ac.HotelDays) * ac.HotelRate)
				}
			}
		}

		idx++

		var startDate, endDate time.Time
		if startDateNull.Valid {
			startDate = startDateNull.Time
		}
		if endDateNull.Valid {
			endDate = endDateNull.Time
		}

		// Calculate duration days (inclusive)
		days := 1
		if !startDate.IsZero() && !endDate.IsZero() {
			days = int(endDate.Sub(startDate).Hours()/24) + 1
			if days < 1 {
				days = 1
			}
		}
		if dailyDays > 0 {
			days = dailyDays
		}

		// Task description
		taskDesc := strings.TrimSpace(agenda)
		if taskDesc == "" {
			if stakeholder != "" {
				taskDesc = strings.TrimSpace(purpose + " " + stakeholder)
			} else {
				taskDesc = strings.TrimSpace(purpose)
			}
		}

		// Destination
		dest := strings.TrimSpace(loc)
		if dest == "" {
			dest = strings.TrimSpace(prov)
		}

		// Carrier fallback
		finalCarrier := strings.TrimSpace(carrier)
		if finalCarrier == "" {
			finalCarrier = strings.TrimSpace(transportMode)
		}

		// Taxi (PP): sum of local + regional + transport_amount
		taxiPP := localTr + regionalTr + transportAmt
		ticketSum := ticketGo + ticketBack
		transportTotal := ticketSum
		if transportTotal == 0 {
			transportTotal = taxiPP
		}

		hotelTotal := hotelRate * float64(hotelDays)
		hotel30Total := math.Round(float64(hotel30Nights) * hotel30Base * 0.30)
		dailyTotal := dailyRate * float64(days)

		effectiveRepDays := repDays
		if effectiveRepDays == 0 && repRate > 0 {
			effectiveRepDays = days
		}
		repTotal := repRate * float64(effectiveRepDays)

		// Total Dana yang Dipertanggungjawabkan (matches exact Kemnaker document logic)
		totalAccounted := hotelTotal + hotel30Total + dailyTotal + repTotal + otherCost
		if ticketSum > 0 {
			totalAccounted += taxiPP + ticketSum
		} else {
			totalAccounted += transportTotal
		}

		row := Row{
			RecordID:             recID,
			SPDNumber:            spd,
			Status:               status,
			PaymentStatus:        paymentStatus,
			BudgetSource:         budgetSource,
			FinanceSourceID:      finSrcID,
			FinanceSourceLabel:   finSrcLabel,
			No:                   idx,
			SPMNumber:            spmNum,
			DRPPNumber:           drppNum,
			STNumber:             stNum,
			TaskDescription:      taskDesc,
			EmployeeName:         empName,
			EmployeeNIP:          empNIP,
			EmployeeGol:          extractRomanGol(empGol),
			EmployeePosition:     empPos,
			OriginCity:           originCity,
			DestinationCity:      dest,
			StartDate:            startDate,
			EndDate:              endDate,
			DurationDays:         days,
			TransportCarrier:     finalCarrier,
			HotelName:            hotelName,
			TaxiAmount:           taxiPP,
			DepartureDate:        startDate,
			TicketGoPrice:        ticketGo,
			TicketGoNumber:       ticketGoNum,
			ReturnDate:           endDate,
			TicketBackPrice:      ticketBack,
			TicketBackNumber:     ticketBackNum,
			TransportTotal:       transportTotal,
			HotelRate:            hotelRate,
			HotelNights:          hotelDays,
			HotelTotal:           hotelTotal,
			Hotel30Nights:        hotel30Nights,
			Hotel30BaseRate:      hotel30Base,
			Hotel30Total:         hotel30Total,
			DailyAllowanceRate:   dailyRate,
			DailyAllowanceTotal:  dailyTotal,
			RepresentationRate:   repRate,
			RepresentationDays:   effectiveRepDays,
			RepresentationTotal:  repTotal,
			OtherCostDesc:        otherDesc,
			OtherCostAmount:      otherCost,
			TotalAccountedAmount: totalAccounted,
			ReceivedAmount:       receivedAmt,
			RefundAmount:         refundAmt,
		}

		if spmDate.Valid {
			t := spmDate.Time
			row.SPMDate = &t
			row.SPMDateStr = t.Format("2006-01-02")
		}
		if stDate.Valid {
			t := stDate.Time
			row.STDate = &t
			row.STDateStr = t.Format("2006-01-02")
		}
		if refundDate.Valid {
			t := refundDate.Time
			row.RefundDate = &t
			row.RefundDateStr = t.Format("2006-01-02")
		}

		if strings.TrimSpace(spmNum) != "" || strings.TrimSpace(drppNum) != "" || strings.TrimSpace(hotelName) != "" || strings.TrimSpace(ticketGoNum) != "" {
			summary.CompletedMetaCount++
		}
		summary.TotalRows++
		summary.TotalTaxi += taxiPP
		summary.TotalTicket += ticketSum
		summary.TotalHotel += hotelTotal
		summary.TotalHotel30 += hotel30Total
		summary.TotalDailyAllowance += dailyTotal
		summary.TotalRepresentation += repTotal
		summary.TotalOtherCost += otherCost
		summary.TotalAccounted += totalAccounted
		summary.TotalReceived += receivedAmt
		summary.TotalRefund += refundAmt

		result = append(result, row)
	}

	// Fetch available years
	years := []int{}
	yRows, err := r.db.QueryContext(ctx, `
		SELECT DISTINCT EXTRACT(YEAR FROM start_date)::int AS y
		FROM travel_records
		WHERE deleted_at IS NULL
		ORDER BY y DESC
	`)
	if err == nil {
		defer yRows.Close()
		for yRows.Next() {
			var y int
			if scanErr := yRows.Scan(&y); scanErr == nil && y > 0 {
				years = append(years, y)
			}
		}
	}
	if len(years) == 0 {
		years = append(years, time.Now().Year())
	}

	return &ReportResponse{
		Rows:           result,
		Summary:        summary,
		AvailableYears: years,
	}, nil
}

func (r *Repository) CheckRecordAccess(ctx context.Context, recordID, userID string) (bool, error) {
	var allowed bool
	err := r.db.QueryRowContext(ctx, `
		SELECT EXISTS(
			SELECT 1
			FROM travel_records
			WHERE id::text = $1
			  AND deleted_at IS NULL
			  AND (employee_id::text = $2 OR creator_id::text = $2)
		)
	`, recordID, userID).Scan(&allowed)
	return allowed, err
}

func (r *Repository) UpsertMeta(ctx context.Context, recordID string, req UpdateMetaRequest) error {
	if err := r.EnsureTable(ctx); err != nil {
		return fmt.Errorf("ensure finance report meta table: %w", err)
	}

	var spmDate interface{}
	if strings.TrimSpace(req.SPMDate) != "" {
		t, err := time.Parse("2006-01-02", strings.TrimSpace(req.SPMDate))
		if err != nil {
			return fmt.Errorf("format tanggal SPM tidak valid (gunakan YYYY-MM-DD)")
		}
		spmDate = t
	}

	var refundDate interface{}
	if strings.TrimSpace(req.RefundDate) != "" {
		t, err := time.Parse("2006-01-02", strings.TrimSpace(req.RefundDate))
		if err != nil {
			return fmt.Errorf("format tanggal setor pengembalian tidak valid (gunakan YYYY-MM-DD)")
		}
		refundDate = t
	}

	origin := strings.TrimSpace(req.OriginCity)
	if origin == "" {
		origin = "Jakarta"
	}

	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("begin tx: %w", err)
	}
	defer func() { _ = tx.Rollback() }()

	_, err = tx.ExecContext(ctx, `
		INSERT INTO travel_finance_report_meta (
			travel_record_id,
			spm_number,
			spm_date,
			drpp_number,
			origin_city,
			transport_carrier,
			hotel_name,
			ticket_go_number,
			ticket_back_number,
			hotel_30_nights,
			hotel_30_base_rate,
			representation_rate,
			representation_days,
			received_amount,
			refund_date,
			refund_amount,
			updated_at
		) VALUES (
			$1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14, $15, $16, NOW()
		)
		ON CONFLICT (travel_record_id) DO UPDATE SET
			spm_number = EXCLUDED.spm_number,
			spm_date = EXCLUDED.spm_date,
			drpp_number = EXCLUDED.drpp_number,
			origin_city = EXCLUDED.origin_city,
			transport_carrier = EXCLUDED.transport_carrier,
			hotel_name = EXCLUDED.hotel_name,
			ticket_go_number = EXCLUDED.ticket_go_number,
			ticket_back_number = EXCLUDED.ticket_back_number,
			hotel_30_nights = EXCLUDED.hotel_30_nights,
			hotel_30_base_rate = EXCLUDED.hotel_30_base_rate,
			representation_rate = EXCLUDED.representation_rate,
			representation_days = EXCLUDED.representation_days,
			received_amount = EXCLUDED.received_amount,
			refund_date = EXCLUDED.refund_date,
			refund_amount = EXCLUDED.refund_amount,
			updated_at = NOW()
	`,
		recordID,
		strings.TrimSpace(req.SPMNumber),
		spmDate,
		strings.TrimSpace(req.DRPPNumber),
		origin,
		strings.TrimSpace(req.TransportCarrier),
		strings.TrimSpace(req.HotelName),
		strings.TrimSpace(req.TicketGoNumber),
		strings.TrimSpace(req.TicketBackNumber),
		req.Hotel30Nights,
		req.Hotel30BaseRate,
		req.RepresentationRate,
		req.RepresentationDays,
		req.ReceivedAmount,
		refundDate,
		req.RefundAmount,
	)
	if err != nil {
		return fmt.Errorf("upsert finance report meta: %w", err)
	}

	if req.UpdateCosts {
		var startNull, endNull sql.NullTime
		var existingDailyDays sql.NullInt32
		_ = tx.QueryRowContext(ctx, `
			SELECT tr.start_date, tr.end_date, tc.daily_allowance_days
			FROM travel_records tr
			LEFT JOIN travel_costs tc ON tc.travel_record_id = tr.id
			WHERE tr.id::text = $1
		`, recordID).Scan(&startNull, &endNull, &existingDailyDays)

		days := 1
		if startNull.Valid && endNull.Valid {
			days = int(endNull.Time.Sub(startNull.Time).Hours()/24) + 1
			if days < 1 {
				days = 1
			}
		}
		if existingDailyDays.Valid && existingDailyDays.Int32 > 0 {
			days = int(existingDailyDays.Int32)
		}

		_, err = tx.ExecContext(ctx, `
			INSERT INTO travel_costs (
				travel_record_id,
				ticket_go,
				ticket_back,
				daily_allowance_days,
				daily_allowance_rate,
				hotel_days,
				hotel_rate,
				local_transport,
				regional_transport,
				transport_mode,
				transport_amount,
				other_cost,
				other_cost_desc
			) VALUES (
				$1, $2, $3, $4, $5, $6, $7, $8, 0, $9, 0, $10, $11
			)
			ON CONFLICT (travel_record_id) DO UPDATE SET
				ticket_go = EXCLUDED.ticket_go,
				ticket_back = EXCLUDED.ticket_back,
				daily_allowance_days = COALESCE(NULLIF(travel_costs.daily_allowance_days, 0), EXCLUDED.daily_allowance_days),
				daily_allowance_rate = EXCLUDED.daily_allowance_rate,
				hotel_days = EXCLUDED.hotel_days,
				hotel_rate = EXCLUDED.hotel_rate,
				local_transport = EXCLUDED.local_transport,
				regional_transport = 0,
				transport_amount = 0,
				transport_mode = CASE WHEN EXCLUDED.transport_mode <> '' THEN EXCLUDED.transport_mode ELSE travel_costs.transport_mode END,
				other_cost = EXCLUDED.other_cost,
				other_cost_desc = EXCLUDED.other_cost_desc
		`,
			recordID,
			req.TicketGoPrice,
			req.TicketBackPrice,
			days,
			req.DailyAllowanceRate,
			req.HotelNights,
			req.HotelRate,
			req.TaxiAmount,
			strings.TrimSpace(req.TransportCarrier),
			req.OtherCostAmount,
			strings.TrimSpace(req.OtherCostDesc),
		)
		if err != nil {
			return fmt.Errorf("upsert travel costs: %w", err)
		}

		// Sync total_cost on travel_records
		ticketSum := req.TicketGoPrice + req.TicketBackPrice
		hotelTotal := req.HotelRate * float64(req.HotelNights)
		hotel30Total := math.Round(float64(req.Hotel30Nights) * req.Hotel30BaseRate * 0.30)
		dailyTotal := req.DailyAllowanceRate * float64(days)
		repDays := req.RepresentationDays
		if repDays == 0 && req.RepresentationRate > 0 {
			repDays = days
		}
		repTotal := req.RepresentationRate * float64(repDays)
		grandTotal := hotelTotal + hotel30Total + dailyTotal + repTotal + req.OtherCostAmount
		if ticketSum > 0 {
			grandTotal += req.TaxiAmount + ticketSum
		} else {
			grandTotal += req.TaxiAmount
		}

		_, err = tx.ExecContext(ctx, `
			UPDATE travel_records SET total_cost = $1, updated_at = NOW() WHERE id::text = $2
		`, grandTotal, recordID)
		if err != nil {
			return fmt.Errorf("update travel_records total_cost: %w", err)
		}

		// Sinkronkan realisasi finance_usages untuk SPD terkait agar tidak drift dari total_cost
		var spdNumber string
		var budgetType sql.NullString
		var finSrcUUID uuid.NullUUID
		_ = tx.QueryRowContext(ctx, `
			SELECT COALESCE(spd_number, ''), budget_source, finance_source_id
			FROM travel_records
			WHERE id::text = $1 AND deleted_at IS NULL
		`, recordID).Scan(&spdNumber, &budgetType, &finSrcUUID)

		if spdNumber != "" && budgetType.Valid && finSrcUUID.Valid && (budgetType.String == "GUP" || budgetType.String == "LS") {
			var approvedTotal int64
			if err := tx.QueryRowContext(ctx, `
				SELECT COALESCE(ROUND(SUM(total_cost)), 0)::BIGINT
				FROM travel_records
				WHERE spd_number = $1 AND deleted_at IS NULL AND status = 'Approved'
			`, spdNumber).Scan(&approvedTotal); err != nil {
				return fmt.Errorf("recalc SPD total for finance usage: %w", err)
			}
			if approvedTotal <= 0 {
				if _, err := tx.ExecContext(ctx, `DELETE FROM finance_usages WHERE spd_number = $1`, spdNumber); err != nil {
					return fmt.Errorf("delete empty finance usage: %w", err)
				}
			} else {
				var isActive bool
				errLock := tx.QueryRowContext(ctx, `SELECT is_active FROM finance_sources WHERE id = $1 FOR UPDATE`, finSrcUUID.UUID).Scan(&isActive)
				if errors.Is(errLock, sql.ErrNoRows) {
					return fmt.Errorf("sumber dana tidak ditemukan")
				}
				if errLock != nil {
					return fmt.Errorf("lock sumber dana: %w", errLock)
				}
				if !isActive {
					return fmt.Errorf("sumber dana yang dipilih sudah nonaktif")
				}
				var allocated int64
				if err := tx.QueryRowContext(ctx, `
					SELECT COALESCE(SUM(amount), 0)::BIGINT FROM finance_allocations
					WHERE finance_source_id = $1 AND allocation_type = $2
				`, finSrcUUID.UUID, budgetType.String).Scan(&allocated); err != nil {
					return fmt.Errorf("calc allocation: %w", err)
				}
				var usedOther int64
				if err := tx.QueryRowContext(ctx, `
					SELECT COALESCE(SUM(amount), 0)::BIGINT FROM finance_usages
					WHERE finance_source_id = $1 AND budget_type = $2 AND spd_number <> $3
				`, finSrcUUID.UUID, budgetType.String, spdNumber).Scan(&usedOther); err != nil {
					return fmt.Errorf("calc usage: %w", err)
				}
				available := allocated - usedOther
				if approvedTotal > available {
					return fmt.Errorf("saldo %s tidak mencukupi: kebutuhan Rp%d, saldo tersedia Rp%d", budgetType.String, approvedTotal, available)
				}
				if _, err := tx.ExecContext(ctx, `
					INSERT INTO finance_usages (spd_number, finance_source_id, budget_type, amount)
					VALUES ($1, $2, $3, $4)
					ON CONFLICT (spd_number) DO UPDATE SET
						finance_source_id = EXCLUDED.finance_source_id,
						budget_type = EXCLUDED.budget_type,
						amount = EXCLUDED.amount,
						updated_at = CURRENT_TIMESTAMP
				`, spdNumber, finSrcUUID.UUID, budgetType.String, approvedTotal); err != nil {
					return fmt.Errorf("sync finance usage from meta: %w", err)
				}
			}
		}
	}

	if err := tx.Commit(); err != nil {
		return fmt.Errorf("commit finance report meta: %w", err)
	}

	if req.UpdateCosts && r.redisClient != nil {
		r.invalidateRecordCache(ctx, recordID)
	}
	return nil
}

func (r *Repository) invalidateRecordCache(ctx context.Context, recordID string) {
	if r.redisClient == nil {
		return
	}
	keys := []string{
		"records:all",
		"records:status:Draft",
		"records:status:Submitted",
		"records:status:Approved",
		"dashboard:summary",
		"dashboard:summary:global",
		fmt.Sprintf("records:id:%s", recordID),
	}
	for _, pat := range []string{"records:all*", "records:spd:*", "records:paginated:*", "dashboard:summary:user:*"} {
		iter := r.redisClient.Scan(ctx, 0, pat, 0).Iterator()
		for iter.Next(ctx) {
			keys = append(keys, iter.Val())
		}
	}
	r.redisClient.Del(ctx, keys...)
}
