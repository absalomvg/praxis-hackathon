package infrastructure

import (
	"sort"
	"sync"
	"time"

	"contractors-platform/backend/internal/modules/groups/definitions"
	"contractors-platform/backend/internal/modules/groups/domain"
)

// MemoryRepository guarda grupos y cobros programados mientras el proceso vive.
type runKey struct {
	scheduleID string
	runDate    string
	clientID   string
}

type scheduleRun struct {
	vendorID string
	chargeID string
}

type MemoryRepository struct {
	mutex     sync.Mutex
	groups    map[string]domain.Group
	schedules map[string]domain.Schedule
	runs      map[runKey]scheduleRun
}

// NewMemoryRepository crea el almacén vacío.
func NewMemoryRepository() *MemoryRepository {
	return &MemoryRepository{
		groups:    map[string]domain.Group{},
		schedules: map[string]domain.Schedule{},
		runs:      map[runKey]scheduleRun{},
	}
}

func (repository *MemoryRepository) ListGroups(vendorID string) ([]domain.Group, error) {
	repository.mutex.Lock()
	defer repository.mutex.Unlock()
	return sortGroups(groupsOf(repository.groups, vendorID)), nil
}

func (repository *MemoryRepository) FindGroup(vendorID, groupID string) (domain.Group, bool, error) {
	repository.mutex.Lock()
	defer repository.mutex.Unlock()
	group, found := repository.groups[groupID]
	if !found || group.VendorID != vendorID {
		return domain.Group{}, false, nil
	}
	return cloneGroup(group), true, nil
}

func (repository *MemoryRepository) CreateGroup(group domain.Group) (domain.Group, error) {
	repository.mutex.Lock()
	defer repository.mutex.Unlock()
	var err error
	group.ID, err = newID()
	if err != nil {
		return domain.Group{}, err
	}
	now := time.Now().UTC().Format(time.RFC3339Nano)
	group.CreatedAt = now
	group.UpdatedAt = now
	group.MemberIDs = append([]string(nil), group.MemberIDs...)
	repository.groups[group.ID] = group
	return cloneGroup(group), nil
}

func (repository *MemoryRepository) UpdateGroup(group domain.Group) (domain.Group, error) {
	repository.mutex.Lock()
	defer repository.mutex.Unlock()
	current, found := repository.groups[group.ID]
	if !found || current.VendorID != group.VendorID {
		return domain.Group{}, domain.ErrGroupNotFound
	}
	group.CreatedAt = current.CreatedAt
	group.UpdatedAt = time.Now().UTC().Format(time.RFC3339Nano)
	group.MemberIDs = append([]string(nil), group.MemberIDs...)
	repository.groups[group.ID] = group
	return cloneGroup(group), nil
}

func (repository *MemoryRepository) DeleteGroup(vendorID, groupID string) error {
	repository.mutex.Lock()
	defer repository.mutex.Unlock()
	group, found := repository.groups[groupID]
	if !found || group.VendorID != vendorID {
		return domain.ErrGroupNotFound
	}
	delete(repository.groups, groupID)
	for id, schedule := range repository.schedules {
		if schedule.VendorID == vendorID && schedule.TargetType == definitions.TargetGroup && schedule.TargetID == groupID {
			delete(repository.schedules, id)
		}
	}
	return nil
}

func (repository *MemoryRepository) ListSchedules(vendorID string) ([]domain.Schedule, error) {
	repository.mutex.Lock()
	defer repository.mutex.Unlock()
	return sortSchedules(schedulesOf(repository.schedules, vendorID)), nil
}

func (repository *MemoryRepository) FindSchedule(vendorID, scheduleID string) (domain.Schedule, bool, error) {
	repository.mutex.Lock()
	defer repository.mutex.Unlock()
	schedule, found := repository.schedules[scheduleID]
	if !found || schedule.VendorID != vendorID {
		return domain.Schedule{}, false, nil
	}
	return schedule, true, nil
}

func (repository *MemoryRepository) CreateSchedule(schedule domain.Schedule) (domain.Schedule, error) {
	repository.mutex.Lock()
	defer repository.mutex.Unlock()
	var err error
	schedule.ID, err = newID()
	if err != nil {
		return domain.Schedule{}, err
	}
	now := time.Now().UTC().Format(time.RFC3339Nano)
	schedule.CreatedAt = now
	schedule.UpdatedAt = now
	repository.schedules[schedule.ID] = schedule
	return schedule, nil
}

