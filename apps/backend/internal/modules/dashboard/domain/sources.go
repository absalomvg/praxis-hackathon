package domain

import "errors"

// Ports: the dashboard owns no data. Charges and their history come from the payments module,
// customers from the clients module; internal/app adapts their public APIs to these ports.

// Charge is the dashboard's read of a charge.
type Charge struct {
	ID             string
	Version        int
	CustomerID     string
	CustomerName   string
	Concept        string
	AmountCents    int64
	PaidCents      int64
	DueDate        string
	Note           string
	Tags           []string
	Status         ChargeStatus
	CreatedAt      string
	UpdatedAt      string
	PaidAt         string
	PaymentMethod  PaymentMethod
	CancelledAt    string
	ReminderCount  int
	LastReminderAt string
	// EditableFields comes from the payments module, owner of the edit rules.
	EditableFields []ChargeField
}

// Customer is the dashboard's read of a stored client.
type Customer struct {
	ID       string
	Name     string
	Phone    string
	Email    string
	Archived bool
}

// ActivityEvent is one entry of a charge's history, as recorded by the payments module.
type ActivityEvent struct {
	ID            string
	Type          ActivityType
	OccurredAt    string
	ChargeID      string
	AmountCents   int64
	PaymentMethod PaymentMethod
}

// ActivityCursor marks where the next page of activity starts.
type ActivityCursor struct {
	OccurredAt string
	ID         string
}

// ChargesSource reads the business's charges and their history. Charges of another business
// read as missing.
type ChargesSource interface {
	Charges(contractorID string) ([]Charge, error)
	Charge(contractorID, chargeID string) (Charge, bool, error)
	Activity(contractorID string, after ActivityCursor, limit int) ([]ActivityEvent, error)
	History(contractorID, chargeID string) ([]ActivityEvent, bool, error)
}

// PlanInfo is the business's plan as onboarding reports it. Limit 0 means unlimited.
type PlanInfo struct {
	Name  Plan
	Limit int
}

// PlanSource reads the plan. found is false when the business does not exist.
type PlanSource interface {
	Plan(contractorID string) (PlanInfo, bool, error)
}

// CustomersSource reads the business's active customers, and any single customer.
type CustomersSource interface {
	ActiveCustomers(contractorID string) ([]Customer, error)
	Customer(contractorID, customerID string) (Customer, bool, error)
}

// ChargeCommands changes a charge through the payments module. Errors are the ones below,
// or field errors (422).
type ChargeCommands interface {
	Cancel(contractorID, chargeID string, version int) (Charge, error)
	PayManually(contractorID, chargeID string, version int, method PaymentMethod, paidAt string, amountCents *int64, note *string) (Charge, map[string]string, error)
	Edit(contractorID, chargeID string, version int, concept, dueDate *string, amountCents *int64, note *string, tags *[]string) (Charge, map[string]string, error)
}

// Errors of ChargeCommands, mapped to ErrorCode values by the presentation.
var (
	ErrChargeNotFound      = errors.New("charge not found")
	ErrCustomerNotFound    = errors.New("customer not found")
	ErrVersionConflict     = errors.New("charge changed")
	ErrFieldNotEditable    = errors.New("field not editable")
	ErrChargeNotPayable    = errors.New("charge not payable")
	ErrChargeNotCancelable = errors.New("charge not cancellable")
	ErrPaymentInProgress   = errors.New("payment in progress")
)
