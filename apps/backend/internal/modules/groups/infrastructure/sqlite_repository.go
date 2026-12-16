package infrastructure

import (
	"database/sql"
	"encoding/json"
	"errors"
	"time"

	"contractors-platform/backend/internal/modules/groups/definitions"
	"contractors-platform/backend/internal/modules/groups/domain"
	"contractors-platform/backend/internal/platform/database"
)

const migrationModule = "groups"

// SQLiteRepository guarda grupos y cobros programados en su propio archivo.
type SQLiteRepository struct {
	db *sql.DB
}

// NewSQLiteRepository aplica las migraciones del módulo.
func NewSQLiteRepository(db *sql.DB) (*SQLiteRepository, error) {
	if err := database.Migrate(db, migrationModule, migrations()); err != nil {
		return nil, err
	}
	return &SQLiteRepository{db: db}, nil
}

func migrations() []database.Migration {
	return []database.Migration{{
		Version: 1,
		Name:    "groups_and_schedules",
		Statements: []string{
			`CREATE TABLE groups (
				id TEXT PRIMARY KEY,
				vendor_id TEXT NOT NULL,
				name TEXT NOT NULL,
				description TEXT NOT NULL DEFAULT '',
				default_concept TEXT NOT NULL,
				unit_amount_cents INTEGER NOT NULL,
				member_ids TEXT NOT NULL,
				default_frequency TEXT NOT NULL DEFAULT '',
				created_at TEXT NOT NULL,
				updated_at TEXT NOT NULL)`,
			`CREATE INDEX groups_vendor_id ON groups(vendor_id)`,
			`CREATE TABLE schedules (
				id TEXT PRIMARY KEY,
				vendor_id TEXT NOT NULL,
				title TEXT NOT NULL,
				target_type TEXT NOT NULL,
				target_id TEXT NOT NULL,
				concept TEXT NOT NULL,
				unit_amount_cents INTEGER NOT NULL,
				frequency TEXT NOT NULL,
				next_run_date TEXT NOT NULL,
				run_time TEXT NOT NULL,
				channel TEXT NOT NULL,
				active INTEGER NOT NULL,
				last_run_at TEXT NOT NULL DEFAULT '',
				created_at TEXT NOT NULL,
				updated_at TEXT NOT NULL)`,
			`CREATE INDEX schedules_vendor_id ON schedules(vendor_id)`,
		},
	}, {
		Version: 2,
		Name:    "schedule_runs",
		Statements: []string{
			`CREATE TABLE schedule_runs (
				schedule_id TEXT NOT NULL,
				run_date TEXT NOT NULL,
				client_id TEXT NOT NULL,
				vendor_id TEXT NOT NULL,
				charge_id TEXT NOT NULL DEFAULT '',
				PRIMARY KEY (schedule_id, run_date, client_id))`,
			`CREATE INDEX schedule_runs_vendor ON schedule_runs(vendor_id)`,
		},
	}}
}

