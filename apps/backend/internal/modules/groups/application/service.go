package application

import (
	"context"
	"log"
	"time"

	"contractors-platform/backend/internal/modules/groups/definitions"
	"contractors-platform/backend/internal/modules/groups/domain"
)

// Service guarda grupos y cobros programados, y al ejecutarlos pide los cobros a payments.
type Service struct {
	repository domain.Repository
	members    domain.Members
	charger    domain.Charger
	now        func() time.Time
	allowLinks bool
}

// NewService prepara el acto. now nil usa time.Now. allowLinks acepta canales de enlace de pago.
func NewService(repository domain.Repository, members domain.Members, charger domain.Charger, now func() time.Time, allowLinks bool) *Service {
	if now == nil {
		now = time.Now
	}
	return &Service{repository: repository, members: members, charger: charger, now: now, allowLinks: allowLinks}
}

// ListGroups devuelve los grupos del vendedor, del más reciente al más antiguo.
func (service *Service) ListGroups(vendorID string) ([]domain.GroupView, map[string]string, error) {
	if err := service.known(vendorID); err != nil {
		return nil, nil, err
	}
	groups, err := service.repository.ListGroups(vendorID)
	if err != nil {
		return nil, nil, err
	}
	views := make([]domain.GroupView, 0, len(groups))
	for _, group := range groups {
		views = append(views, domain.PresentGroup(group))
	}
	return views, nil, nil
}

// CreateGroup valida los clientes activos y guarda el grupo.
func (service *Service) CreateGroup(vendorID string, input domain.GroupInput) (domain.GroupView, map[string]string, error) {
	input, fields := domain.ValidateGroup(input)
	if len(fields) > 0 {
		return domain.GroupView{}, fields, nil
	}
	if _, fields, err := service.requireActive(vendorID, input.MemberIDs); err != nil || len(fields) > 0 {
		return domain.GroupView{}, fields, err
	}
	saved, err := service.repository.CreateGroup(domain.Group{
		VendorID: vendorID, Name: input.Name, Description: input.Description,
		DefaultConcept: input.DefaultConcept, UnitAmountCents: input.UnitAmountCents,
		MemberIDs: input.MemberIDs, DefaultFrequency: input.DefaultFrequency,
	})
	if err != nil {
		return domain.GroupView{}, nil, err
	}
	return domain.PresentGroup(saved), nil, nil
}

// UpdateGroup reemplaza el grupo y conserva la fecha de alta.
func (service *Service) UpdateGroup(vendorID, groupID string, input domain.GroupInput) (domain.GroupView, map[string]string, error) {
	input, fields := domain.ValidateGroup(input)
	if len(fields) > 0 {
		return domain.GroupView{}, fields, nil
	}
	current, found, err := service.repository.FindGroup(vendorID, groupID)
	if err != nil {
		return domain.GroupView{}, nil, err
	}
	if !found {
		return domain.GroupView{}, nil, domain.ErrGroupNotFound
	}
	if _, fields, err := service.requireActive(vendorID, input.MemberIDs); err != nil || len(fields) > 0 {
		return domain.GroupView{}, fields, err
	}
	current.Name = input.Name
	current.Description = input.Description
	current.DefaultConcept = input.DefaultConcept
	current.UnitAmountCents = input.UnitAmountCents
	current.MemberIDs = input.MemberIDs
	current.DefaultFrequency = input.DefaultFrequency
	saved, err := service.repository.UpdateGroup(current)
	if err != nil {
		return domain.GroupView{}, nil, err
	}
	return domain.PresentGroup(saved), nil, nil
}

// DeleteGroup borra el grupo y los cobros programados que lo apuntan.
func (service *Service) DeleteGroup(vendorID, groupID string) error {
	if err := service.known(vendorID); err != nil {
		return err
	}
	return service.repository.DeleteGroup(vendorID, groupID)
}

