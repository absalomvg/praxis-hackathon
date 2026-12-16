// Package domain guarda grupos de clientes y cobros programados. No crea cobros:
// eso lo pide el acto de ejecución a través de Charger, que internal/app conecta con payments.
package domain

import (
	"context"
	"errors"
	"regexp"
	"strings"
	"time"
	"unicode/utf8"

	"contractors-platform/backend/internal/modules/groups/definitions"
)

var (
	ErrVendorNotFound   = errors.New("vendedor inexistente")
	ErrGroupNotFound    = errors.New("grupo inexistente")
	ErrScheduleNotFound = errors.New("cobro programado inexistente")
	ErrNoActiveMembers  = errors.New("sin clientes activos")
	ErrClientMissing    = errors.New("cliente no disponible")
	ErrPaused           = errors.New("cobro programado en pausa")
	ErrCollector        = errors.New("pey no creó el cobro")
)

// Group es un conjunto de clientes con una tarifa común. Los cobros nacen en payments.
type Group struct {
	ID               string
	VendorID         string
	Name             string
	Description      string
	DefaultConcept   string
	UnitAmountCents  int64
	MemberIDs        []string
	DefaultFrequency string
	CreatedAt        string
	UpdatedAt        string
}

// Schedule es la plantilla que, al ejecutarse, pide un cobro por cliente activo.
type Schedule struct {
	ID              string
	VendorID        string
	Title           string
	TargetType      string
	TargetID        string
	Concept         string
	UnitAmountCents int64
	Frequency       string
	NextRunDate     string
	RunTime         string
	Channel         string
	Active          bool
	LastRunAt       string
	CreatedAt       string
	UpdatedAt       string
}

// GroupInput es el alta o la edición de un grupo.
type GroupInput struct {
	Name             string   `json:"name"`
	Description      string   `json:"description"`
	DefaultConcept   string   `json:"defaultConcept"`
	UnitAmountCents  int64    `json:"unitAmountCents"`
	MemberIDs        []string `json:"memberIds"`
	DefaultFrequency string   `json:"defaultFrequency,omitempty"`
}

// ScheduleInput es el alta de un cobro programado. El nombre y el conteo se derivan al leer.
type ScheduleInput struct {
	Title           string `json:"title"`
	TargetType      string `json:"targetType"`
	TargetID        string `json:"targetId"`
	Concept         string `json:"concept"`
	UnitAmountCents int64  `json:"unitAmountCents"`
	Frequency       string `json:"frequency"`
	NextRunDate     string `json:"nextRunDate"`
	RunTime         string `json:"runTime"`
	Channel         string `json:"channel"`
}

// GroupView es el JSON del grupo.
type GroupView struct {
	ID               string   `json:"groupId"`
	Name             string   `json:"name"`
	Description      string   `json:"description"`
	DefaultConcept   string   `json:"defaultConcept"`
	UnitAmountCents  int64    `json:"unitAmountCents"`
	MemberIDs        []string `json:"memberIds"`
	DefaultFrequency string   `json:"defaultFrequency,omitempty"`
	CreatedAt        string   `json:"createdAt"`
}

// ScheduleView es el JSON del cobro programado. memberCount y targetName no se guardan.
type ScheduleView struct {
	ID               string `json:"scheduleId"`
	Title            string `json:"title"`
	TargetType       string `json:"targetType"`
	TargetID         string `json:"targetId"`
	TargetName       string `json:"targetName"`
	MemberCount      int    `json:"memberCount"`
	Concept          string `json:"concept"`
	UnitAmountCents  int64  `json:"unitAmountCents"`
	TotalAmountCents int64  `json:"totalAmountCents"`
	Frequency        string `json:"frequency"`
	NextRunDate      string `json:"nextRunDate"`
	RunTime          string `json:"runTime"`
	Channel          string `json:"channel"`
	Active           bool   `json:"active"`
	LastRunAt        string `json:"lastRunAt,omitempty"`
	CreatedAt        string `json:"createdAt"`
}

// Member es el cliente que el directorio de clients reporta. Archived no entra a un grupo ni a un cobro.
type Member struct {
	ID       string
	Name     string
	Archived bool
}

// Members lee clientes. No los modifica.
type Members interface {
	Find(vendorID, clientID string) (Member, bool, error)
}

// Charge es el cobro que este módulo pide crear. El método ya es el de payments.
type Charge struct {
	VendorID    string
	ClientID    string
	Concept     string
	AmountCents int64
	DueDate     string
	Method      string
}

// Charger crea un cobro en el módulo de payments.
type Charger interface {
	Create(ctx context.Context, charge Charge) (string, map[string]string, error)
}

// RunClaim indica el resultado atómico de reservar el cobro programado de un cliente en una fecha.
type RunClaim int

