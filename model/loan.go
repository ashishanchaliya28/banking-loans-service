package model

import (
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"
)

type LoanOffer struct {
	ID              bson.ObjectID `bson:"_id,omitempty" json:"id"`
	UserID          bson.ObjectID `bson:"user_id" json:"user_id"`
	LoanType        string        `bson:"loan_type" json:"loan_type"` // personal | credit_card | home | auto
	MaxAmount       float64       `bson:"max_amount" json:"max_amount"`
	InterestRate    float64       `bson:"interest_rate" json:"interest_rate"`
	MaxTenorMonths  int           `bson:"max_tenor_months" json:"max_tenor_months"`
	ProcessingFee   float64       `bson:"processing_fee" json:"processing_fee"` // percentage
	PreApproved     bool          `bson:"pre_approved" json:"pre_approved"`
	ValidUntil      time.Time     `bson:"valid_until" json:"valid_until"`
	CreatedAt       time.Time     `bson:"created_at" json:"created_at"`
}

type Loan struct {
	ID             bson.ObjectID `bson:"_id,omitempty" json:"id"`
	UserID         bson.ObjectID `bson:"user_id" json:"user_id"`
	LoanNumber     string        `bson:"loan_number" json:"loan_number"`
	LoanType       string        `bson:"loan_type" json:"loan_type"`
	PrincipalAmount float64      `bson:"principal_amount" json:"principal_amount"`
	InterestRate   float64       `bson:"interest_rate" json:"interest_rate"`
	TenorMonths    int           `bson:"tenor_months" json:"tenor_months"`
	EMIAmount      float64       `bson:"emi_amount" json:"emi_amount"`
	Outstanding    float64       `bson:"outstanding" json:"outstanding"`
	Status         string        `bson:"status" json:"status"` // pending | active | closed | foreclosed
	DisbursedAt    *time.Time    `bson:"disbursed_at,omitempty" json:"disbursed_at,omitempty"`
	NextEMIDate    *time.Time    `bson:"next_emi_date,omitempty" json:"next_emi_date,omitempty"`
	ClosedAt       *time.Time    `bson:"closed_at,omitempty" json:"closed_at,omitempty"`
	CreatedAt      time.Time     `bson:"created_at" json:"created_at"`
	UpdatedAt      time.Time     `bson:"updated_at" json:"updated_at"`
}

type EMISchedule struct {
	ID          bson.ObjectID `bson:"_id,omitempty" json:"id"`
	LoanID      bson.ObjectID `bson:"loan_id" json:"loan_id"`
	EMINumber   int           `bson:"emi_number" json:"emi_number"`
	DueDate     time.Time     `bson:"due_date" json:"due_date"`
	Principal   float64       `bson:"principal" json:"principal"`
	Interest    float64       `bson:"interest" json:"interest"`
	EMIAmount   float64       `bson:"emi_amount" json:"emi_amount"`
	Status      string        `bson:"status" json:"status"` // pending | paid | overdue
	PaidAt      *time.Time    `bson:"paid_at,omitempty" json:"paid_at,omitempty"`
}

// Request types
type ApplyLoanRequest struct {
	LoanType    string  `json:"loan_type"`
	Amount      float64 `json:"amount"`
	TenorMonths int     `json:"tenor_months"`
	Purpose     string  `json:"purpose"`
}

type UploadDocumentRequest struct {
	LoanID       string `json:"loan_id"`
	DocumentType string `json:"document_type"`
	DocumentURL  string `json:"document_url"`
}

type LoanDocument struct {
	ID           bson.ObjectID `bson:"_id,omitempty" json:"id"`
	LoanID       bson.ObjectID `bson:"loan_id" json:"loan_id"`
	DocumentType string        `bson:"document_type" json:"document_type"`
	DocumentURL  string        `bson:"document_url" json:"document_url"`
	Status       string        `bson:"status" json:"status"` // pending | verified | rejected
	CreatedAt    time.Time     `bson:"created_at" json:"created_at"`
}

type ForecloseResult struct {
	LoanID            string  `json:"loan_id"`
	Outstanding       float64 `json:"outstanding"`
	ForeclosureCharge float64 `json:"foreclosure_charge"`
	TotalPayable      float64 `json:"total_payable"`
	Status            string  `json:"status"`
}
