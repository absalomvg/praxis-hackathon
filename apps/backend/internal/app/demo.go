package app

import (
	"context"

	"contractors-platform/backend/internal/modules/accounts/application"
	accdefinitions "contractors-platform/backend/internal/modules/accounts/definitions"
	accdomain "contractors-platform/backend/internal/modules/accounts/domain"
	"contractors-platform/backend/internal/modules/clients"
	"contractors-platform/backend/internal/modules/groups"
	"contractors-platform/backend/internal/modules/onboarding"
)

func demoContractorInput() onboarding.Input {
	taxRegime := "RESICO"
	return onboarding.Input{
		Name:       "Ana García López",
		Profession: "Electricista",
		Client: onboarding.Client{
			Name:  "Carlos Mendoza",
			Phone: "5512345678",
			Email: "carlos@empresa.mx",
		},
		TaxRegime:        &taxRegime,
		BusinessName:     "Servicios Eléctricos García",
		BusinessActivity: "Electricidad y plomería",
		RFC:              "GALA900101AB1",
		CLABE:            "002180000000000012",
	}
}

func seedDemo(ctx context.Context, demo *application.Demo, seedContractor func(onboarding.Input) (string, error)) error {
	return demo.EnsureDemoAccount(ctx, func() (string, error) {
		return seedContractor(demoContractorInput())
	})
}

// seedDemoGroups guarda los grupos de la demo en el servidor. Si ya existen, no los duplica.
func seedDemoGroups(policy accdomain.Policy, accounts accdomain.Repository, directory clients.Directory, automation groups.Module) error {
	if !policy.DemoAccount || accounts == nil {
		return nil
	}
	account, found, err := accounts.FindByEmail(accdefinitions.DemoEmail)
	if err != nil || !found || account.ContractorID == nil || *account.ContractorID == "" {
		return err
	}
	client, found, err := directory.First(*account.ContractorID)
	if err != nil || !found {
		return err
	}
	return automation.SeedDemo(*account.ContractorID, client.ID, client.Name)
}
