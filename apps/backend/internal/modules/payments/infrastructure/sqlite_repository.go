package infrastructure

import (
	"contractors-platform/backend/internal/modules/payments/definitions"
	"contractors-platform/backend/internal/modules/payments/domain"
	"contractors-platform/backend/internal/platform/database"
	"database/sql"
	"encoding/json"
	"errors"
	"time"
)

// SQLiteRepository guarda los cobros en payments y sus intentos en payment_attempts.
type SQLiteRepository struct {
	db *sql.DB
}

// NewSQLiteRepository aplica las migraciones pendientes del módulo de cobros.
func NewSQLiteRepository(db *sql.DB) (*SQLiteRepository, error) {
	if err := database.Migrate(db, migrationModule, paymentMigrations()); err != nil {
		return nil, err
	}
	return &SQLiteRepository{db: db}, nil
}

// paymentColumns lee el cobro junto con su intento vigente (alias p y a).
const paymentColumns = `p.id, p.vendor_id, p.client_id, p.client_name, p.client_phone, p.client_email,
	p.concept, p.amount_cents, p.paid_cents, COALESCE(p.note, ''), COALESCE(p.tags, '[]'), COALESCE(p.due_date, ''), p.status, p.version, p.paid_method,
	COALESCE(p.paid_at, ''), p.cancelled_at, p.reminder_count, p.last_reminder_at, p.created_at, p.updated_at,
	COALESCE(a.id, ''), COALESCE(a.method, ''), COALESCE(a.bank_account_id, ''), COALESCE(a.pey_id, ''),
	COALESCE(a.payment_link_url, ''), COALESCE(a.codi_qr_string, ''), COALESCE(a.codi_qr_image, ''),
	COALESCE(a.status, ''), COALESCE(a.expires_at, ''), COALESCE(a.created_at, '')`

// paymentFrom une cada cobro con su intento más reciente.
const paymentFrom = `FROM payments p LEFT JOIN payment_attempts a ON a.id = (
	SELECT id FROM payment_attempts WHERE payment_id = p.id ORDER BY created_at DESC, rowid DESC LIMIT 1)`

type scanner interface {
	Scan(dest ...any) error
}

func scanPayment(row scanner) (domain.Payment, error) {
	var p domain.Payment
	var tags string
	a := &p.Attempt
	err := row.Scan(
		&p.ID, &p.VendorID, &p.ClientID, &p.ClientName, &p.ClientPhone, &p.ClientEmail,
		&p.Concept, &p.AmountCents, &p.PaidCents, &p.Note, &tags, &p.DueDate, &p.Status, &p.Version, &p.PaidMethod,
		&p.PaidAt, &p.CancelledAt, &p.ReminderCount, &p.LastReminderAt, &p.CreatedAt, &p.UpdatedAt,
		&a.ID, &a.Method, &a.BankAccountID, &a.PeyID, &a.LinkURL, &a.QRString, &a.QRImage,
		&a.Status, &a.ExpiresAt, &a.CreatedAt,
	)
	if a.ID != "" {
		a.PaymentID = p.ID
	}
	if err == nil {
		p.Tags, err = decodeTags(tags)
	}
	return p, err
}

func encodeTags(tags []string) (string, error) {
	if tags == nil {
		tags = []string{}
	}
	encoded, err := json.Marshal(tags)
	return string(encoded), err
}

func decodeTags(encoded string) ([]string, error) {
	var tags []string
	if encoded == "" {
		return []string{}, nil
	}
	if err := json.Unmarshal([]byte(encoded), &tags); err != nil {
		return nil, err
	}
	if tags == nil {
		tags = []string{}
	}
	return tags, nil
}

func collectedCents(payment domain.Payment) int64 {
	amount := payment.AmountCents - payment.PaidCents
	if amount < 0 {
		return 0
	}
	return amount
}

// Allocate reserva el id del cobro antes de llamar a Pey.
func (repository *SQLiteRepository) Allocate() (string, error) {
	return newID()
}