const (
	// ClaimAcquired significa que esta ejecución reservó el turno y debe crear el cobro.
	ClaimAcquired RunClaim = iota
	// ClaimInFlight significa que otra ejecución concurrente ya reservó el turno y aún no termina.
	ClaimInFlight
	// ClaimDone significa que el cliente ya tiene un cobro completado para esa fecha.
	ClaimDone
)

// Repository guarda grupos y cobros programados de un vendedor.
type Repository interface {
	ListGroups(vendorID string) ([]Group, error)
	FindGroup(vendorID, groupID string) (Group, bool, error)
	CreateGroup(group Group) (Group, error)
	UpdateGroup(group Group) (Group, error)
	DeleteGroup(vendorID, groupID string) error
	ListSchedules(vendorID string) ([]Schedule, error)
	FindSchedule(vendorID, scheduleID string) (Schedule, bool, error)
	CreateSchedule(schedule Schedule) (Schedule, error)
	UpdateSchedule(schedule Schedule) (Schedule, error)
	DeleteSchedule(vendorID, scheduleID string) error
	RemoveForVendor(vendorID string) error
	// ClaimRun reserva de forma atómica la ejecución de un cliente en una fecha.
	ClaimRun(scheduleID, runDate, vendorID, clientID string) (RunClaim, error)
	// CompleteRun guarda el cobro creado para que un reintento no lo vuelva a pedir.
	CompleteRun(scheduleID, runDate, clientID, chargeID string) error
	// ReleaseRun libera una reserva sin cobro completado cuando falló la creación, permitiendo reintentos.
	ReleaseRun(scheduleID, runDate, clientID string) error
	// ListActiveSchedules devuelve las plantillas activas de todos los negocios.
	ListActiveSchedules() ([]Schedule, error)
}

func PresentGroup(group Group) GroupView {
	members := group.MemberIDs
	if members == nil {
		members = []string{}
	}
	return GroupView{
		ID: group.ID, Name: group.Name, Description: group.Description,
		DefaultConcept: group.DefaultConcept, UnitAmountCents: group.UnitAmountCents,
		MemberIDs: members, DefaultFrequency: group.DefaultFrequency, CreatedAt: group.CreatedAt,
	}
}

func PresentSchedule(schedule Schedule, targetName string, memberCount int) ScheduleView {
	if memberCount < 0 {
		memberCount = 0
	}
	return ScheduleView{
		ID: schedule.ID, Title: schedule.Title, TargetType: schedule.TargetType, TargetID: schedule.TargetID,
		TargetName: targetName, MemberCount: memberCount, Concept: schedule.Concept,
		UnitAmountCents: schedule.UnitAmountCents, TotalAmountCents: schedule.UnitAmountCents * int64(memberCount),
		Frequency: schedule.Frequency, NextRunDate: schedule.NextRunDate, RunTime: schedule.RunTime,
		Channel: schedule.Channel, Active: schedule.Active, LastRunAt: schedule.LastRunAt, CreatedAt: schedule.CreatedAt,
	}
}

// ValidateGroup revisa la forma del grupo. La existencia de cada cliente la resuelve el acto.
func ValidateGroup(input GroupInput) (GroupInput, map[string]string) {
	input.Name = strings.TrimSpace(input.Name)
	input.Description = strings.TrimSpace(input.Description)
	input.DefaultConcept = strings.TrimSpace(input.DefaultConcept)
	input.DefaultFrequency = strings.TrimSpace(input.DefaultFrequency)
	input.MemberIDs = uniqueIDs(input.MemberIDs)
	fields := map[string]string{}
	if input.Name == "" || utf8.RuneCountInString(input.Name) > definitions.MaxNameRunes {
		fields[definitions.FieldName] = definitions.MessageName
	}
	if utf8.RuneCountInString(input.Description) > definitions.MaxDescriptionRunes {
		fields[definitions.FieldDescription] = definitions.MessageDescription
	}
	if input.DefaultConcept == "" || utf8.RuneCountInString(input.DefaultConcept) > definitions.MaxConceptRunes {
		fields[definitions.FieldDefaultConcept] = definitions.MessageConcept
	}
	if input.UnitAmountCents < definitions.MinAmountCents || input.UnitAmountCents > definitions.MaxAmountCents {
		fields[definitions.FieldUnitAmountCents] = definitions.MessageAmount
	}
	if len(input.MemberIDs) == 0 {
		fields[definitions.FieldMemberIDs] = definitions.MessageMembers
	}
	if input.DefaultFrequency != "" && !validFrequency(input.DefaultFrequency) {
		fields[definitions.FieldDefaultFrequency] = definitions.MessageFrequency
	}
	return input, fields
}

