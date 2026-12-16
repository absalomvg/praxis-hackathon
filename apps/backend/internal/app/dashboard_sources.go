package app

import (
	"context"
	"errors"
	"time"

	"contractors-platform/backend/internal/modules/clients"
	"contractors-platform/backend/internal/modules/dashboard"
	dashdomain "contractors-platform/backend/internal/modules/dashboard/domain"
	"contractors-platform/backend/internal/modules/onboarding"
	"contractors-platform/backend/internal/modules/payments"
)

// dashboardSources adapts the public APIs of onboarding, payments and clients to the
// dashboard's ports. Values are copied as they are: each module stays the owner of its data.
func dashboardSources(profiles onboarding.Reader, plans onboarding.Plans, ledger payments.Module, directory clients.Directory, now func() time.Time, paymentLinks bool) dashboard.Sources {
	return dashboard.Sources{
		Profiles:  linkProfiles{base: dashboard.NewOnboardingSource(profiles), enabled: paymentLinks},
		Plans:     dashboardPlans{plans: plans},
		Charges:   dashboardCharges{ledger: ledger.Ledger},
		Customers: dashboardCustomers{directory: directory},
		Commands:  dashboardCommands{commands: ledger.Commands},
		Now:       now,
	}
}

// linkProfiles copies whether card links are offered. Onboarding does not own that flag.
type linkProfiles struct {
	base    dashdomain.ProfileSource
	enabled bool
}

func (profiles linkProfiles) FindContractor(ctx context.Context, id string) (dashdomain.Contractor, error) {
	contractor, err := profiles.base.FindContractor(ctx, id)
	if err != nil {
		return contractor, err
	}
	contractor.PaymentLinks = profiles.enabled
	return contractor, nil
}

type dashboardPlans struct{ plans onboarding.Plans }

func (adapter dashboardPlans) Plan(contractorID string) (dashdomain.PlanInfo, bool, error) {
	plan, found := adapter.plans.Plan(contractorID)
	if !found {
		return dashdomain.PlanInfo{}, false, nil
	}
	return dashdomain.PlanInfo{Name: dashdomain.Plan(plan.Name), Limit: plan.ActiveClientLimit}, true, nil
}

type dashboardCharges struct{ ledger payments.Ledger }

func (adapter dashboardCharges) Charges(contractorID string) ([]dashdomain.Charge, error) {
	records, err := adapter.ledger.Charges(contractorID)
	if err != nil {
		return nil, err
	}
	charges := make([]dashdomain.Charge, 0, len(records))
	for _, record := range records {
		charges = append(charges, dashboardCharge(record))
	}
	return charges, nil
}

func (adapter dashboardCharges) Charge(contractorID, chargeID string) (dashdomain.Charge, bool, error) {
	record, found, err := adapter.ledger.Charge(contractorID, chargeID)
	return dashboardCharge(record), found, err
}

func (adapter dashboardCharges) Activity(contractorID string, after dashdomain.ActivityCursor, limit int) ([]dashdomain.ActivityEvent, error) {
	events, err := adapter.ledger.Activity(contractorID, payments.Cursor{At: after.OccurredAt, ID: after.ID}, limit)
	return dashboardEvents(events), err
}

func (adapter dashboardCharges) History(contractorID, chargeID string) ([]dashdomain.ActivityEvent, bool, error) {
	events, found, err := adapter.ledger.History(contractorID, chargeID)
	return dashboardEvents(events), found, err
}

func dashboardCharge(record payments.Charge) dashdomain.Charge {
	fields := make([]dashdomain.ChargeField, 0, len(record.EditableFields))
	for _, field := range record.EditableFields {
		fields = append(fields, dashdomain.ChargeField(field))
	}
	return dashdomain.Charge{
		ID: record.ID, Version: record.Version, CustomerID: record.ClientID, CustomerName: record.ClientName,
		Concept: record.Concept, AmountCents: record.AmountCents, PaidCents: record.PaidCents, DueDate: record.DueDate,
		Note: record.Note, Tags: record.Tags,
		Status: dashdomain.ChargeStatus(record.Status), CreatedAt: record.CreatedAt, UpdatedAt: record.UpdatedAt,
		PaidAt: record.PaidAt, PaymentMethod: dashdomain.PaymentMethod(record.PaidMethod), CancelledAt: record.CancelledAt,
		ReminderCount: record.ReminderCount, LastReminderAt: record.LastReminderAt, EditableFields: fields,
	}
}

