package infrastructure

import (
	"contractors-platform/backend/internal/modules/payments/definitions"
	"contractors-platform/backend/internal/platform/database"
	"strconv"
)

const migrationModule = "payments"

// paymentMigrations es el historial del esquema de cobros. Cada versión corre una sola vez.
func paymentMigrations() []database.Migration {
	return []database.Migration{
		{
			// Esquema previo a las migraciones; idempotente para bases ya existentes.
			Version:    1,
			Name:       "baseline",
			Statements: baselineSchema(),
			Apply: func(executor database.Executor) error {
				return database.AddColumnIfMissing(executor, "payments", "client_id", "TEXT NOT NULL DEFAULT ''")
			},
		},
		{
			// El cobro (la deuda) se separa de sus intentos en Pey.
			Version:    2,
			Name:       "charges_and_attempts",
			Statements: chargesAndAttempts(),
		},
		{
			// Bitácora de cobros; se reconstruye la historia de los cobros existentes.
			Version:    3,
			Name:       "payment_events",
			Statements: paymentEvents(),
		},
		{
			Version: 4,
			Name:    "notes_tags_paid_cents",
			Statements: []string{
				`ALTER TABLE payments ADD COLUMN note TEXT NOT NULL DEFAULT ''`,
				`ALTER TABLE payments ADD COLUMN tags TEXT NOT NULL DEFAULT '[]'`,
				`ALTER TABLE payments ADD COLUMN paid_cents INTEGER NOT NULL DEFAULT 0`,
				`UPDATE payments SET paid_cents = amount_cents WHERE status = '` + definitions.ChargePaid + `'`,
			},
		},
		{
			Version: 5,
			Name:    "poster_qrs",
			Statements: []string{
				`CREATE TABLE poster_qrs (
					pey_id TEXT PRIMARY KEY,
					vendor_id TEXT NOT NULL,
					concept TEXT NOT NULL,
					qr_string TEXT NOT NULL,
					bank_account_id TEXT NOT NULL,
					created_at TEXT NOT NULL)`,
				`CREATE INDEX poster_qrs_vendor ON poster_qrs(vendor_id)`,
			},
		},
	}
}

func baselineSchema() []string {
	return []string{
		`CREATE TABLE IF NOT EXISTS payments (
			id               TEXT PRIMARY KEY,
			vendor_id        TEXT NOT NULL,
			bank_account_id  TEXT NOT NULL,
			client_id        TEXT NOT NULL DEFAULT '',
			client_name      TEXT NOT NULL,
			client_phone     TEXT NOT NULL DEFAULT '',
			client_email     TEXT NOT NULL DEFAULT '',
			concept          TEXT NOT NULL,
			amount_cents     INTEGER NOT NULL,
			due_date         TEXT,
			method           TEXT NOT NULL,
			status           TEXT NOT NULL,
			pey_id           TEXT NOT NULL,
			payment_link_url TEXT NOT NULL DEFAULT '',
			codi_qr_string   TEXT NOT NULL DEFAULT '',
			codi_qr_image    TEXT NOT NULL DEFAULT '',
			reminder_count   INTEGER NOT NULL DEFAULT 0,
			created_at       TEXT NOT NULL,
			settled_at       TEXT)`,
		`CREATE TABLE IF NOT EXISTS pey_webhooks (
			webhook_id  TEXT PRIMARY KEY,
			received_at TEXT NOT NULL)`,
	}
}