func (repository *MemoryRepository) UpdateSchedule(schedule domain.Schedule) (domain.Schedule, error) {
	repository.mutex.Lock()
	defer repository.mutex.Unlock()
	current, found := repository.schedules[schedule.ID]
	if !found || current.VendorID != schedule.VendorID {
		return domain.Schedule{}, domain.ErrScheduleNotFound
	}
	schedule.CreatedAt = current.CreatedAt
	schedule.UpdatedAt = time.Now().UTC().Format(time.RFC3339Nano)
	repository.schedules[schedule.ID] = schedule
	return schedule, nil
}

func (repository *MemoryRepository) DeleteSchedule(vendorID, scheduleID string) error {
	repository.mutex.Lock()
	defer repository.mutex.Unlock()
	schedule, found := repository.schedules[scheduleID]
	if !found || schedule.VendorID != vendorID {
		return domain.ErrScheduleNotFound
	}
	delete(repository.schedules, scheduleID)
	for key := range repository.runs {
		if key.scheduleID == scheduleID {
			delete(repository.runs, key)
		}
	}
	return nil
}

func (repository *MemoryRepository) RemoveForVendor(vendorID string) error {
	repository.mutex.Lock()
	defer repository.mutex.Unlock()
	for id, group := range repository.groups {
		if group.VendorID == vendorID {
			delete(repository.groups, id)
		}
	}
	for id, schedule := range repository.schedules {
		if schedule.VendorID == vendorID {
			delete(repository.schedules, id)
		}
	}
	for key, run := range repository.runs {
		if run.vendorID == vendorID {
			delete(repository.runs, key)
		}
	}
	return nil
}

func (repository *MemoryRepository) ClaimRun(scheduleID, runDate, vendorID, clientID string) (domain.RunClaim, error) {
	repository.mutex.Lock()
	defer repository.mutex.Unlock()
	key := runKey{scheduleID: scheduleID, runDate: runDate, clientID: clientID}
	run, found := repository.runs[key]
	if found {
		if run.chargeID != "" {
			return domain.ClaimDone, nil
		}
		return domain.ClaimInFlight, nil
	}
	repository.runs[key] = scheduleRun{vendorID: vendorID}
	return domain.ClaimAcquired, nil
}

func (repository *MemoryRepository) CompleteRun(scheduleID, runDate, clientID, chargeID string) error {
	if chargeID == "" {
		return domain.ErrCollector
	}
	repository.mutex.Lock()
	defer repository.mutex.Unlock()
	key := runKey{scheduleID: scheduleID, runDate: runDate, clientID: clientID}
	run, found := repository.runs[key]
	if !found {
		return domain.ErrScheduleNotFound
	}
	if run.chargeID != "" {
		return nil
	}
	run.chargeID = chargeID
	repository.runs[key] = run
	return nil
}

func (repository *MemoryRepository) ReleaseRun(scheduleID, runDate, clientID string) error {
	repository.mutex.Lock()
	defer repository.mutex.Unlock()
	key := runKey{scheduleID: scheduleID, runDate: runDate, clientID: clientID}
	if run, found := repository.runs[key]; found && run.chargeID == "" {
		delete(repository.runs, key)
	}
	return nil
}

func (repository *MemoryRepository) ListActiveSchedules() ([]domain.Schedule, error) {
	repository.mutex.Lock()
	defer repository.mutex.Unlock()
	active := make([]domain.Schedule, 0)
	for _, schedule := range repository.schedules {
		if schedule.Active {
			active = append(active, schedule)
		}
	}
	return active, nil
}

func groupsOf(records map[string]domain.Group, vendorID string) []domain.Group {
	groups := make([]domain.Group, 0)
	for _, group := range records {
		if group.VendorID == vendorID {
			groups = append(groups, cloneGroup(group))
		}
	}
	return groups
}

func schedulesOf(records map[string]domain.Schedule, vendorID string) []domain.Schedule {
	schedules := make([]domain.Schedule, 0)
	for _, schedule := range records {
		if schedule.VendorID == vendorID {
			schedules = append(schedules, schedule)
		}
	}
	return schedules
}

func sortGroups(groups []domain.Group) []domain.Group {
	sort.Slice(groups, func(i, j int) bool {
		if groups[i].CreatedAt == groups[j].CreatedAt {
			return groups[i].ID > groups[j].ID
		}
		return groups[i].CreatedAt > groups[j].CreatedAt
	})
	return groups
}

func sortSchedules(schedules []domain.Schedule) []domain.Schedule {
	sort.Slice(schedules, func(i, j int) bool {
		if schedules[i].CreatedAt == schedules[j].CreatedAt {
			return schedules[i].ID > schedules[j].ID
		}
		return schedules[i].CreatedAt > schedules[j].CreatedAt
	})
	return schedules
}

func cloneGroup(group domain.Group) domain.Group {
	group.MemberIDs = append([]string(nil), group.MemberIDs...)
	return group
}