// ListSchedules devuelve los cobros programados con nombre y conteo derivados.
func (service *Service) ListSchedules(vendorID string) ([]domain.ScheduleView, error) {
	if err := service.known(vendorID); err != nil {
		return nil, err
	}
	schedules, err := service.repository.ListSchedules(vendorID)
	if err != nil {
		return nil, err
	}
	views := make([]domain.ScheduleView, 0, len(schedules))
	for _, schedule := range schedules {
		view, err := service.present(vendorID, schedule)
		if err != nil {
			return nil, err
		}
		views = append(views, view)
	}
	return views, nil
}

// CreateSchedule guarda la plantilla. El nombre del destino se resuelve al leer.
func (service *Service) CreateSchedule(vendorID string, input domain.ScheduleInput) (domain.ScheduleView, map[string]string, error) {
	input, fields := domain.ValidateSchedule(input, service.allowLinks)
	if len(fields) > 0 {
		return domain.ScheduleView{}, fields, nil
	}
	if fields, err := service.requireTarget(vendorID, input.TargetType, input.TargetID); err != nil || len(fields) > 0 {
		return domain.ScheduleView{}, fields, err
	}
	saved, err := service.repository.CreateSchedule(domain.Schedule{
		VendorID: vendorID, Title: input.Title, TargetType: input.TargetType, TargetID: input.TargetID,
		Concept: input.Concept, UnitAmountCents: input.UnitAmountCents, Frequency: input.Frequency,
		NextRunDate: input.NextRunDate, RunTime: input.RunTime, Channel: input.Channel, Active: true,
	})
	if err != nil {
		return domain.ScheduleView{}, nil, err
	}
	view, err := service.present(vendorID, saved)
	return view, nil, err
}

// UpdateSchedule replaces the template fields. Active and the last run stay as stored.
func (service *Service) UpdateSchedule(vendorID, scheduleID string, input domain.ScheduleInput) (domain.ScheduleView, map[string]string, error) {
	input, fields := domain.ValidateSchedule(input, service.allowLinks)
	if len(fields) > 0 {
		return domain.ScheduleView{}, fields, nil
	}
	if fields, err := service.requireTarget(vendorID, input.TargetType, input.TargetID); err != nil || len(fields) > 0 {
		return domain.ScheduleView{}, fields, err
	}
	existing, found, err := service.repository.FindSchedule(vendorID, scheduleID)
	if err != nil {
		return domain.ScheduleView{}, nil, err
	}
	if !found {
		return domain.ScheduleView{}, nil, domain.ErrScheduleNotFound
	}
	existing.Title = input.Title
	existing.TargetType = input.TargetType
	existing.TargetID = input.TargetID
	existing.Concept = input.Concept
	existing.UnitAmountCents = input.UnitAmountCents
	existing.Frequency = input.Frequency
	existing.NextRunDate = input.NextRunDate
	existing.RunTime = input.RunTime
	existing.Channel = input.Channel
	saved, err := service.repository.UpdateSchedule(existing)
	if err != nil {
		return domain.ScheduleView{}, nil, err
	}
	view, err := service.present(vendorID, saved)
	return view, nil, err
}

// Pause marca el cobro programado como inactivo.
func (service *Service) Pause(vendorID, scheduleID string) (domain.ScheduleView, error) {
	return service.setActive(vendorID, scheduleID, false)
}

// Resume vuelve a activar el cobro programado.
func (service *Service) Resume(vendorID, scheduleID string) (domain.ScheduleView, error) {
	return service.setActive(vendorID, scheduleID, true)
}

func (service *Service) setActive(vendorID, scheduleID string, active bool) (domain.ScheduleView, error) {
	schedule, found, err := service.repository.FindSchedule(vendorID, scheduleID)
	if err != nil {
		return domain.ScheduleView{}, err
	}
	if !found {
		return domain.ScheduleView{}, domain.ErrScheduleNotFound
	}
	schedule.Active = active
	saved, err := service.repository.UpdateSchedule(schedule)
	if err != nil {
		return domain.ScheduleView{}, err
	}
	return service.present(vendorID, saved)
}

// DeleteSchedule borra un cobro programado.
func (service *Service) DeleteSchedule(vendorID, scheduleID string) error {
	if err := service.known(vendorID); err != nil {
		return err
	}
	return service.repository.DeleteSchedule(vendorID, scheduleID)
}

