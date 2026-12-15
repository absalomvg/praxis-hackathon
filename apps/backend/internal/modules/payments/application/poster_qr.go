package application

import (
	"context"
	"contractors-platform/backend/internal/modules/payments/definitions"
	"contractors-platform/backend/internal/modules/payments/domain"
	"log"
	"strings"
	"time"
	"unicode/utf8"
)

// PosterQRRequest pide generar un QR CoDi fijo (monto abierto, sin vencimiento) para cartel impreso.
type PosterQRRequest struct {
	VendorID string `json:"vendorId"`
	Concept  string `json:"concept,omitempty"`
}

// PosterQRView es la respuesta pública del QR fijo generado por Pey.
type PosterQRView struct {
	ID       string `json:"id"`
	QRString string `json:"qrString"`
	QRImage  string `json:"qrImage,omitempty"`
	Concept  string `json:"concept"`
}

// CreatePosterQR genera un QR CoDi de monto abierto (amount=0, expiration=0) directo a la CLABE activa.
type CreatePosterQR struct {
	vendors    domain.VendorSource
	collector  domain.Collector
	repository domain.Repository
}

// NewCreatePosterQR prepara el acto de creación de QR fijo para cartel.
func NewCreatePosterQR(vendors domain.VendorSource, collector domain.Collector, repository domain.Repository) *CreatePosterQR {
	return &CreatePosterQR{vendors: vendors, collector: collector, repository: repository}
}

// Create valida que la cuenta bancaria esté activa y solicita a Pey el QR fijo de monto abierto.
func (act *CreatePosterQR) Create(ctx context.Context, input PosterQRRequest) (PosterQRView, map[string]string, error) {
	vendorID := strings.TrimSpace(input.VendorID)
	account, found, err := act.vendors.Account(vendorID)
	if err != nil {
		return PosterQRView{}, nil, err
	}
	if !found {
		return PosterQRView{}, nil, domain.ErrVendorNotFound
	}
	if account.BankAccountID == "" || account.CodiStatus != definitions.CodiActive {
		return PosterQRView{}, map[string]string{"bankAccount": domain.AccountMessage()}, nil
	}

	concept := strings.TrimSpace(input.Concept)
	if concept == "" {
		concept = "Pago en mostrador"
	}
	if utf8.RuneCountInString(concept) > definitions.ConceptMaxRunes {
		runes := []rune(concept)
		concept = string(runes[:definitions.ConceptMaxRunes])
	}

	path, body, ok := domain.EncodePosterQR(vendorID, account.BankAccountID, concept)
	if !ok {
		return PosterQRView{}, map[string]string{"bankAccount": domain.AccountMessage()}, nil
	}
	response, err := act.collector.Collect(ctx, path, body)
	if err != nil {
		log.Printf("payments: poster qr %s: %v", vendorID, err)
		return PosterQRView{}, nil, domain.ErrCollector
	}
	result, ok := domain.Decode(definitions.MethodCodiQR, response)
	if !ok {
		log.Printf("payments: poster qr %s: respuesta sin QR usable", vendorID)
		return PosterQRView{}, nil, domain.ErrCollector
	}
	if err := act.repository.SavePoster(domain.Poster{
		VendorID: vendorID, PeyID: result.PeyID, Concept: concept, QRString: result.QR,
		BankAccountID: account.BankAccountID, CreatedAt: time.Now().UTC().Format(time.RFC3339Nano),
	}); err != nil {
		log.Printf("payments: poster qr %s: no se guardó el id de Pey", vendorID)
		return PosterQRView{}, nil, err
	}
	return PosterQRView{
		ID:       result.PeyID,
		QRString: result.QR,
		QRImage:  result.Image,
		Concept:  concept,
	}, nil, nil
}
