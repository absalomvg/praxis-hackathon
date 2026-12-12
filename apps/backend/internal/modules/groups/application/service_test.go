package application

import (
	"context"
	"errors"
	"testing"
	"time"

	"contractors-platform/backend/internal/modules/groups/definitions"
	"contractors-platform/backend/internal/modules/groups/domain"
	"contractors-platform/backend/internal/modules/groups/infrastructure"
)

func TestRunCreatesOneChargePerActiveMemberAndAdvances(t *testing.T) {
	repository := infrastructure.NewMemoryRepository()
	members := &fakeMembers{people: map[string]domain.Member{
		"ana":  {ID: "ana", Name: "Ana"},
		"beto": {ID: "beto", Name: "Beto", Archived: true},
	}}
	charger := &fakeCharger{}
	service := NewService(repository, members, charger, func() time.Time {
		return time.Date(2026, 12, 12, 18, 0, 0, 0, time.UTC)
	})
	group, fields, err := service.CreateGroup("vendor", domain.GroupInput{
		Name: "Mensuales", DefaultConcept: "Iguala", UnitAmountCents: 50000, MemberIDs: []string{"ana"},
	})
	if err != nil || len(fields) > 0 {
		t.Fatalf("group: %v %v", err, fields)
	}
	if _, fields, err = service.CreateGroup("vendor", domain.GroupInput{
		Name: "Mixto", DefaultConcept: "Iguala", UnitAmountCents: 100, MemberIDs: []string{"beto"},
	}); len(fields) == 0 || err != nil {
		t.Fatalf("archived member should be rejected: %v %v", err, fields)
	}
	schedule, fields, err := service.CreateSchedule("vendor", domain.ScheduleInput{
		Title: "Mensual", TargetType: definitions.TargetGroup, TargetID: group.ID,
		Concept: "Iguala", UnitAmountCents: 50000, Frequency: definitions.FrequencyMonthly,
		NextRunDate: "2026-12-15", Channel: definitions.ChannelLinkWhatsApp,
	})
	if err != nil || len(fields) > 0 {
		t.Fatalf("schedule: %v %v", err, fields)
	}
	ran, fields, err := service.Run(context.Background(), "vendor", schedule.ID)
	if err != nil || len(fields) > 0 {
		t.Fatalf("run: %v %v", err, fields)
	}
	if len(charger.charges) != 1 || charger.charges[0].ClientID != "ana" || charger.charges[0].Method != definitions.ChargeMethodLink {
		t.Fatalf("charges: %+v", charger.charges)
	}
	if ran.NextRunDate != "2027-01-15" || ran.LastRunAt == "" || !ran.Active {
		t.Fatalf("advanced schedule: %+v", ran)
	}
	if err := service.DeleteGroup("vendor", group.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := service.ListSchedules("vendor"); err != nil {
		t.Fatal(err)
	}
	schedules, err := repository.ListSchedules("vendor")
	if err != nil || len(schedules) != 0 {
		t.Fatalf("schedules should leave with the group: %v %+v", err, schedules)
	}
}

func TestRunRejectsAGroupWithNoActiveMembers(t *testing.T) {
	repository := infrastructure.NewMemoryRepository()
	members := &fakeMembers{people: map[string]domain.Member{"ana": {ID: "ana", Name: "Ana"}}}
	service := NewService(repository, members, &fakeCharger{}, time.Now)
	group, _, err := service.CreateGroup("vendor", domain.GroupInput{
		Name: "Mensuales", DefaultConcept: "Iguala", UnitAmountCents: 50000, MemberIDs: []string{"ana"},
	})
	if err != nil {
		t.Fatal(err)
	}
	members.people["ana"] = domain.Member{ID: "ana", Name: "Ana", Archived: true}
	schedule, _, err := service.CreateSchedule("vendor", domain.ScheduleInput{
		Title: "Mensual", TargetType: definitions.TargetGroup, TargetID: group.ID,
		Concept: "Iguala", UnitAmountCents: 50000, Frequency: definitions.FrequencyWeekly,
		NextRunDate: "2026-12-15", Channel: definitions.ChannelCodiPush,
	})
	if err != nil {
		t.Fatal(err)
	}
	_, _, err = service.Run(context.Background(), "vendor", schedule.ID)
	if !errors.Is(err, domain.ErrNoActiveMembers) {
		t.Fatalf("err = %v", err)
	}
}

type fakeMembers struct {
	people map[string]domain.Member
}

func (members *fakeMembers) Find(vendorID, clientID string) (domain.Member, bool, error) {
	if vendorID != "vendor" {
		return domain.Member{}, false, domain.ErrVendorNotFound
	}
	person, found := members.people[clientID]
	return person, found, nil
}

type fakeCharger struct {
	charges []domain.Charge
}

func (charger *fakeCharger) Create(_ context.Context, charge domain.Charge) (string, map[string]string, error) {
	charger.charges = append(charger.charges, charge)
	return "pay", nil, nil
}