// Run crea un cobro por cliente activo y avanza la próxima fecha. No envía el recordatorio.
func (service *Service) Run(ctx context.Context, vendorID, scheduleID string) (domain.ScheduleView, map[string]string, error) {
	schedule, found, err := service.repository.FindSchedule(vendorID, scheduleID)
	if err != nil {
		return domain.ScheduleView{}, nil, err
	}
	if !found {
		return domain.ScheduleView{}, nil, domain.ErrScheduleNotFound
	}
	if !schedule.Active {
		return domain.ScheduleView{}, nil, domain.ErrPaused
	}
	clientIDs, err := service.runTargets(vendorID, schedule)
	if err != nil {
		return domain.ScheduleView{}, nil, err
	}
	if len(clientIDs) == 0 {
		if schedule.TargetType == definitions.TargetClient {
			return domain.ScheduleView{}, nil, domain.ErrClientMissing
		}
		return domain.ScheduleView{}, nil, domain.ErrNoActiveMembers
	}
	due := service.today()
	method := domain.ChargeMethod(schedule.Channel)
	runDate := schedule.NextRunDate
	inFlight := false
	for _, clientID := range clientIDs {
		claim, err := service.repository.ClaimRun(schedule.ID, runDate, vendorID, clientID)
		if err != nil {
			return domain.ScheduleView{}, nil, err
		}
		if claim == domain.ClaimDone {
			continue
		}
		if claim == domain.ClaimInFlight {
			inFlight = true
			continue
		}
		chargeID, fields, err := service.charger.Create(ctx, domain.Charge{
			VendorID: vendorID, ClientID: clientID, Concept: schedule.Concept,
			AmountCents: schedule.UnitAmountCents, DueDate: due, Method: method,
		})
		if len(fields) > 0 || err != nil {
			if releaseErr := service.repository.ReleaseRun(schedule.ID, runDate, clientID); releaseErr != nil {
				log.Printf("groups: release claim %s/%s: %v", schedule.ID, clientID, releaseErr)
			}
			return domain.ScheduleView{}, fields, err
		}
		if chargeID == "" {
			if releaseErr := service.repository.ReleaseRun(schedule.ID, runDate, clientID); releaseErr != nil {
				log.Printf("groups: release claim %s/%s: %v", schedule.ID, clientID, releaseErr)
			}
			return domain.ScheduleView{}, nil, domain.ErrCollector
		}
		if err := service.repository.CompleteRun(schedule.ID, runDate, clientID, chargeID); err != nil {
			return domain.ScheduleView{}, nil, err
		}
	}
	if inFlight {
		view, err := service.present(vendorID, schedule)
		return view, nil, err
	}
	now := service.now().UTC().Format(time.RFC3339Nano)
	schedule.LastRunAt = now
	if schedule.Frequency == definitions.FrequencyOnce {
		schedule.Active = false
	} else {
		schedule.NextRunDate = domain.AdvanceDate(schedule.NextRunDate, schedule.Frequency)
	}
	saved, err := service.repository.UpdateSchedule(schedule)
	if err != nil {
		return domain.ScheduleView{}, nil, err
	}
	view, err := service.present(vendorID, saved)
	return view, nil, err
}

// Tick ejecuta las plantillas activas cuya fecha y hora ya llegaron en America/Mexico_City.
// Cada ejecución usa Run, así que un reintento no vuelve a cobrar a quien ya tiene cobro ese día.
func (service *Service) Tick(ctx context.Context) (int, int, error) {
	schedules, err := service.repository.ListActiveSchedules()
	if err != nil {
		return 0, 0, err
	}
	ran, failed := 0, 0
	now := service.now()
	for _, schedule := range schedules {
		if !scheduleDue(schedule, now) {
			continue
		}
		_, fields, err := service.Run(ctx, schedule.VendorID, schedule.ID)
		if err != nil || len(fields) > 0 {
			failed++
			log.Printf("groups: schedule %s did not run: %v", schedule.ID, err)
			continue
		}
		ran++
	}
	return ran, failed, nil
}