func (repository *SQLiteRepository) ListGroups(vendorID string) ([]domain.Group, error) {
	rows, err := repository.db.Query(`SELECT `+groupColumns+` FROM groups WHERE vendor_id = ? ORDER BY created_at DESC, id DESC`, vendorID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	return scanGroups(rows)
}

func (repository *SQLiteRepository) FindGroup(vendorID, groupID string) (domain.Group, bool, error) {
	row := repository.db.QueryRow(`SELECT `+groupColumns+` FROM groups WHERE vendor_id = ? AND id = ?`, vendorID, groupID)
	group, err := scanGroup(row)
	if errors.Is(err, sql.ErrNoRows) {
		return domain.Group{}, false, nil
	}
	return group, err == nil, err
}

func (repository *SQLiteRepository) CreateGroup(group domain.Group) (domain.Group, error) {
	var err error
	group.ID, err = newID()
	if err != nil {
		return domain.Group{}, err
	}
	now := nowUTC()
	group.CreatedAt = now
	group.UpdatedAt = now
	members, err := encodeMembers(group.MemberIDs)
	if err != nil {
		return domain.Group{}, err
	}
	_, err = repository.db.Exec(`INSERT INTO groups (id, vendor_id, name, description, default_concept, unit_amount_cents, member_ids, default_frequency, created_at, updated_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		group.ID, group.VendorID, group.Name, group.Description, group.DefaultConcept, group.UnitAmountCents, members, group.DefaultFrequency, group.CreatedAt, group.UpdatedAt)
	return group, err
}

func (repository *SQLiteRepository) UpdateGroup(group domain.Group) (domain.Group, error) {
	members, err := encodeMembers(group.MemberIDs)
	if err != nil {
		return domain.Group{}, err
	}
	group.UpdatedAt = nowUTC()
	result, err := repository.db.Exec(`UPDATE groups SET name = ?, description = ?, default_concept = ?, unit_amount_cents = ?, member_ids = ?, default_frequency = ?, updated_at = ?
		WHERE vendor_id = ? AND id = ?`,
		group.Name, group.Description, group.DefaultConcept, group.UnitAmountCents, members, group.DefaultFrequency, group.UpdatedAt, group.VendorID, group.ID)
	if err != nil {
		return domain.Group{}, err
	}
	return group, affected(result, domain.ErrGroupNotFound)
}

func (repository *SQLiteRepository) DeleteGroup(vendorID, groupID string) error {
	transaction, err := repository.db.Begin()
	if err != nil {
		return err
	}
	defer func() { _ = transaction.Rollback() }()
	result, err := transaction.Exec(`DELETE FROM groups WHERE vendor_id = ? AND id = ?`, vendorID, groupID)
	if err != nil {
		return err
	}
	if err := affected(result, domain.ErrGroupNotFound); err != nil {
		return err
	}
	if _, err := transaction.Exec(`DELETE FROM schedules WHERE vendor_id = ? AND target_type = ? AND target_id = ?`, vendorID, definitions.TargetGroup, groupID); err != nil {
		return err
	}
	return transaction.Commit()
}

func (repository *SQLiteRepository) ListSchedules(vendorID string) ([]domain.Schedule, error) {
	rows, err := repository.db.Query(`SELECT `+scheduleColumns+` FROM schedules WHERE vendor_id = ? ORDER BY created_at DESC, id DESC`, vendorID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	return scanSchedules(rows)
}

func (repository *SQLiteRepository) FindSchedule(vendorID, scheduleID string) (domain.Schedule, bool, error) {
	row := repository.db.QueryRow(`SELECT `+scheduleColumns+` FROM schedules WHERE vendor_id = ? AND id = ?`, vendorID, scheduleID)
	schedule, err := scanSchedule(row)
	if errors.Is(err, sql.ErrNoRows) {
		return domain.Schedule{}, false, nil
	}
	return schedule, err == nil, err
}

func (repository *SQLiteRepository) CreateSchedule(schedule domain.Schedule) (domain.Schedule, error) {
	var err error
	schedule.ID, err = newID()
	if err != nil {
		return domain.Schedule{}, err
	}
	now := nowUTC()
	schedule.CreatedAt = now
	schedule.UpdatedAt = now
	_, err = repository.db.Exec(`INSERT INTO schedules (id, vendor_id, title, target_type, target_id, concept, unit_amount_cents, frequency, next_run_date, run_time, channel, active, last_run_at, created_at, updated_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		schedule.ID, schedule.VendorID, schedule.Title, schedule.TargetType, schedule.TargetID, schedule.Concept, schedule.UnitAmountCents,
		schedule.Frequency, schedule.NextRunDate, schedule.RunTime, schedule.Channel, boolInt(schedule.Active), schedule.LastRunAt, schedule.CreatedAt, schedule.UpdatedAt)
	return schedule, err
}

func (repository *SQLiteRepository) UpdateSchedule(schedule domain.Schedule) (domain.Schedule, error) {
	schedule.UpdatedAt = nowUTC()
	result, err := repository.db.Exec(`UPDATE schedules SET title = ?, target_type = ?, target_id = ?, concept = ?, unit_amount_cents = ?, frequency = ?, next_run_date = ?, run_time = ?, channel = ?, active = ?, last_run_at = ?, updated_at = ?
		WHERE vendor_id = ? AND id = ?`,
		schedule.Title, schedule.TargetType, schedule.TargetID, schedule.Concept, schedule.UnitAmountCents, schedule.Frequency,
		schedule.NextRunDate, schedule.RunTime, schedule.Channel, boolInt(schedule.Active), schedule.LastRunAt, schedule.UpdatedAt,
		schedule.VendorID, schedule.ID)
	if err != nil {
		return domain.Schedule{}, err
	}
	return schedule, affected(result, domain.ErrScheduleNotFound)
}

func (repository *SQLiteRepository) DeleteSchedule(vendorID, scheduleID string) error {
	transaction, err := repository.db.Begin()
	if err != nil {
		return err
	}
	defer func() { _ = transaction.Rollback() }()
	result, err := transaction.Exec(`DELETE FROM schedules WHERE vendor_id = ? AND id = ?`, vendorID, scheduleID)
	if err != nil {
		return err
	}
	if err := affected(result, domain.ErrScheduleNotFound); err != nil {
		return err
	}
	if _, err := transaction.Exec(`DELETE FROM schedule_runs WHERE schedule_id = ?`, scheduleID); err != nil {
		return err
	}
	return transaction.Commit()
}

func (repository *SQLiteRepository) ClaimRun(scheduleID, runDate, vendorID, clientID string) (domain.RunClaim, error) {
	result, err := repository.db.Exec(`INSERT OR IGNORE INTO schedule_runs (schedule_id, run_date, client_id, vendor_id, charge_id)
		VALUES (?, ?, ?, ?, '')`, scheduleID, runDate, clientID, vendorID)
	if err != nil {
		return domain.ClaimInFlight, err
	}
	inserted, err := result.RowsAffected()
	if err != nil {
		return domain.ClaimInFlight, err
	}
	if inserted > 0 {
		return domain.ClaimAcquired, nil
	}
	var chargeID string
	err = repository.db.QueryRow(`SELECT charge_id FROM schedule_runs WHERE schedule_id = ? AND run_date = ? AND client_id = ?`,
		scheduleID, runDate, clientID).Scan(&chargeID)
	if errors.Is(err, sql.ErrNoRows) {
		return domain.ClaimInFlight, nil
	}
	if err != nil {
		return domain.ClaimInFlight, err
	}
	if chargeID != "" {
		return domain.ClaimDone, nil
	}
	return domain.ClaimInFlight, nil
}

func (repository *SQLiteRepository) CompleteRun(scheduleID, runDate, clientID, chargeID string) error {
	if chargeID == "" {
		return domain.ErrCollector
	}
	result, err := repository.db.Exec(`UPDATE schedule_runs SET charge_id = ? WHERE schedule_id = ? AND run_date = ? AND client_id = ? AND charge_id = ''`,
		chargeID, scheduleID, runDate, clientID)
	if err != nil {
		return err
	}
	return affected(result, domain.ErrScheduleNotFound)
}

func (repository *SQLiteRepository) ReleaseRun(scheduleID, runDate, clientID string) error {
	_, err := repository.db.Exec(`DELETE FROM schedule_runs WHERE schedule_id = ? AND run_date = ? AND client_id = ? AND charge_id = ''`,
		scheduleID, runDate, clientID)
	return err
}

func (repository *SQLiteRepository) ListActiveSchedules() ([]domain.Schedule, error) {
	rows, err := repository.db.Query(`SELECT ` + scheduleColumns + ` FROM schedules WHERE active = 1 ORDER BY next_run_date, run_time, id`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	return scanSchedules(rows)
}

func (repository *SQLiteRepository) RemoveForVendor(vendorID string) error {
	transaction, err := repository.db.Begin()
	if err != nil {
		return err
	}
	defer func() { _ = transaction.Rollback() }()
	if _, err := transaction.Exec(`DELETE FROM schedule_runs WHERE vendor_id = ?`, vendorID); err != nil {
		return err
	}
	if _, err := transaction.Exec(`DELETE FROM schedules WHERE vendor_id = ?`, vendorID); err != nil {
		return err
	}
	if _, err := transaction.Exec(`DELETE FROM groups WHERE vendor_id = ?`, vendorID); err != nil {
		return err
	}
	return transaction.Commit()
}

const groupColumns = `id, vendor_id, name, description, default_concept, unit_amount_cents, member_ids, default_frequency, created_at, updated_at`
const scheduleColumns = `id, vendor_id, title, target_type, target_id, concept, unit_amount_cents, frequency, next_run_date, run_time, channel, active, last_run_at, created_at, updated_at`

type scanner interface {
	Scan(dest ...any) error
}

func scanGroups(rows *sql.Rows) ([]domain.Group, error) {
	groups := make([]domain.Group, 0)
	for rows.Next() {
		group, err := scanGroup(rows)
		if err != nil {
			return nil, err
		}
		groups = append(groups, group)
	}
	return groups, rows.Err()
}

func scanGroup(row scanner) (domain.Group, error) {
	var group domain.Group
	var members string
	err := row.Scan(&group.ID, &group.VendorID, &group.Name, &group.Description, &group.DefaultConcept, &group.UnitAmountCents, &members, &group.DefaultFrequency, &group.CreatedAt, &group.UpdatedAt)
	if err != nil {
		return domain.Group{}, err
	}
	group.MemberIDs, err = decodeMembers(members)
	return group, err
}

func scanSchedules(rows *sql.Rows) ([]domain.Schedule, error) {
	schedules := make([]domain.Schedule, 0)
	for rows.Next() {
		schedule, err := scanSchedule(rows)
		if err != nil {
			return nil, err
		}
		schedules = append(schedules, schedule)
	}
	return schedules, rows.Err()
}

func scanSchedule(row scanner) (domain.Schedule, error) {
	var schedule domain.Schedule
	var active int
	err := row.Scan(&schedule.ID, &schedule.VendorID, &schedule.Title, &schedule.TargetType, &schedule.TargetID, &schedule.Concept, &schedule.UnitAmountCents, &schedule.Frequency, &schedule.NextRunDate, &schedule.RunTime, &schedule.Channel, &active, &schedule.LastRunAt, &schedule.CreatedAt, &schedule.UpdatedAt)
	schedule.Active = active != 0
	return schedule, err
}

func encodeMembers(ids []string) (string, error) {
	if ids == nil {
		ids = []string{}
	}
	encoded, err := json.Marshal(ids)
	return string(encoded), err
}

func decodeMembers(encoded string) ([]string, error) {
	var ids []string
	if err := json.Unmarshal([]byte(encoded), &ids); err != nil {
		return nil, err
	}
	if ids == nil {
		ids = []string{}
	}
	return ids, nil
}

func boolInt(value bool) int {
	if value {
		return 1
	}
	return 0
}

func affected(result sql.Result, missing error) error {
	count, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if count == 0 {
		return missing
	}
	return nil
}

func nowUTC() string {
	return time.Now().UTC().Format(time.RFC3339Nano)
}