// dashboardEvents copies payments events. Only a received payment carries a payment method:
// on creation the event's method is the Pey request type, not how the charge was paid.
func dashboardEvents(events []payments.Event) []dashdomain.ActivityEvent {
	copied := make([]dashdomain.ActivityEvent, 0, len(events))
	for _, event := range events {
		item := dashdomain.ActivityEvent{
			ID: event.ID, Type: dashdomain.ActivityType(event.Type), OccurredAt: event.At,
			ChargeID: event.ChargeID, AmountCents: event.AmountCents,
		}
		if item.Type == dashdomain.ActivityPaymentReceived {
			item.PaymentMethod = dashdomain.PaymentMethod(event.Method)
		}
		copied = append(copied, item)
	}
	return copied
}

type dashboardCustomers struct{ directory clients.Directory }

func (adapter dashboardCustomers) ActiveCustomers(contractorID string) ([]dashdomain.Customer, error) {
	records, err := adapter.directory.List(contractorID)
	if errors.Is(err, clients.ErrVendorNotFound) {
		return nil, dashdomain.ErrContractorNotFound
	}
	if err != nil {
		return nil, err
	}
	customers := make([]dashdomain.Customer, 0, len(records))
	for _, record := range records {
		customers = append(customers, dashboardCustomer(record))
	}
	return customers, nil
}

func (adapter dashboardCustomers) Customer(contractorID, customerID string) (dashdomain.Customer, bool, error) {
	record, found, err := adapter.directory.Find(contractorID, customerID)
	if errors.Is(err, clients.ErrVendorNotFound) {
		return dashdomain.Customer{}, false, dashdomain.ErrContractorNotFound
	}
	return dashboardCustomer(record), found, err
}

func dashboardCustomer(record clients.Record) dashdomain.Customer {
	return dashdomain.Customer{ID: record.ID, Name: record.Name, Phone: record.Phone, Email: record.Email, Archived: record.Archived}
}

type dashboardCommands struct{ commands payments.Commands }

func (adapter dashboardCommands) Cancel(contractorID, chargeID string, version int) (dashdomain.Charge, error) {
	record, err := adapter.commands.Cancel(contractorID, chargeID, version)
	return dashboardCharge(record), dashboardCommandError(err)
}

func (adapter dashboardCommands) PayManually(contractorID, chargeID string, version int, method dashdomain.PaymentMethod, paidAt string, amountCents *int64, note *string) (dashdomain.Charge, map[string]string, error) {
	record, fieldErrors, err := adapter.commands.PayManually(contractorID, chargeID, version, string(method), paidAt, amountCents, note)
	return dashboardCharge(record), fieldErrors, dashboardCommandError(err)
}

func (adapter dashboardCommands) Edit(contractorID, chargeID string, version int, concept, dueDate *string, amountCents *int64, note *string, tags *[]string) (dashdomain.Charge, map[string]string, error) {
	record, fieldErrors, err := adapter.commands.Edit(contractorID, chargeID, version, concept, dueDate, amountCents, note, tags)
	return dashboardCharge(record), fieldErrors, dashboardCommandError(err)
}

// dashboardCommandError translates the payments errors into the dashboard's.
func dashboardCommandError(err error) error {
	switch {
	case err == nil:
		return nil
	case errors.Is(err, payments.ErrChargeNotFound):
		return dashdomain.ErrChargeNotFound
	case errors.Is(err, payments.ErrVersionConflict):
		return dashdomain.ErrVersionConflict
	case errors.Is(err, payments.ErrNotEditable):
		return dashdomain.ErrFieldNotEditable
	case errors.Is(err, payments.ErrNotPayable):
		return dashdomain.ErrChargeNotPayable
	case errors.Is(err, payments.ErrNotCancellable):
		return dashdomain.ErrChargeNotCancelable
	case errors.Is(err, payments.ErrPaymentInProgress):
		return dashdomain.ErrPaymentInProgress
	default:
		return err
	}
}