func scheduleDue(schedule domain.Schedule, now time.Time) bool {
	if !schedule.Active || schedule.NextRunDate == "" || schedule.RunTime == "" {
		return false
	}
	location, err := time.LoadLocation(definitions.Timezone)
	if err != nil {
		location = time.UTC
	}
	local := now.In(location)
	today := local.Format(definitions.DateLayout)
	clock := local.Format("15:04")
	if schedule.NextRunDate < today {
		return true
	}
	return schedule.NextRunDate == today && schedule.RunTime <= clock
}

// RemoveForVendor borra grupos y cobros programados. Es idempotente.
func (service *Service) RemoveForVendor(vendorID string) error {
	if vendorID == "" {
		return nil
	}
	return service.repository.RemoveForVendor(vendorID)
}

func (service *Service) known(vendorID string) error {
	_, _, err := service.members.Find(vendorID, "")
	return err
}

func (service *Service) requireActive(vendorID string, ids []string) ([]string, map[string]string, error) {
	active := make([]string, 0, len(ids))
	for _, id := range ids {
		member, found, err := service.members.Find(vendorID, id)
		if err != nil {
			return nil, nil, err
		}
		if !found || member.Archived {
			return nil, map[string]string{definitions.FieldMemberIDs: definitions.MessageMember}, nil
		}
		active = append(active, member.ID)
	}
	return active, nil, nil
}

func (service *Service) requireTarget(vendorID, targetType, targetID string) (map[string]string, error) {
	if targetType == definitions.TargetGroup {
		group, found, err := service.repository.FindGroup(vendorID, targetID)
		if err != nil {
			return nil, err
		}
		if !found || group.VendorID != vendorID {
			return map[string]string{definitions.FieldTargetID: definitions.MessageGroupMissing}, nil
		}
		return nil, nil
	}
	member, found, err := service.members.Find(vendorID, targetID)
	if err != nil {
		return nil, err
	}
	if !found || member.Archived {
		return map[string]string{definitions.FieldTargetID: definitions.MessageMember}, nil
	}
	return nil, nil
}

func (service *Service) runTargets(vendorID string, schedule domain.Schedule) ([]string, error) {
	if schedule.TargetType == definitions.TargetClient {
		member, found, err := service.members.Find(vendorID, schedule.TargetID)
		if err != nil || !found || member.Archived {
			return nil, err
		}
		return []string{member.ID}, nil
	}
	group, found, err := service.repository.FindGroup(vendorID, schedule.TargetID)
	if err != nil || !found {
		return nil, err
	}
	active := make([]string, 0, len(group.MemberIDs))
	for _, id := range group.MemberIDs {
		member, found, err := service.members.Find(vendorID, id)
		if err != nil {
			return nil, err
		}
		if found && !member.Archived {
			active = append(active, member.ID)
		}
	}
	return active, nil
}

func (service *Service) present(vendorID string, schedule domain.Schedule) (domain.ScheduleView, error) {
	name, count, err := service.targetFacts(vendorID, schedule.TargetType, schedule.TargetID)
	if err != nil {
		return domain.ScheduleView{}, err
	}
	return domain.PresentSchedule(schedule, name, count), nil
}

func (service *Service) targetFacts(vendorID, targetType, targetID string) (string, int, error) {
	if targetType == definitions.TargetGroup {
		group, found, err := service.repository.FindGroup(vendorID, targetID)
		if err != nil || !found {
			return "", 0, err
		}
		active := 0
		for _, id := range group.MemberIDs {
			member, found, err := service.members.Find(vendorID, id)
			if err != nil {
				return "", 0, err
			}
			if found && !member.Archived {
				active++
			}
		}
		return group.Name, active, nil
	}
	member, found, err := service.members.Find(vendorID, targetID)
	if err != nil || !found {
		return "", 0, err
	}
	if member.Archived {
		return member.Name, 0, nil
	}
	return member.Name, 1, nil
}

func (service *Service) today() string {
	location, err := time.LoadLocation(definitions.Timezone)
	if err != nil {
		location = time.FixedZone("CST", -6*3600)
	}
	return service.now().In(location).Format(definitions.DateLayout)
}