// chargesAndAttempts mueve lo que pertenece a Pey (método, cuenta, id, enlace, QR) a
// payment_attempts, convierte cada cobro existente en cobro + 1 intento, y agrega al cobro
// su versión y los datos de pago, cancelación y recordatorios.
func chargesAndAttempts() []string {
	return []string{
		`CREATE TABLE payment_attempts (
			id               TEXT PRIMARY KEY,
			payment_id       TEXT NOT NULL,
			method           TEXT NOT NULL,
			bank_account_id  TEXT NOT NULL,
			pey_id           TEXT NOT NULL,
			payment_link_url TEXT NOT NULL DEFAULT '',
			codi_qr_string   TEXT NOT NULL DEFAULT '',
			codi_qr_image    TEXT NOT NULL DEFAULT '',
			status           TEXT NOT NULL,
			expires_at       TEXT NOT NULL DEFAULT '',
			created_at       TEXT NOT NULL)`,
		`CREATE INDEX payment_attempts_payment ON payment_attempts(payment_id, created_at)`,
		`CREATE INDEX payment_attempts_pey ON payment_attempts(pey_id) WHERE pey_id <> ''`,
		`INSERT INTO payment_attempts (id, payment_id, method, bank_account_id, pey_id, payment_link_url,
			codi_qr_string, codi_qr_image, status, expires_at, created_at)
		SELECT id || '-a1', id, method, bank_account_id, pey_id, payment_link_url, codi_qr_string, codi_qr_image,
			CASE status WHEN 'SETTLED' THEN '` + definitions.AttemptPaid + `' ELSE '` + definitions.AttemptActive + `' END,
			CASE method
				WHEN '` + definitions.MethodCodiQR + `' THEN strftime('%Y-%m-%dT%H:%M:%fZ', created_at, '+` + strconv.Itoa(definitions.QRExpirationSeconds) + ` seconds')
				WHEN '` + definitions.MethodCodiPush + `' THEN strftime('%Y-%m-%dT%H:%M:%fZ', created_at, '+` + strconv.Itoa(definitions.PushExpirationSeconds) + ` seconds')
				ELSE '' END,
			created_at
		FROM payments`,
		`ALTER TABLE payments ADD COLUMN version INTEGER NOT NULL DEFAULT 1`,
		`ALTER TABLE payments ADD COLUMN paid_method TEXT NOT NULL DEFAULT ''`,
		`ALTER TABLE payments ADD COLUMN cancelled_at TEXT NOT NULL DEFAULT ''`,
		`ALTER TABLE payments ADD COLUMN last_reminder_at TEXT NOT NULL DEFAULT ''`,
		`ALTER TABLE payments ADD COLUMN updated_at TEXT NOT NULL DEFAULT ''`,
		`UPDATE payments SET paid_method = CASE method WHEN '` + definitions.MethodPaymentLink + `' THEN '` + definitions.PaidCard + `' ELSE '` + definitions.PaidCodi + `' END
			WHERE status = 'SETTLED'`,
		`UPDATE payments SET
			status = CASE status WHEN 'SETTLED' THEN '` + definitions.ChargePaid + `' WHEN 'CANCELLED' THEN '` + definitions.ChargeCancelled + `' ELSE '` + definitions.ChargePending + `' END,
			updated_at = COALESCE(settled_at, created_at)`,
		`ALTER TABLE payments RENAME COLUMN settled_at TO paid_at`,
		`ALTER TABLE payments DROP COLUMN method`,
		`ALTER TABLE payments DROP COLUMN bank_account_id`,
		`ALTER TABLE payments DROP COLUMN pey_id`,
		`ALTER TABLE payments DROP COLUMN payment_link_url`,
		`ALTER TABLE payments DROP COLUMN codi_qr_string`,
		`ALTER TABLE payments DROP COLUMN codi_qr_image`,
		`CREATE INDEX IF NOT EXISTS payments_vendor ON payments(vendor_id, created_at)`,
	}
}

// paymentEvents crea la bitácora y registra, para cada cobro existente, su creación y su pago.
func paymentEvents() []string {
	return []string{
		`CREATE TABLE payment_events (
			id           TEXT PRIMARY KEY,
			payment_id   TEXT NOT NULL,
			vendor_id    TEXT NOT NULL,
			type         TEXT NOT NULL,
			amount_cents INTEGER NOT NULL,
			method       TEXT NOT NULL DEFAULT '',
			fields       TEXT NOT NULL DEFAULT '',
			at           TEXT NOT NULL)`,
		`CREATE INDEX payment_events_vendor ON payment_events(vendor_id, at, id)`,
		`CREATE INDEX payment_events_payment ON payment_events(payment_id, at, id)`,
		`INSERT INTO payment_events (id, payment_id, vendor_id, type, amount_cents, method, at)
		SELECT p.id || '-created', p.id, p.vendor_id, '` + definitions.EventChargeCreated + `', p.amount_cents,
			COALESCE((SELECT method FROM payment_attempts WHERE payment_id = p.id ORDER BY created_at, rowid LIMIT 1), ''),
			p.created_at
		FROM payments p`,
		`INSERT INTO payment_events (id, payment_id, vendor_id, type, amount_cents, method, at)
		SELECT id || '-paid', id, vendor_id, '` + definitions.EventPaymentReceived + `', amount_cents, paid_method, paid_at
		FROM payments WHERE status = '` + definitions.ChargePaid + `' AND paid_at IS NOT NULL`,
	}
}
