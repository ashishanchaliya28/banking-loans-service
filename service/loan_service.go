package service

import (
	"context"
	"errors"
	"fmt"
	"math"
	"time"

	"github.com/banking-superapp/loans-service/model"
	"github.com/banking-superapp/loans-service/repository"
	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
)

var (
	ErrLoanNotFound = errors.New("loan not found")
	ErrUnauthorized = errors.New("unauthorized")
	ErrInvalidLoan  = errors.New("invalid loan state")
)

type LoanService interface {
	GetOffers(ctx context.Context, userID string) ([]model.LoanOffer, error)
	ApplyLoan(ctx context.Context, userID string, req *model.ApplyLoanRequest) (*model.Loan, error)
	UploadDocument(ctx context.Context, userID string, req *model.UploadDocumentRequest) (*model.LoanDocument, error)
	GetLoans(ctx context.Context, userID string) ([]model.Loan, error)
	GetLoan(ctx context.Context, userID, loanID string) (*model.Loan, error)
	GetEMISchedule(ctx context.Context, userID, loanID string) ([]model.EMISchedule, error)
	Foreclose(ctx context.Context, userID, loanID string) (*model.ForecloseResult, error)
}

type loanService struct {
	loanRepo  repository.LoanRepo
	offerRepo repository.LoanOfferRepo
	emiRepo   repository.EMIRepo
	docRepo   repository.DocumentRepo
}

func NewLoanService(lr repository.LoanRepo, or repository.LoanOfferRepo, er repository.EMIRepo, dr repository.DocumentRepo) LoanService {
	return &loanService{loanRepo: lr, offerRepo: or, emiRepo: er, docRepo: dr}
}

func (s *loanService) GetOffers(ctx context.Context, userID string) ([]model.LoanOffer, error) {
	oid, err := bson.ObjectIDFromHex(userID)
	if err != nil {
		return nil, ErrUnauthorized
	}

	offers, err := s.offerRepo.FindByUserID(ctx, oid)
	if err != nil {
		return nil, err
	}

	// Return pre-seeded offers or generate default ones
	if len(offers) == 0 {
		offers = []model.LoanOffer{
			{UserID: oid, LoanType: "personal", MaxAmount: 500000, InterestRate: 10.5, MaxTenorMonths: 60, ProcessingFee: 1.0, PreApproved: true, ValidUntil: time.Now().AddDate(0, 3, 0)},
			{UserID: oid, LoanType: "credit_card", MaxAmount: 100000, InterestRate: 36.0, MaxTenorMonths: 12, ProcessingFee: 0, PreApproved: true, ValidUntil: time.Now().AddDate(0, 3, 0)},
		}
	}

	return offers, nil
}

func (s *loanService) ApplyLoan(ctx context.Context, userID string, req *model.ApplyLoanRequest) (*model.Loan, error) {
	oid, err := bson.ObjectIDFromHex(userID)
	if err != nil {
		return nil, ErrUnauthorized
	}

	interestRate := 10.5 // Default; in production: fetch from offer

	emi := calculateEMI(req.Amount, interestRate, req.TenorMonths)
	now := time.Now()
	nextEMI := now.AddDate(0, 1, 0)

	loan := &model.Loan{
		UserID:          oid,
		LoanNumber:      generateLoanNumber(req.LoanType),
		LoanType:        req.LoanType,
		PrincipalAmount: req.Amount,
		InterestRate:    interestRate,
		TenorMonths:     req.TenorMonths,
		EMIAmount:       emi,
		Outstanding:     req.Amount,
		Status:          "active",
		DisbursedAt:     &now,
		NextEMIDate:     &nextEMI,
	}

	if err := s.loanRepo.Create(ctx, loan); err != nil {
		return nil, err
	}

	// Generate EMI schedule
	schedules := generateEMISchedule(loan.ID, req.Amount, interestRate, req.TenorMonths, now)
	_ = s.emiRepo.CreateMany(ctx, schedules)

	return loan, nil
}