// Create guarda el cobro y su primer intento en una sola transacción.
func (repository *SQLiteRepository) Create(payment domain.Payment) (domain.Payment, error) {
	payment, err := prepareCreate(payment)
	if err != nil {
		return domain.Payment{}, err
	}
	var due any
	if payment.DueDate != "" {
		due = payment.DueDate
	}
	transaction, err := repository.db.Begin()
	if err != nil {
		return domain.Payment{}, err
	}
	defer func() { _ = transaction.Rollback() }()
	if _, err := transaction.Exec(`INSERT INTO payments (
		id, vendor_id, client_id, client_name, client_phone, client_email, concept, amount_cents, due_date,
		status, version, paid_method, paid_at, cancelled_at, reminder_count, last_reminder_at, created_at, updated_at
	) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, '', NULL, '', 0, '', ?, ?)`,
		payment.ID, payment.VendorID, payment.ClientID, payment.ClientName, payment.ClientPhone, payment.ClientEmail,
		payment.Concept, payment.AmountCents, due, payment.Status, payment.Version, payment.CreatedAt, payment.UpdatedAt,
	); err != nil {
		return domain.Payment{}, err
	}
	if err := insertAttempt(transaction, payment.Attempt); err != nil {
		return domain.Payment{}, err
	}
	if err := insertEvent(transaction, domain.CreatedEvent(payment)); err != nil {
		return domain.Payment{}, err
	}
	if err := transaction.Commit(); err != nil {
		return domain.Payment{}, err
	}
	return payment, nil
}

