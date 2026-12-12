package infrastructure

import (
	"contractors-platform/backend/internal/modules/clients/domain"
	"contractors-platform/backend/internal/platform/database"
	"database/sql"
	"errors"
	"time"
)

func clientSchema() []string {
	return []string{
		`CREATE TABLE IF NOT EXISTS clients (
			id              TEXT PRIMARY KEY,
			vendor_id       TEXT NOT NULL,
			entity_type     TEXT NOT NULL DEFAULT 'individual',
			name            TEXT NOT NULL,
			phone           TEXT NOT NULL,
			email           TEXT NOT NULL,
			legal_name      TEXT NOT NULL DEFAULT '',
			trade_name      TEXT NOT NULL DEFAULT '',
			rfc             TEXT NOT NULL DEFAULT '',
			activity        TEXT NOT NULL DEFAULT '',
			tax_regime      TEXT NOT NULL DEFAULT '',
			fiscal_address  TEXT NOT NULL DEFAULT '',
			phone_key       TEXT NOT NULL DEFAULT '',
			created_at      TEXT NOT NULL DEFAULT (strftime('%Y-%m-%dT%H:%M:%fZ', 'now')),
			updated_at      TEXT NOT NULL DEFAULT '')`,
		`CREATE INDEX IF NOT EXISTS clients_vendor_id ON clients(vendor_id)`,
	}
}

// SQLiteRepository guarda cada cliente en clients.db.
type SQLiteRepository struct {
	db *sql.DB
}

// NewSQLiteRepository crea la tabla y completa las columnas que falten en un archivo anterior.
func NewSQLiteRepository(db *sql.DB) (*SQLiteRepository, error) {
	if err := database.Migrate(db, migrationModule, clientMigrations()); err != nil {
		return nil, err
	}
	return &SQLiteRepository{db: db}, nil
}

const migrationModule = "clients"

// clientMigrations es el historial del esquema de clientes. La versión 1 recoge el esquema
// previo a las migraciones y es idempotente, así que las bases ya existentes convergen.
func clientMigrations() []database.Migration {
	return []database.Migration{
		{
			Version:    1,
			Name:       "baseline",
			Statements: clientSchema(),
			Apply: func(executor database.Executor) error {
				for _, column := range [][2]string{
					{"entity_type", "TEXT NOT NULL DEFAULT 'individual'"},
					{"legal_name", "TEXT NOT NULL DEFAULT ''"},
					{"trade_name", "TEXT NOT NULL DEFAULT ''"},
					{"rfc", "TEXT NOT NULL DEFAULT ''"},
					{"activity", "TEXT NOT NULL DEFAULT ''"},
					{"tax_regime", "TEXT NOT NULL DEFAULT ''"},
					{"fiscal_address", "TEXT NOT NULL DEFAULT ''"},
					{"phone_key", "TEXT NOT NULL DEFAULT ''"},
					{"updated_at", "TEXT NOT NULL DEFAULT ''"},
				} {
					if err := database.AddColumnIfMissing(executor, "clients", column[0], column[1]); err != nil {
						return err
					}
				}
				if err := backfillKeys(executor); err != nil {
					return err
				}
				_, err := executor.Exec(`CREATE UNIQUE INDEX IF NOT EXISTS clients_vendor_phone_key ON clients(vendor_id, phone_key) WHERE phone_key <> ''`)
				return err
			},
		},
		{
			Version:    2,
			Name:       "archived_at",
			Statements: []string{`ALTER TABLE clients ADD COLUMN archived_at TEXT NOT NULL DEFAULT ''`},
		},
	}
}

func backfillKeys(db database.Executor) error {
	rows, err := db.Query(`SELECT id, phone, created_at, phone_key, updated_at FROM clients`)
	if err != nil {
		return err
	}
	defer rows.Close()
	type row struct{ id, phone, createdAt, phoneKey, updatedAt string }
	var pending []row
	for rows.Next() {
		var item row
		if err := rows.Scan(&item.id, &item.phone, &item.createdAt, &item.phoneKey, &item.updatedAt); err != nil {
			return err
		}
		pending = append(pending, item)
	}
	if err := rows.Err(); err != nil {
		return err
	}
	for _, item := range pending {
		phoneKey := item.phoneKey
		if phoneKey == "" {
			phoneKey = domain.PhoneKey(item.phone)
		}
		updatedAt := item.updatedAt
		if updatedAt == "" {
			updatedAt = item.createdAt
		}
		if phoneKey == item.phoneKey && updatedAt == item.updatedAt {
			continue
		}
		if _, err := db.Exec(`UPDATE clients SET phone_key = ?, updated_at = ? WHERE id = ?`, phoneKey, updatedAt, item.id); err != nil {
			return err
		}
	}
	return nil
}