func (s *loanService) UploadDocument(ctx context.Context, userID string, req *model.UploadDocumentRequest) (*model.LoanDocument, error) {
	lid, err := bson.ObjectIDFromHex(req.LoanID)
	if err != nil {
		return nil, ErrLoanNotFound
	}

	loan, err := s.loanRepo.FindByID(ctx, lid)
	if err != nil {
		if errors.Is(err, mongo.ErrNoDocuments) {
			return nil, ErrLoanNotFound
		}
		return nil, err
	}

	if loan.UserID.Hex() != userID {
		return nil, ErrUnauthorized
	}

	doc := &model.LoanDocument{
		LoanID:       lid,
		DocumentType: req.DocumentType,
		DocumentURL:  req.DocumentURL,
		Status:       "pending",
	}

	if err := s.docRepo.Create(ctx, doc); err != nil {
		return nil, err
	}
	return doc, nil
}

func (s *loanService) GetLoans(ctx context.Context, userID string) ([]model.Loan, error) {
	oid, err := bson.ObjectIDFromHex(userID)
	if err != nil {
		return nil, ErrUnauthorized
	}
	return s.loanRepo.FindByUserID(ctx, oid)
}

func (s *loanService) GetLoan(ctx context.Context, userID, loanID string) (*model.Loan, error) {
	lid, err := bson.ObjectIDFromHex(loanID)
	if err != nil {
		return nil, ErrLoanNotFound
	}
	loan, err := s.loanRepo.FindByID(ctx, lid)
	if err != nil {
		return nil, ErrLoanNotFound
	}
	if loan.UserID.Hex() != userID {
		return nil, ErrUnauthorized
	}
	return loan, nil
}

func (s *loanService) GetEMISchedule(ctx context.Context, userID, loanID string) ([]model.EMISchedule, error) {
	_, err := s.GetLoan(ctx, userID, loanID)
	if err != nil {
		return nil, err
	}
	lid, _ := bson.ObjectIDFromHex(loanID)
	return s.emiRepo.FindByLoanID(ctx, lid)
}

func (s *loanService) Foreclose(ctx context.Context, userID, loanID string) (*model.ForecloseResult, error) {
	loan, err := s.GetLoan(ctx, userID, loanID)
	if err != nil {
		return nil, err
	}
	if loan.Status != "active" {
		return nil, ErrInvalidLoan
	}

	foreclosureCharge := loan.Outstanding * 0.02 // 2% foreclosure charge
	totalPayable := loan.Outstanding + foreclosureCharge

	now := time.Now()
	lid, _ := bson.ObjectIDFromHex(loanID)
	_ = s.loanRepo.UpdateStatus(ctx, lid, "foreclosed", &now)
	_ = s.loanRepo.UpdateOutstanding(ctx, lid, 0)

	return &model.ForecloseResult{
		LoanID:            loanID,
		Outstanding:       loan.Outstanding,
		ForeclosureCharge: foreclosureCharge,
		TotalPayable:      totalPayable,
		Status:            "foreclosed",
	}, nil
}

func calculateEMI(principal, annualRate float64, months int) float64 {
	r := annualRate / (12 * 100)
	n := float64(months)
	emi := principal * r * math.Pow(1+r, n) / (math.Pow(1+r, n) - 1)
	return math.Round(emi*100) / 100
}

func generateEMISchedule(loanID bson.ObjectID, principal, annualRate float64, months int, startDate time.Time) []model.EMISchedule {
	emi := calculateEMI(principal, annualRate, months)
	monthlyRate := annualRate / (12 * 100)
	balance := principal
	schedules := make([]model.EMISchedule, months)

	for i := 0; i < months; i++ {
		interest := math.Round(balance*monthlyRate*100) / 100
		principalPaid := math.Round((emi-interest)*100) / 100
		balance = math.Round((balance-principalPaid)*100) / 100
		if balance < 0 {
			balance = 0
		}

		schedules[i] = model.EMISchedule{
			LoanID:    loanID,
			EMINumber: i + 1,
			DueDate:   startDate.AddDate(0, i+1, 0),
			Interest:  interest,
			Principal: principalPaid,
			EMIAmount: emi,
			Status:    "pending",
		}
	}
	return schedules
}

func generateLoanNumber(loanType string) string {
	prefix := "PL"
	switch loanType {
	case "home":
		prefix = "HL"
	case "auto":
		prefix = "AL"
	case "credit_card":
		prefix = "CC"
	}
	return fmt.Sprintf("%s%d", prefix, time.Now().UnixNano()%1000000000000)
}