func insertAttempt(executor database.Executor, attempt domain.Attempt) error {
	_, err := executor.Exec(`INSERT INTO payment_attempts (
		id, payment_id, method, bank_account_id, pey_id, payment_link_url, codi_qr_string, codi_qr_image,
		status, expires_at, created_at
	) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		attempt.ID, attempt.PaymentID, attempt.Method, attempt.BankAccountID, attempt.PeyID, attempt.LinkURL,
		attempt.QRString, attempt.QRImage, attempt.Status, attempt.ExpiresAt, attempt.CreatedAt)
	return err
}

// Find devuelve el cobro con su intento vigente.
func (repository *SQLiteRepository) Find(paymentID string) (domain.Payment, bool, error) {
	payment, err := scanPayment(repository.db.QueryRow(`SELECT `+paymentColumns+` `+paymentFrom+` WHERE p.id = ?`, paymentID))
	if errors.Is(err, sql.ErrNoRows) {
		return domain.Payment{}, false, nil
	}
	if err != nil {
		return domain.Payment{}, false, err
	}
	return payment, true, nil
}

// ListByVendor devuelve los cobros del vendedor, más recientes primero.
func (repository *SQLiteRepository) ListByVendor(vendorID string) ([]domain.Payment, error) {
	rows, err := repository.db.Query(`SELECT `+paymentColumns+` `+paymentFrom+`
		WHERE p.vendor_id = ? ORDER BY p.created_at DESC, p.rowid DESC`, vendorID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	result := make([]domain.Payment, 0)
	for rows.Next() {
		payment, err := scanPayment(rows)
		if err != nil {
			return nil, err
		}
		result = append(result, payment)
	}
	return result, rows.Err()
}

// SettleByReference marca pagados el intento que coincide y su cobro. Busca primero por id de
// Pey (identifica el intento exacto) y si no por id del cobro (usa su intento vigente).
// Un cobro ya pagado no cambia; uno cancelado pasa a pagado (pago tardío).
func (repository *SQLiteRepository) SettleByReference(peyID, paymentID, paidAt string) (domain.Payment, bool, error) {
	if paidAt == "" {
		paidAt = time.Now().UTC().Format(time.RFC3339Nano)
	}
	attemptID, chargeID, method, err := repository.matchAttempt(peyID, paymentID)
	if errors.Is(err, sql.ErrNoRows) {
		return domain.Payment{}, false, nil
	}
	if err != nil {
		return domain.Payment{}, false, err
	}
	current, found, err := repository.Find(chargeID)
	if err != nil || !found {
		return domain.Payment{}, found, err
	}
	if current.Status == definitions.ChargePaid {
		return current, true, nil
	}
	transaction, err := repository.db.Begin()
	if err != nil {
		return domain.Payment{}, false, err
	}
	defer func() { _ = transaction.Rollback() }()
	collected := collectedCents(current)
	if _, err := transaction.Exec(`UPDATE payments SET status = ?, paid_method = ?, paid_at = ?, paid_cents = amount_cents,
		version = version + 1, updated_at = ? WHERE id = ?`,
		definitions.ChargePaid, domain.PaidMethodFor(method), paidAt, paidAt, chargeID); err != nil {
		return domain.Payment{}, false, err
	}
	if _, err := transaction.Exec(`UPDATE payment_attempts SET status = ? WHERE id = ?`, definitions.AttemptPaid, attemptID); err != nil {
		return domain.Payment{}, false, err
	}
	paid := current
	paid.PaidCents = paid.AmountCents
	paid.PaidMethod, paid.PaidAt = domain.PaidMethodFor(method), paidAt
	if err := insertEvent(transaction, domain.PaidEvent(paid, collected)); err != nil {
		return domain.Payment{}, false, err
	}
	if err := transaction.Commit(); err != nil {
		return domain.Payment{}, false, err
	}
	settled, found, err := repository.Find(chargeID)
	return settled, found, err
}

func (repository *SQLiteRepository) matchAttempt(peyID, paymentID string) (attemptID, chargeID, method string, err error) {
	return matchAttempt(repository.db, peyID, paymentID)
}

func matchAttempt(db database.Executor, peyID, paymentID string) (attemptID, chargeID, method string, err error) {
	if peyID != "" {
		err = db.QueryRow(`SELECT id, payment_id, method FROM payment_attempts WHERE pey_id = ? LIMIT 1`, peyID).
			Scan(&attemptID, &chargeID, &method)
		if !errors.Is(err, sql.ErrNoRows) {
			return attemptID, chargeID, method, err
		}
	}
	if paymentID == "" {
		return "", "", "", sql.ErrNoRows
	}
	err = db.QueryRow(`SELECT id, payment_id, method FROM payment_attempts WHERE payment_id = ?
		ORDER BY created_at DESC, rowid DESC LIMIT 1`, paymentID).Scan(&attemptID, &chargeID, &method)
	return attemptID, chargeID, method, err
}

// AcceptSettlement registra el webhook y liquida el cobro en una sola transacción.
func (repository *SQLiteRepository) AcceptSettlement(webhookID, peyID, paymentID, paidAt string) (domain.Payment, bool, bool, error) {
	if paidAt == "" {
		paidAt = time.Now().UTC().Format(time.RFC3339Nano)
	}
	transaction, err := repository.db.Begin()
	if err != nil {
		return domain.Payment{}, false, false, err
	}
	defer func() { _ = transaction.Rollback() }()
	if webhookID != "" {
		duplicate, err := insertWebhook(transaction, webhookID)
		if err != nil {
			return domain.Payment{}, false, false, err
		}
		if duplicate {
			return domain.Payment{}, false, true, nil
		}
	}
	attemptID, chargeID, method, err := matchAttempt(transaction, peyID, paymentID)
	if errors.Is(err, sql.ErrNoRows) {
		if err := transaction.Commit(); err != nil {
			return domain.Payment{}, false, false, err
		}
		return domain.Payment{}, false, false, nil
	}
	if err != nil {
		return domain.Payment{}, false, false, err
	}
	current, err := scanPayment(transaction.QueryRow(`SELECT `+paymentColumns+` `+paymentFrom+` WHERE p.id = ?`, chargeID))
	if errors.Is(err, sql.ErrNoRows) {
		if err := transaction.Commit(); err != nil {
			return domain.Payment{}, false, false, err
		}
		return domain.Payment{}, false, false, nil
	}
	if err != nil {
		return domain.Payment{}, false, false, err
	}
	if current.Status != definitions.ChargePaid {
		collected := collectedCents(current)
		if _, err := transaction.Exec(`UPDATE payments SET status = ?, paid_method = ?, paid_at = ?, paid_cents = amount_cents,
			version = version + 1, updated_at = ? WHERE id = ?`,
			definitions.ChargePaid, domain.PaidMethodFor(method), paidAt, paidAt, chargeID); err != nil {
			return domain.Payment{}, false, false, err
		}
		if _, err := transaction.Exec(`UPDATE payment_attempts SET status = ? WHERE id = ?`, definitions.AttemptPaid, attemptID); err != nil {
			return domain.Payment{}, false, false, err
		}
		paid := current
		paid.PaidCents = paid.AmountCents
		paid.PaidMethod, paid.PaidAt = domain.PaidMethodFor(method), paidAt
		if err := insertEvent(transaction, domain.PaidEvent(paid, collected)); err != nil {
			return domain.Payment{}, false, false, err
		}
	}
	if err := transaction.Commit(); err != nil {
		return domain.Payment{}, false, false, err
	}
	settled, found, err := repository.Find(chargeID)
	return settled, found, false, err
}

func insertWebhook(executor database.Executor, webhookID string) (bool, error) {
	res, err := executor.Exec(
		`INSERT OR IGNORE INTO pey_webhooks (webhook_id, received_at) VALUES (?, ?)`,
		webhookID, time.Now().UTC().Format(time.RFC3339Nano),
	)
	if err != nil {
		return false, err
	}
	affected, err := res.RowsAffected()
	if err != nil {
		return false, err
	}
	return affected == 0, nil
}

// SavePoster guarda el QR fijo. Repetir el mismo id de Pey no crea otra fila.
func (repository *SQLiteRepository) SavePoster(poster domain.Poster) error {
	if poster.PeyID == "" || poster.VendorID == "" {
		return errRejected
	}
	_, err := repository.db.Exec(`INSERT OR IGNORE INTO poster_qrs (pey_id, vendor_id, concept, qr_string, bank_account_id, created_at)
		VALUES (?, ?, ?, ?, ?, ?)`,
		poster.PeyID, poster.VendorID, poster.Concept, poster.QRString, poster.BankAccountID, poster.CreatedAt)
	return err
}

// FindPoster busca el cartel por el id de Pey.
func (repository *SQLiteRepository) FindPoster(peyID string) (domain.Poster, bool, error) {
	var poster domain.Poster
	err := repository.db.QueryRow(`SELECT vendor_id, pey_id, concept, qr_string, bank_account_id, created_at FROM poster_qrs WHERE pey_id = ?`, peyID).
		Scan(&poster.VendorID, &poster.PeyID, &poster.Concept, &poster.QRString, &poster.BankAccountID, &poster.CreatedAt)
	if errors.Is(err, sql.ErrNoRows) {
		return domain.Poster{}, false, nil
	}
	if err != nil {
		return domain.Poster{}, false, err
	}
	return poster, true, nil
}

// CreatePosterPayment registra el webhook y un cobro de mostrador ya pagado en la misma transacción.
func (repository *SQLiteRepository) CreatePosterPayment(webhookID string, poster domain.Poster, amountCents int64, paidAt string) (domain.Payment, bool, error) {
	payment, err := paidFromPoster(poster, amountCents, paidAt)
	if err != nil {
		return domain.Payment{}, false, err
	}
	transaction, err := repository.db.Begin()
	if err != nil {
		return domain.Payment{}, false, err
	}
	defer func() { _ = transaction.Rollback() }()
	if webhookID != "" {
		duplicate, err := insertWebhook(transaction, webhookID)
		if err != nil {
			return domain.Payment{}, false, err
		}
		if duplicate {
			return domain.Payment{}, true, nil
		}
	}
	if _, err := transaction.Exec(`INSERT INTO payments (
		id, vendor_id, client_id, client_name, client_phone, client_email, concept, amount_cents, paid_cents, due_date,
		status, version, paid_method, paid_at, cancelled_at, reminder_count, last_reminder_at, created_at, updated_at
	) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, NULL, ?, ?, ?, ?, '', 0, '', ?, ?)`,
		payment.ID, payment.VendorID, payment.ClientID, payment.ClientName, payment.ClientPhone, payment.ClientEmail,
		payment.Concept, payment.AmountCents, payment.PaidCents, payment.Status, payment.Version, payment.PaidMethod,
		payment.PaidAt, payment.CreatedAt, payment.UpdatedAt); err != nil {
		return domain.Payment{}, false, err
	}
	if err := insertAttempt(transaction, payment.Attempt); err != nil {
		return domain.Payment{}, false, err
	}
	if err := insertEvent(transaction, domain.CreatedEvent(payment)); err != nil {
		return domain.Payment{}, false, err
	}
	if err := insertEvent(transaction, domain.PaidEvent(payment, amountCents)); err != nil {
		return domain.Payment{}, false, err
	}
	if err := transaction.Commit(); err != nil {
		return domain.Payment{}, false, err
	}
	return payment, false, nil
}

// RecordWebhook inserta webhook_id para garantizar idempotencia de eventos que no liquidan.
func (repository *SQLiteRepository) RecordWebhook(webhookID string) (bool, error) {
	if webhookID == "" {
		return false, nil
	}
	return insertWebhook(repository.db, webhookID)
}

// Apply guarda el cambio y su evento solo si el cobro sigue en la versión esperada.
func (repository *SQLiteRepository) Apply(change domain.Change) (domain.Payment, error) {
	change, err := prepareChange(change)
	if err != nil {
		return domain.Payment{}, err
	}
	next := change.Payment
	var due any
	if next.DueDate != "" {
		due = next.DueDate
	}
	var paidAt any
	if next.PaidAt != "" {
		paidAt = next.PaidAt
	}
	transaction, err := repository.db.Begin()
	if err != nil {
		return domain.Payment{}, err
	}
	defer func() { _ = transaction.Rollback() }()
	tags, err := encodeTags(next.Tags)
	if err != nil {
		return domain.Payment{}, err
	}
	result, err := transaction.Exec(`UPDATE payments SET concept = ?, amount_cents = ?, paid_cents = ?, note = ?, tags = ?, due_date = ?, status = ?, version = ?,
		paid_method = ?, paid_at = ?, cancelled_at = ?, reminder_count = ?, last_reminder_at = ?, updated_at = ?
		WHERE id = ? AND version = ?`,
		next.Concept, next.AmountCents, next.PaidCents, next.Note, tags, due, next.Status, next.Version, next.PaidMethod, paidAt, next.CancelledAt,
		next.ReminderCount, next.LastReminderAt, next.UpdatedAt, next.ID, change.ExpectedVersion)
	if err != nil {
		return domain.Payment{}, err
	}
	if rows, err := result.RowsAffected(); err != nil {
		return domain.Payment{}, err
	} else if rows == 0 {
		return domain.Payment{}, repository.missingOrConflict(transaction, next.ID)
	}
	if change.NewAttempt {
		if _, err := transaction.Exec(`UPDATE payment_attempts SET status = ? WHERE payment_id = ? AND status = ?`,
			definitions.AttemptSuperseded, next.ID, definitions.AttemptActive); err != nil {
			return domain.Payment{}, err
		}
		if err := insertAttempt(transaction, next.Attempt); err != nil {
			return domain.Payment{}, err
		}
	} else if next.Attempt.ID != "" {
		if _, err := transaction.Exec(`UPDATE payment_attempts SET status = ? WHERE id = ? AND payment_id = ?`,
			next.Attempt.Status, next.Attempt.ID, next.ID); err != nil {
			return domain.Payment{}, err
		}
	}
	if err := insertEvent(transaction, change.Event); err != nil {
		return domain.Payment{}, err
	}
	if err := transaction.Commit(); err != nil {
		return domain.Payment{}, err
	}
	saved, found, err := repository.Find(next.ID)
	if err == nil && !found {
		err = domain.ErrPaymentNotFound
	}
	return saved, err
}

func (repository *SQLiteRepository) missingOrConflict(executor database.Executor, id string) error {
	var exists int
	err := executor.QueryRow(`SELECT 1 FROM payments WHERE id = ?`, id).Scan(&exists)
	if errors.Is(err, sql.ErrNoRows) {
		return domain.ErrPaymentNotFound
	}
	if err != nil {
		return err
	}
	return domain.ErrVersionConflict
}

func insertEvent(executor database.Executor, event domain.Event) error {
	event, err := prepareEvent(event)
	if err != nil {
		return err
	}
	_, err = executor.Exec(`INSERT INTO payment_events (id, payment_id, vendor_id, type, amount_cents, method, fields, at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?)`,
		event.ID, event.PaymentID, event.VendorID, event.Type, event.AmountCents, event.Method, joinFields(event.Fields), event.At)
	return err
}

const eventColumns = `id, payment_id, vendor_id, type, amount_cents, method, fields, at`

// EventsByVendor devuelve la bitácora del vendedor, más recientes primero, después de cursor.
func (repository *SQLiteRepository) EventsByVendor(vendorID string, after domain.EventCursor, limit int) ([]domain.Event, error) {
	rows, err := repository.db.Query(`SELECT `+eventColumns+` FROM payment_events
		WHERE vendor_id = ? AND (? = '' OR at < ? OR (at = ? AND id < ?))
		ORDER BY at DESC, id DESC LIMIT ?`,
		vendorID, after.At, after.At, after.At, after.ID, limit)
	if err != nil {
		return nil, err
	}
	return scanEvents(rows)
}

// EventsByPayment devuelve la bitácora de un cobro, más recientes primero.
func (repository *SQLiteRepository) EventsByPayment(paymentID string) ([]domain.Event, error) {
	rows, err := repository.db.Query(`SELECT `+eventColumns+` FROM payment_events WHERE payment_id = ? ORDER BY at DESC, id DESC`, paymentID)
	if err != nil {
		return nil, err
	}
	return scanEvents(rows)
}

// DeleteByVendor borra cobros, intentos, carteles QR y bitácora del vendedor. pey_webhooks se conserva.
func (repository *SQLiteRepository) DeleteByVendor(vendorID string) error {
	if vendorID == "" {
		return nil
	}
	transaction, err := repository.db.Begin()
	if err != nil {
		return err
	}
	defer func() { _ = transaction.Rollback() }()
	if _, err := transaction.Exec(`DELETE FROM payment_attempts WHERE payment_id IN (SELECT id FROM payments WHERE vendor_id = ?)`, vendorID); err != nil {
		return err
	}
	if _, err := transaction.Exec(`DELETE FROM payment_events WHERE vendor_id = ?`, vendorID); err != nil {
		return err
	}
	if _, err := transaction.Exec(`DELETE FROM payments WHERE vendor_id = ?`, vendorID); err != nil {
		return err
	}
	if _, err := transaction.Exec(`DELETE FROM poster_qrs WHERE vendor_id = ?`, vendorID); err != nil {
		return err
	}
	return transaction.Commit()
}

func scanEvents(rows *sql.Rows) ([]domain.Event, error) {
	defer rows.Close()
	events := make([]domain.Event, 0)
	for rows.Next() {
		var event domain.Event
		var fields string
		if err := rows.Scan(&event.ID, &event.PaymentID, &event.VendorID, &event.Type, &event.AmountCents, &event.Method, &fields, &event.At); err != nil {
			return nil, err
		}
		event.Fields = splitFields(fields)
		events = append(events, event)
	}
	return events, rows.Err()
}
