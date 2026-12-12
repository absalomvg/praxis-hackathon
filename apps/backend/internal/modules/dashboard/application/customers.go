package application

import "contractors-platform/backend/internal/modules/dashboard/domain"

// Customers returns one page of "who owes me" over the business's active customers.
func (service *Service) Customers(contractorID string, query domain.CustomerQuery) (domain.CustomersPage, error) {
	customers, err := service.sources.Customers.ActiveCustomers(contractorID)
	if err != nil {
		return domain.CustomersPage{}, err
	}
	charges, err := service.sources.Charges.Charges(contractorID)
	if err != nil {
		return domain.CustomersPage{}, err
	}
	return domain.QueryCustomers(customers, charges, query, service.Today()), nil
}

// CustomerDetail is one customer with its balance, totals and a page of its charges.
type CustomerDetail struct {
	Row        domain.CustomerRow
	Totals     domain.CustomerTotals
	Charges    []domain.Charge
	NextOffset int
	HasNext    bool
}

// Customer returns the detail of any customer of the business (archived included), or
// domain.ErrCustomerNotFound.
func (service *Service) Customer(contractorID, customerID string, offset, limit int) (CustomerDetail, error) {
	customer, found, err := service.sources.Customers.Customer(contractorID, customerID)
	if err != nil {
		return CustomerDetail{}, err
	}
	if !found {
		return CustomerDetail{}, domain.ErrCustomerNotFound
	}
	all, err := service.sources.Charges.Charges(contractorID)
	if err != nil {
		return CustomerDetail{}, err
	}
	var charges []domain.Charge
	for _, charge := range all {
		if charge.CustomerID == customerID {
			charges = append(charges, charge)
		}
	}
	history := domain.NewestFirst(charges)
	detail := CustomerDetail{
		Row:    domain.NewCustomerRow(customer, charges, service.Today()),
		Totals: domain.NewCustomerTotals(charges),
	}
	detail.Charges, detail.NextOffset, detail.HasNext = domain.PageCharges(history, offset, limit)
	return detail, nil
}
