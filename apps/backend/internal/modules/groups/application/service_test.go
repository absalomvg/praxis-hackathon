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
	}, false)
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
		NextRunDate: "2026-12-15", Channel: definitions.ChannelCodiQR,
	})
	if err != nil || len(fields) > 0 {
		t.Fatalf("schedule: %v %v", err, fields)
	}
	ran, fields, err := service.Run(context.Background(), "vendor", schedule.ID)
	if err != nil || len(fields) > 0 {
		t.Fatalf("run: %v %v", err, fields)
	}
	if len(charger.charges) != 1 || charger.charges[0].ClientID != "ana" || charger.charges[0].Method != definitions.ChargeMethodQR {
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
	service := NewService(repository, members, &fakeCharger{}, time.Now, false)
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

func TestRunRetriesOnlyTheClientWithoutACharge(t *testing.T) {
	repository := infrastructure.NewMemoryRepository()
	members := &fakeMembers{people: map[string]domain.Member{
		"ana":  {ID: "ana", Name: "Ana"},
		"luis": {ID: "luis", Name: "Luis"},
	}}
	charger := &fakeCharger{failClient: "luis", failsLeft: 1}
	service := NewService(repository, members, charger, func() time.Time {
		return time.Date(2026, 12, 15, 16, 0, 0, 0, time.UTC)
	}, false)
	group, _, err := service.CreateGroup("vendor", domain.GroupInput{
		Name: "Mensuales", DefaultConcept: "Iguala", UnitAmountCents: 50000, MemberIDs: []string{"ana", "luis"},
	})
	if err != nil {
		t.Fatal(err)
	}
	schedule, _, err := service.CreateSchedule("vendor", domain.ScheduleInput{
		Title: "Mensual", TargetType: definitions.TargetGroup, TargetID: group.ID,
		Concept: "Iguala", UnitAmountCents: 50000, Frequency: definitions.FrequencyMonthly,
		NextRunDate: "2026-12-15", Channel: definitions.ChannelCodiPush,
	})
	if err != nil {
		t.Fatal(err)
	}
	if _, _, err = service.Run(context.Background(), "vendor", schedule.ID); !errors.Is(err, domain.ErrCollector) {
		t.Fatalf("first run err = %v", err)
	}
	if _, fields, err := service.CreateSchedule("vendor", domain.ScheduleInput{
		Title: "Enlace", TargetType: definitions.TargetClient, TargetID: "ana",
		Concept: "Iguala", UnitAmountCents: 100, Frequency: definitions.FrequencyOnce,
		NextRunDate: "2026-12-15", Channel: definitions.ChannelPaymentLink,
	}); len(fields) == 0 || err != nil {
		t.Fatalf("payment link should be rejected while links are off: %v %v", err, fields)
	}
	ran, _, err := service.Run(context.Background(), "vendor", schedule.ID)
	if err != nil {
		t.Fatal(err)
	}
	if len(charger.charges) != 2 || ran.NextRunDate != "2027-01-15" {
		t.Fatalf("retry charges=%+v schedule=%+v", charger.charges, ran)
	}
	seen := map[string]int{}
	for _, charge := range charger.charges {
		seen[charge.ClientID]++
	}
	if seen["ana"] != 1 || seen["luis"] != 1 {
		t.Fatalf("each client once: %+v", charger.charges)
	}
}

func TestUpdateScheduleKeepsActiveState(t *testing.T) {
	repository := infrastructure.NewMemoryRepository()
	members := &fakeMembers{people: map[string]domain.Member{"ana": {ID: "ana", Name: "Ana"}}}
	service := NewService(repository, members, &fakeCharger{}, nil, false)
	group, fields, err := service.CreateGroup("vendor", domain.GroupInput{
		Name: "Mensuales", DefaultConcept: "Iguala", UnitAmountCents: 50000, MemberIDs: []string{"ana"},
	})
	if err != nil || len(fields) > 0 {
		t.Fatalf("group: %v %v", err, fields)
	}
	created, fields, err := service.CreateSchedule("vendor", domain.ScheduleInput{
		Title: "Mensual", TargetType: definitions.TargetGroup, TargetID: group.ID,
		Concept: "Iguala", UnitAmountCents: 50000, Frequency: definitions.FrequencyMonthly,
		NextRunDate: "2026-12-15", RunTime: "09:00", Channel: definitions.ChannelCodiQR,
	})
	if err != nil || len(fields) > 0 {
		t.Fatalf("create: %v %v", err, fields)
	}
	updated, fields, err := service.UpdateSchedule("vendor", created.ID, domain.ScheduleInput{
		Title: "Mensual nueva", TargetType: definitions.TargetGroup, TargetID: group.ID,
		Concept: "Renta", UnitAmountCents: 80000, Frequency: definitions.FrequencyWeekly,
		NextRunDate: "2026-12-20", RunTime: "10:30", Channel: definitions.ChannelCodiPush,
	})
	if err != nil || len(fields) > 0 {
		t.Fatalf("update: %v %v", err, fields)
	}
	if updated.ID != created.ID || !updated.Active || updated.UnitAmountCents != 80000 || updated.Concept != "Renta" || updated.Frequency != definitions.FrequencyWeekly || updated.Channel != definitions.ChannelCodiPush || updated.NextRunDate != "2026-12-20" || updated.RunTime != "10:30" {
		t.Fatalf("updated: %+v", updated)
	}
	if _, _, err = service.UpdateSchedule("vendor", "missing", domain.ScheduleInput{
		Title: "Mensual", TargetType: definitions.TargetGroup, TargetID: group.ID,
		Concept: "Iguala", UnitAmountCents: 100, Frequency: definitions.FrequencyMonthly,
		NextRunDate: "2026-12-15", Channel: definitions.ChannelCodiQR,
	}); !errors.Is(err, domain.ErrScheduleNotFound) {
		t.Fatalf("missing: %v", err)
	}
}

func TestTickRunsADueScheduleOnce(t *testing.T) {
	repository := infrastructure.NewMemoryRepository()
	members := &fakeMembers{people: map[string]domain.Member{"ana": {ID: "ana", Name: "Ana"}}}
	charger := &fakeCharger{}
	location, err := time.LoadLocation(definitions.Timezone)
	if err != nil {
		t.Fatal(err)
	}
	service := NewService(repository, members, charger, func() time.Time {
		return time.Date(2026, 12, 15, 8, 59, 0, 0, location)
	}, false)
	group, _, err := service.CreateGroup("vendor", domain.GroupInput{
		Name: "Mensuales", DefaultConcept: "Iguala", UnitAmountCents: 100, MemberIDs: []string{"ana"},
	})
	if err != nil {
		t.Fatal(err)
	}
	if _, _, err = service.CreateSchedule("vendor", domain.ScheduleInput{
		Title: "Mensual", TargetType: definitions.TargetGroup, TargetID: group.ID,
		Concept: "Iguala", UnitAmountCents: 100, Frequency: definitions.FrequencyMonthly,
		NextRunDate: "2026-12-15", RunTime: "09:00", Channel: definitions.ChannelCodiPush,
	}); err != nil {
		t.Fatal(err)
	}
	ran, failed, err := service.Tick(context.Background())
	if err != nil || ran != 0 || failed != 0 || len(charger.charges) != 0 {
		t.Fatalf("before 09:00: ran=%d failed=%d charges=%d err=%v", ran, failed, len(charger.charges), err)
	}
	service.now = func() time.Time { return time.Date(2026, 12, 15, 9, 0, 0, 0, location) }
	ran, failed, err = service.Tick(context.Background())
	if err != nil || ran != 1 || failed != 0 || len(charger.charges) != 1 {
		t.Fatalf("at 09:00: ran=%d failed=%d charges=%d err=%v", ran, failed, len(charger.charges), err)
	}
	ran, failed, err = service.Tick(context.Background())
	if err != nil || ran != 0 || failed != 0 || len(charger.charges) != 1 {
		t.Fatalf("second tick: ran=%d failed=%d charges=%d err=%v", ran, failed, len(charger.charges), err)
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
	charges    []domain.Charge
	failClient string
	failsLeft  int
}

func (charger *fakeCharger) Create(_ context.Context, charge domain.Charge) (string, map[string]string, error) {
	if charger.failsLeft > 0 && charge.ClientID == charger.failClient {
		charger.failsLeft--
		return "", nil, domain.ErrCollector
	}
	charger.charges = append(charger.charges, charge)
	return "pay-" + charge.ClientID, nil, nil
}
