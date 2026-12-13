package domain

import (
	"contractors-platform/backend/internal/modules/payments/definitions"
	"encoding/json"
)

// Encode arma la ruta y el cuerpo de Pey para el intento de ese cobro.
func Encode(payment Payment, attempt Attempt, links Links) (string, []byte, bool) {
	metadata := map[string]string{
		definitions.PeyMetadataPaymentID: payment.ID,
		definitions.PeyMetadataConcept:   payment.Concept,
	}
	amount := float64(payment.AmountCents) / 100
	switch attempt.Method {
	case definitions.MethodPaymentLink:
		if !httpsURL(links.Success) || !httpsURL(links.Back) {
			return "", nil, false
		}
		body, err := json.Marshal(map[string]any{
			definitions.PeyAmount:          amount,
			definitions.PeySuccessURL:      links.Success,
			definitions.PeyBackURL:         links.Back,
			definitions.PeyClientReference: payment.ID,
			definitions.PeyMetadata:        metadata,
		})
		if err != nil {
			return "", nil, false
		}
		return definitions.PeyPathPaymentLink, body, true
	case definitions.MethodCodiQR:
		if attempt.BankAccountID == "" {
			return "", nil, false
		}
		body, err := json.Marshal(map[string]any{
			definitions.PeyAmount:        amount,
			definitions.PeyConcept:       payment.Concept,
			definitions.PeyExpiration:    definitions.QRExpirationSeconds,
			definitions.PeyBankAccountID: attempt.BankAccountID,
			definitions.PeyMetadata:      metadata,
		})
		if err != nil {
			return "", nil, false
		}
		return definitions.PeyPathCodiQR, body, true
	case definitions.MethodCodiPush:
		phone, ok := pushPhone(payment.ClientPhone)
		if !ok || attempt.BankAccountID == "" || payment.AmountCents > definitions.PushMaxCents {
			return "", nil, false
		}
		body, err := json.Marshal(map[string]any{
			definitions.PeyAmount:        amount,
			definitions.PeyPhoneNumber:   phone,
			definitions.PeyConcept:       payment.Concept,
			definitions.PeyBankAccountID: attempt.BankAccountID,
			definitions.PeyExpiration:    definitions.PushExpirationSeconds,
			definitions.PeyMetadata:      metadata,
		})
		if err != nil {
			return "", nil, false
		}
		return definitions.PeyPathCodiPush, body, true
	default:
		return "", nil, false
	}
}

// EncodePosterQR arma el cuerpo de Pey para un QR CoDi fijo de monto abierto (amount=0, expiration=0)
// dirigido directamente a la cuenta bancaria activa del negocio.
func EncodePosterQR(vendorID, bankAccountID, concept string) (string, []byte, bool) {
	if bankAccountID == "" {
		return "", nil, false
	}
	body, err := json.Marshal(map[string]any{
		definitions.PeyAmount:        0,
		definitions.PeyConcept:       concept,
		definitions.PeyExpiration:    0,
		definitions.PeyBankAccountID: bankAccountID,
		definitions.PeyMetadata: map[string]string{
			"vendorId": vendorID,
			"type":     "poster_static_qr",
		},
	})
	if err != nil {
		return "", nil, false
	}
	return definitions.PeyPathCodiQR, body, true
}

// Decode lee la respuesta de Pey según el método.
func Decode(method string, payload []byte) (Result, bool) {
	var body map[string]any
	if err := json.Unmarshal(payload, &body); err != nil {
		return Result{}, false
	}
	if method == definitions.MethodCodiPush {
		id, _ := body[definitions.PeyTransactionID].(string)
		if id == "" {
			return Result{}, false
		}
		return Result{PeyID: id}, true
	}
	id, _ := body[definitions.PeyID].(string)
	if id == "" {
		return Result{}, false
	}
	switch method {
	case definitions.MethodPaymentLink:
		link, _ := body[definitions.PeyURL].(string)
		if link == "" {
			return Result{}, false
		}
		return Result{PeyID: id, LinkURL: link}, true
	case definitions.MethodCodiQR:
		qr, _ := body[definitions.PeyQRString].(string)
		if qr == "" {
			return Result{}, false
		}
		image, _ := body[definitions.PeyQRImage].(string)
		return Result{PeyID: id, QR: qr, Image: image}, true
	default:
		return Result{}, false
	}
}
