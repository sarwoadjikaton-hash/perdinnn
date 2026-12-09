package financereport

import "time"

type Filter struct {
	Month           int
	Year            int
	FinanceSourceID string
	Status          string
	Search          string
	UserID          string // Non-empty for staff/protokol/pimpinan scoping
}

type ExportOptions struct {
	Layout     string // "single" (Kolom 1-42) or "split" (Lampiran 1 + Lampiran 2)
	Satker     string
	KodeSatker string
}

type UpdateMetaRequest struct {
	SPMNumber          string  `json:"spmNumber"`
	SPMDate            string  `json:"spmDate"` // YYYY-MM-DD or ""
	DRPPNumber         string  `json:"drppNumber"`
	OriginCity         string  `json:"originCity"`
	TransportCarrier   string  `json:"transportCarrier"`
	HotelName          string  `json:"hotelName"`
	TicketGoNumber     string  `json:"ticketGoNumber"`
	TicketBackNumber   string  `json:"ticketBackNumber"`
	Hotel30Nights      int     `json:"hotel30Nights"`
	Hotel30BaseRate    float64 `json:"hotel30BaseRate"`
	RepresentationRate float64 `json:"representationRate"`
	RepresentationDays int     `json:"representationDays"`
	ReceivedAmount     float64 `json:"receivedAmount"`
	RefundDate         string  `json:"refundDate"` // YYYY-MM-DD or ""
	RefundAmount       float64 `json:"refundAmount"`

	// Optional cost fields so staff & finance can input full rincian biaya
	UpdateCosts        bool    `json:"updateCosts"`
	TaxiAmount         float64 `json:"taxiAmount"`
	TicketGoPrice      float64 `json:"ticketGoPrice"`
	TicketBackPrice    float64 `json:"ticketBackPrice"`
	HotelRate          float64 `json:"hotelRate"`
	HotelNights        int     `json:"hotelNights"`
	DailyAllowanceRate float64 `json:"dailyAllowanceRate"`
	OtherCostDesc      string  `json:"otherCostDesc"`
	OtherCostAmount    float64 `json:"otherCostAmount"`
}

type Row struct {
	RecordID           string     `json:"recordId"`
	SPDNumber          string     `json:"spd"`
	Status             string     `json:"status"`
	PaymentStatus      string     `json:"paymentStatus"`
	BudgetSource       string     `json:"budgetSource"`
	FinanceSourceID    string     `json:"financeSourceId"`
	FinanceSourceLabel string     `json:"financeSourceLabel"`

	// Lampiran 1: Kolom 1-18
	No               int        `json:"no"`
	SPMNumber        string     `json:"spmNumber"`
	SPMDate          *time.Time `json:"spmDate,omitempty"`
	SPMDateStr       string     `json:"spmDateStr"`
	DRPPNumber       string     `json:"drppNumber"`
	STNumber         string     `json:"stNumber"`
	STDate           *time.Time `json:"stDate,omitempty"`
	STDateStr        string     `json:"stDateStr"`
	TaskDescription  string     `json:"taskDescription"`
	EmployeeName     string     `json:"employeeName"`
	EmployeeNIP      string     `json:"employeeNip"`
	EmployeeGol      string     `json:"employeeGol"`
	EmployeePosition string     `json:"employeePosition"`
	OriginCity       string     `json:"originCity"`
	DestinationCity  string     `json:"destinationCity"`
	StartDate        time.Time  `json:"startDate"`
	EndDate          time.Time  `json:"endDate"`
	DurationDays     int        `json:"durationDays"`
	TransportCarrier string     `json:"transportCarrier"`
	HotelName        string     `json:"hotelName"`

	// Lampiran 2: Kolom 19-42
	TaxiAmount           float64    `json:"taxiAmount"`
	DepartureDate        time.Time  `json:"departureDate"`
	TicketGoPrice        float64    `json:"ticketGoPrice"`
	TicketGoNumber       string     `json:"ticketGoNumber"`
	ReturnDate           time.Time  `json:"returnDate"`
	TicketBackPrice      float64    `json:"ticketBackPrice"`
	TicketBackNumber     string     `json:"ticketBackNumber"`
	TransportTotal       float64    `json:"transportTotal"`
	HotelRate            float64    `json:"hotelRate"`
	HotelNights          int        `json:"hotelNights"`
	HotelTotal           float64    `json:"hotelTotal"`
	Hotel30Nights        int        `json:"hotel30Nights"`
	Hotel30BaseRate      float64    `json:"hotel30BaseRate"`
	Hotel30Total         float64    `json:"hotel30Total"`
	DailyAllowanceRate   float64    `json:"dailyAllowanceRate"`
	DailyAllowanceTotal  float64    `json:"dailyAllowanceTotal"`
	RepresentationRate   float64    `json:"representationRate"`
	RepresentationDays   int        `json:"representationDays"`
	RepresentationTotal  float64    `json:"representationTotal"`
	OtherCostDesc        string     `json:"otherCostDesc"`
	OtherCostAmount      float64    `json:"otherCostAmount"`
	TotalAccountedAmount float64    `json:"totalAccountedAmount"`
	ReceivedAmount       float64    `json:"receivedAmount"`
	RefundDate           *time.Time `json:"refundDate,omitempty"`
	RefundDateStr        string     `json:"refundDateStr"`
	RefundAmount         float64    `json:"refundAmount"`
}

type Summary struct {
	TotalRows             int     `json:"totalRows"`
	TotalTaxi             float64 `json:"totalTaxi"`
	TotalTicket           float64 `json:"totalTicket"`
	TotalHotel            float64 `json:"totalHotel"`
	TotalHotel30          float64 `json:"totalHotel30"`
	TotalDailyAllowance   float64 `json:"totalDailyAllowance"`
	TotalRepresentation   float64 `json:"totalRepresentation"`
	TotalOtherCost        float64 `json:"totalOtherCost"`
	TotalAccounted        float64 `json:"totalAccounted"`
	TotalReceived         float64 `json:"totalReceived"`
	TotalRefund           float64 `json:"totalRefund"`
	CompletedMetaCount    int     `json:"completedMetaCount"`
}

type ReportResponse struct {
	Rows           []Row   `json:"rows"`
	Summary        Summary `json:"summary"`
	AvailableYears []int   `json:"availableYears"`
}
