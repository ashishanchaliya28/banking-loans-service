package repository

import (
	"context"
	"time"

	"github.com/banking-superapp/loans-service/model"
	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
)

type LoanRepo interface {
	Create(ctx context.Context, l *model.Loan) error
	FindByID(ctx context.Context, id bson.ObjectID) (*model.Loan, error)
	FindByUserID(ctx context.Context, userID bson.ObjectID) ([]model.Loan, error)
	UpdateStatus(ctx context.Context, id bson.ObjectID, status string, closedAt *time.Time) error
	UpdateOutstanding(ctx context.Context, id bson.ObjectID, outstanding float64) error
}

type LoanOfferRepo interface {
	Create(ctx context.Context, o *model.LoanOffer) error
	FindByUserID(ctx context.Context, userID bson.ObjectID) ([]model.LoanOffer, error)
}

type EMIRepo interface {
	CreateMany(ctx context.Context, schedules []model.EMISchedule) error
	FindByLoanID(ctx context.Context, loanID bson.ObjectID) ([]model.EMISchedule, error)
}

type DocumentRepo interface {
	Create(ctx context.Context, d *model.LoanDocument) error
}

type loanRepo struct{ col *mongo.Collection }
type offerRepo struct{ col *mongo.Collection }
type emiRepo struct{ col *mongo.Collection }
type docRepo struct{ col *mongo.Collection }

func NewLoanRepo(db *mongo.Database) LoanRepo    { return &loanRepo{col: db.Collection("loans")} }
func NewOfferRepo(db *mongo.Database) LoanOfferRepo { return &offerRepo{col: db.Collection("loan_offers")} }
func NewEMIRepo(db *mongo.Database) EMIRepo      { return &emiRepo{col: db.Collection("emi_schedule")} }
func NewDocRepo(db *mongo.Database) DocumentRepo  { return &docRepo{col: db.Collection("loan_documents")} }

func (r *loanRepo) Create(ctx context.Context, l *model.Loan) error {
	l.CreatedAt = time.Now()
	l.UpdatedAt = time.Now()
	_, err := r.col.InsertOne(ctx, l)
	return err
}

func (r *loanRepo) FindByID(ctx context.Context, id bson.ObjectID) (*model.Loan, error) {
	var l model.Loan
	err := r.col.FindOne(ctx, bson.M{"_id": id}).Decode(&l)
	if err != nil {
		return nil, err
	}
	return &l, nil
}

func (r *loanRepo) FindByUserID(ctx context.Context, userID bson.ObjectID) ([]model.Loan, error) {
	cursor, err := r.col.Find(ctx, bson.M{"user_id": userID})
	if err != nil {
		return nil, err
	}
	defer cursor.Close(ctx)
	var loans []model.Loan
	cursor.All(ctx, &loans)
	return loans, nil
}

func (r *loanRepo) UpdateStatus(ctx context.Context, id bson.ObjectID, status string, closedAt *time.Time) error {
	update := bson.M{"status": status, "updated_at": time.Now()}
	if closedAt != nil {
		update["closed_at"] = closedAt
	}
	_, err := r.col.UpdateOne(ctx, bson.M{"_id": id}, bson.M{"$set": update})
	return err
}

func (r *loanRepo) UpdateOutstanding(ctx context.Context, id bson.ObjectID, outstanding float64) error {
	_, err := r.col.UpdateOne(ctx, bson.M{"_id": id}, bson.M{"$set": bson.M{
		"outstanding": outstanding,
		"updated_at":  time.Now(),
	}})
	return err
}

func (r *offerRepo) Create(ctx context.Context, o *model.LoanOffer) error {
	o.CreatedAt = time.Now()
	_, err := r.col.InsertOne(ctx, o)
	return err
}

func (r *offerRepo) FindByUserID(ctx context.Context, userID bson.ObjectID) ([]model.LoanOffer, error) {
	cursor, err := r.col.Find(ctx, bson.M{"user_id": userID})
	if err != nil {
		return nil, err
	}
	defer cursor.Close(ctx)
	var offers []model.LoanOffer
	cursor.All(ctx, &offers)
	return offers, nil
}

func (r *emiRepo) CreateMany(ctx context.Context, schedules []model.EMISchedule) error {
	docs := make([]interface{}, len(schedules))
	for i := range schedules {
		docs[i] = schedules[i]
	}
	_, err := r.col.InsertMany(ctx, docs)
	return err
}

func (r *emiRepo) FindByLoanID(ctx context.Context, loanID bson.ObjectID) ([]model.EMISchedule, error) {
	cursor, err := r.col.Find(ctx, bson.M{"loan_id": loanID})
	if err != nil {
		return nil, err
	}
	defer cursor.Close(ctx)
	var schedules []model.EMISchedule
	cursor.All(ctx, &schedules)
	return schedules, nil
}

func (r *docRepo) Create(ctx context.Context, d *model.LoanDocument) error {
	d.CreatedAt = time.Now()
	_, err := r.col.InsertOne(ctx, d)
	return err
}