// ValidateSchedule revisa la forma del cobro programado.
// allowLinks acepta los canales de enlace de pago; sin él solo quedan los dos CoDi de la pantalla.
func ValidateSchedule(input ScheduleInput, allowLinks bool) (ScheduleInput, map[string]string) {
	input.Title = strings.TrimSpace(input.Title)
	input.TargetType = strings.TrimSpace(input.TargetType)
	input.TargetID = strings.TrimSpace(input.TargetID)
	input.Concept = strings.TrimSpace(input.Concept)
	input.Frequency = strings.TrimSpace(input.Frequency)
	input.NextRunDate = strings.TrimSpace(input.NextRunDate)
	input.RunTime = strings.TrimSpace(input.RunTime)
	input.Channel = strings.TrimSpace(input.Channel)
	if input.RunTime == "" {
		input.RunTime = definitions.DefaultRunTime
	}
	fields := map[string]string{}
	if input.Title == "" || utf8.RuneCountInString(input.Title) > definitions.MaxNameRunes {
		fields[definitions.FieldTitle] = definitions.MessageName
	}
	if input.TargetType != definitions.TargetClient && input.TargetType != definitions.TargetGroup {
		fields[definitions.FieldTargetType] = definitions.MessageTargetType
	}
	if input.TargetID == "" {
		fields[definitions.FieldTargetID] = definitions.MessageRequired
	}
	if input.Concept == "" || utf8.RuneCountInString(input.Concept) > definitions.MaxConceptRunes {
		fields[definitions.FieldConcept] = definitions.MessageConcept
	}
	if input.UnitAmountCents < definitions.MinAmountCents || input.UnitAmountCents > definitions.MaxAmountCents {
		fields[definitions.FieldUnitAmountCents] = definitions.MessageAmount
	}
	if !validFrequency(input.Frequency) {
		fields[definitions.FieldFrequency] = definitions.MessageFrequency
	}
	if _, err := time.Parse(definitions.DateLayout, input.NextRunDate); err != nil {
		fields[definitions.FieldNextRunDate] = definitions.MessageDate
	}
	if !runTimePattern.MatchString(input.RunTime) {
		fields[definitions.FieldRunTime] = definitions.MessageRunTime
	}
	if !channelAllowed(input.Channel, allowLinks) {
		fields[definitions.FieldChannel] = definitions.MessageChannel
	}
	return input, fields
}

func validFrequency(value string) bool {
	switch value {
	case definitions.FrequencyOnce, definitions.FrequencyWeekly, definitions.FrequencyBiweekly, definitions.FrequencyMonthly, definitions.FrequencyBimonthly:
		return true
	default:
		return false
	}
}

func channelAllowed(value string, allowLinks bool) bool {
	switch value {
	case definitions.ChannelCodiPush, definitions.ChannelCodiQR:
		return true
	case definitions.ChannelLinkWhatsApp, definitions.ChannelPaymentLink:
		return allowLinks
	default:
		return false
	}
}

// ChargeMethod traduce el canal de la pantalla al método que payments acepta.
func ChargeMethod(channel string) string {
	switch channel {
	case definitions.ChannelCodiPush:
		return definitions.ChargeMethodPush
	case definitions.ChannelCodiQR:
		return definitions.ChargeMethodQR
	default:
		return definitions.ChargeMethodLink
	}
}

// AdvanceDate mueve la próxima ejecución. Un cobro único conserva la fecha.
func AdvanceDate(date, frequency string) string {
	parsed, err := time.Parse(definitions.DateLayout, date)
	if err != nil {
		return date
	}
	switch frequency {
	case definitions.FrequencyWeekly:
		parsed = parsed.AddDate(0, 0, 7)
	case definitions.FrequencyBiweekly:
		parsed = parsed.AddDate(0, 0, 14)
	case definitions.FrequencyMonthly:
		parsed = parsed.AddDate(0, 1, 0)
	case definitions.FrequencyBimonthly:
		parsed = parsed.AddDate(0, 2, 0)
	default:
		return date
	}
	return parsed.Format(definitions.DateLayout)
}

// AddDays suma días de calendario a una fecha AAAA-MM-DD.
func AddDays(date string, days int) string {
	parsed, err := time.Parse(definitions.DateLayout, date)
	if err != nil {
		return date
	}
	return parsed.AddDate(0, 0, days).Format(definitions.DateLayout)
}

func uniqueIDs(ids []string) []string {
	seen := map[string]bool{}
	unique := make([]string, 0, len(ids))
	for _, id := range ids {
		id = strings.TrimSpace(id)
		if id == "" || seen[id] {
			continue
		}
		seen[id] = true
		unique = append(unique, id)
	}
	return unique
}

var runTimePattern = regexp.MustCompile(`^([01][0-9]|2[0-3]):[0-5][0-9]$`)