// Save inserta el cliente si el contrato y el teléfono lo permiten.
func (repository *SQLiteRepository) Save(client domain.Client) (domain.Client, error) {
	if fieldErrors := domain.Allow(client); len(fieldErrors) > 0 {
		return domain.Client{}, errRejected
	}
	if taken, err := repository.phoneTaken(client.VendorID, client.PhoneKey, ""); err != nil {
		return domain.Client{}, err
	} else if taken {
		return domain.Client{}, domain.ErrPhoneTaken
	}
	var err error
	client.ID, err = newID()
	if err != nil {
		return domain.Client{}, err
	}
	now := time.Now().UTC().Format(time.RFC3339Nano)
	client.CreatedAt = now
	client.UpdatedAt = now
	_, err = repository.db.Exec(`INSERT INTO clients (
		id, vendor_id, entity_type, name, phone, email, legal_name, trade_name, rfc, activity, tax_regime, fiscal_address, phone_key, created_at, updated_at
	) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		client.ID, client.VendorID, client.EntityType, client.Name, client.Phone, client.Email,
		client.LegalName, client.TradeName, client.RFC, client.Activity, client.TaxRegime, client.FiscalAddress,
		client.PhoneKey, client.CreatedAt, client.UpdatedAt)
	if err != nil {
		return domain.Client{}, err
	}
	return client, nil
}

// Update reemplaza el perfil editable.
func (repository *SQLiteRepository) Update(client domain.Client) (domain.Client, error) {
	if fieldErrors := domain.Allow(client); len(fieldErrors) > 0 {
		return domain.Client{}, errRejected
	}
	current, found, err := repository.Find(client.VendorID, client.ID)
	if err != nil {
		return domain.Client{}, err
	}
	if !found {
		return domain.Client{}, domain.ErrClientNotFound
	}
	if taken, err := repository.phoneTaken(client.VendorID, client.PhoneKey, client.ID); err != nil {
		return domain.Client{}, err
	} else if taken {
		return domain.Client{}, domain.ErrPhoneTaken
	}
	client.CreatedAt = current.CreatedAt
	client.ArchivedAt = current.ArchivedAt
	client.UpdatedAt = time.Now().UTC().Format(time.RFC3339Nano)
	result, err := repository.db.Exec(`UPDATE clients SET entity_type = ?, name = ?, phone = ?, email = ?, legal_name = ?, trade_name = ?, rfc = ?, activity = ?, tax_regime = ?, fiscal_address = ?, phone_key = ?, updated_at = ? WHERE id = ? AND vendor_id = ?`,
		client.EntityType, client.Name, client.Phone, client.Email, client.LegalName, client.TradeName, client.RFC, client.Activity, client.TaxRegime, client.FiscalAddress, client.PhoneKey, client.UpdatedAt, client.ID, client.VendorID)
	if err != nil {
		return domain.Client{}, err
	}
	rows, err := result.RowsAffected()
	if err != nil {
		return domain.Client{}, err
	}
	if rows == 0 {
		return domain.Client{}, domain.ErrClientNotFound
	}
	return client, nil
}

// List devuelve los clientes del vendedor, del más antiguo al más nuevo.
func (repository *SQLiteRepository) List(vendorID string) ([]domain.Client, error) {
	rows, err := repository.db.Query(`SELECT id, vendor_id, entity_type, name, phone, email, legal_name, trade_name, rfc, activity, tax_regime, fiscal_address, phone_key, created_at, updated_at, archived_at FROM clients WHERE vendor_id = ? ORDER BY created_at, id`, vendorID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var clients []domain.Client
	for rows.Next() {
		client, err := scanClient(rows)
		if err != nil {
			return nil, err
		}
		clients = append(clients, client)
	}
	return clients, rows.Err()
}

// Find busca un cliente de ese vendedor.
func (repository *SQLiteRepository) Find(vendorID, clientID string) (domain.Client, bool, error) {
	row := repository.db.QueryRow(`SELECT id, vendor_id, entity_type, name, phone, email, legal_name, trade_name, rfc, activity, tax_regime, fiscal_address, phone_key, created_at, updated_at, archived_at FROM clients WHERE vendor_id = ? AND id = ?`, vendorID, clientID)
	client, err := scanClient(row)
	if errors.Is(err, sql.ErrNoRows) {
		return domain.Client{}, false, nil
	}
	if err != nil {
		return domain.Client{}, false, err
	}
	return client, true, nil
}

type scanner interface {
	Scan(dest ...any) error
}

func scanClient(row scanner) (domain.Client, error) {
	var client domain.Client
	err := row.Scan(&client.ID, &client.VendorID, &client.EntityType, &client.Name, &client.Phone, &client.Email,
		&client.LegalName, &client.TradeName, &client.RFC, &client.Activity, &client.TaxRegime, &client.FiscalAddress,
		&client.PhoneKey, &client.CreatedAt, &client.UpdatedAt, &client.ArchivedAt)
	return client, err
}

func (repository *SQLiteRepository) phoneTaken(vendorID, phoneKey, exceptID string) (bool, error) {
	if phoneKey == "" {
		return false, nil
	}
	var id string
	err := repository.db.QueryRow(`SELECT id FROM clients WHERE vendor_id = ? AND phone_key = ? AND id <> ? LIMIT 1`, vendorID, phoneKey, exceptID).Scan(&id)
	if errors.Is(err, sql.ErrNoRows) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	return true, nil
}

// DeleteByVendor elimina todos los clientes de ese vendedor.
func (repository *SQLiteRepository) DeleteByVendor(vendorID string) error {
	_, err := repository.db.Exec(`DELETE FROM clients WHERE vendor_id = ?`, vendorID)
	return err
}

// SetArchived guarda archivedAt ("" = activo).
func (repository *SQLiteRepository) SetArchived(vendorID, clientID, archivedAt string) (domain.Client, error) {
	updatedAt := time.Now().UTC().Format(time.RFC3339Nano)
	result, err := repository.db.Exec(`UPDATE clients SET archived_at = ?, updated_at = ? WHERE id = ? AND vendor_id = ?`,
		archivedAt, updatedAt, clientID, vendorID)
	if err != nil {
		return domain.Client{}, err
	}
	if rows, err := result.RowsAffected(); err != nil {
		return domain.Client{}, err
	} else if rows == 0 {
		return domain.Client{}, domain.ErrClientNotFound
	}
	client, found, err := repository.Find(vendorID, clientID)
	if err != nil {
		return domain.Client{}, err
	}
	if !found {
		return domain.Client{}, domain.ErrClientNotFound
	}
	return client, nil
}
