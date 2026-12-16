package presentation

import (
	"bytes"
	"context"
	"contractors-platform/backend/internal/modules/payments/domain"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"io"
	"log"
	"math"
	"net/http"
	"sort"
	"strconv"
	"strings"
	"time"
)

// BankAccountUpdater actualiza el estatus CoDi de una cuenta bancaria cuando Pey envía
// el evento bank.account.updated. Nunca debe loguear ni exponer la CLABE del payload.
type BankAccountUpdater func(ctx context.Context, bankAccountID, codiStatus string) (bool, error)

type peyWebhookEnvelope struct {
	Type              string            `json:"type"`
	Status            string            `json:"status"`
	ID                string            `json:"id"`
	CodiQRID          string            `json:"codiQrId"`
	TransactionID     string            `json:"transactionId"`
	PaymentLinkID     string            `json:"paymentLinkId"`
	ClientReferenceID string            `json:"clientReferenceId"`
	BankAccountID     string            `json:"bankAccountId"`
	CodiStatus        string            `json:"codiStatus"`
	Metadata          map[string]string `json:"metadata"`
	// Amount es el importe en pesos que Pey reporta. Ausente o cero no alcanza para un cartel.
	Amount any `json:"amount"`
}

// PeyWebhook recibe notificaciones firmadas (Standard Webhooks) de api.pey.mx
// y concilia cobros CoDi QR, CoDi Push, Payment Links y actualizaciones bank.account.updated
// de forma idempotente.
//
// Con secreto exige firma válida y webhook-timestamp dentro de la tolerancia. Si Pey está
// activo sin secreto responde 503 a todo: nadie puede marcar cobros como pagados sin firma.
func PeyWebhook(ledger domain.Repository, policy domain.WebhookPolicy, now func() time.Time, onBankUpdated ...BankAccountUpdater) http.HandlerFunc {
	if now == nil {
		now = time.Now
	}
	var bankUpdater BankAccountUpdater
	if len(onBankUpdated) > 0 {
		bankUpdater = onBankUpdated[0]
	}
	return func(writer http.ResponseWriter, request *http.Request) {
		if !policy.Accepting() {
			writeJSON(writer, http.StatusServiceUnavailable, map[string]string{"message": domain.WebhookUnavailableMessage()})
			return
		}
		request.Body = http.MaxBytesReader(writer, request.Body, 1<<20)
		rawBody, err := io.ReadAll(request.Body)
		if err != nil {
			writeJSON(writer, http.StatusBadRequest, map[string]string{"message": domain.WebhookReadMessage()})
			return
		}

		webhookID := strings.TrimSpace(request.Header.Get("webhook-id"))
		timestamp := strings.TrimSpace(request.Header.Get("webhook-timestamp"))
		signature := strings.TrimSpace(request.Header.Get("webhook-signature"))

		if policy.Signed() {
			if !verifyStandardWebhook(policy.Secret, webhookID, timestamp, rawBody, signature) {
				log.Printf("payments: webhook %s rejected: invalid signature", webhookID)
				writeJSON(writer, http.StatusUnauthorized, map[string]string{"message": domain.WebhookSignatureMessage()})
				return
			}
			if !domain.WebhookFresh(timestamp, now()) {
				log.Printf("payments: webhook %s rejected: stale timestamp", webhookID)
				writeJSON(writer, http.StatusUnauthorized, map[string]string{"message": domain.WebhookStaleMessage()})
				return
			}
		}

		event, keys, err := parsePeyWebhook(rawBody)
		if err != nil {
			log.Printf("payments: webhook %s invalid json: %v", webhookID, err)
			writeJSON(writer, http.StatusBadRequest, map[string]string{"message": domain.JSONMessage()})
			return
		}

		if event.Type == "bank.account.updated" && bankUpdater != nil {
			if ledger != nil && webhookID != "" {
				duplicate, err := ledger.RecordWebhook(webhookID)
				if err != nil {
					writeJSON(writer, http.StatusInternalServerError, map[string]string{"message": domain.SaveMessage()})
					return
				}
				if duplicate {
					writeJSON(writer, http.StatusOK, map[string]any{"status": "duplicate"})
					return
				}
			}
			updated, err := bankUpdater(request.Context(), strings.TrimSpace(event.BankAccountID), strings.TrimSpace(event.CodiStatus))
			if err != nil {
				writeJSON(writer, http.StatusInternalServerError, map[string]string{"message": domain.SaveMessage()})
				return
			}
			if !updated {
				writeJSON(writer, http.StatusOK, map[string]any{"status": "unmatched", "type": event.Type})
				return
			}
			writeJSON(writer, http.StatusOK, map[string]any{"status": "updated", "type": event.Type})
			return
		}

		if ledger == nil {
			writeJSON(writer, http.StatusOK, map[string]any{"status": "ignored"})
			return
		}

		peyRef, internalRef, shouldSettle := resolveSettlementTarget(event)
		if shouldSettle && event.Type == "codi.qr.payment_received" {
			poster, found, err := ledger.FindPoster(peyRef)
			if err != nil {
				writeJSON(writer, http.StatusInternalServerError, map[string]string{"message": domain.SaveMessage()})
				return
			}
			if found {
				cents, ok := pesosToCents(event.Amount)
				if !ok {
					log.Printf("payments: poster webhook %s has no usable amount", webhookID)
					recordWebhook(writer, ledger, webhookID, event.Type)
					return
				}
				settled, duplicate, err := ledger.CreatePosterPayment(webhookID, poster, cents, now().UTC().Format(time.RFC3339Nano))
				if err != nil {
					writeJSON(writer, http.StatusInternalServerError, map[string]string{"message": domain.SaveMessage()})
					return
				}
				if duplicate {
					writeJSON(writer, http.StatusOK, map[string]any{"status": "duplicate"})
					return
				}
				writeJSON(writer, http.StatusOK, map[string]any{"status": "settled", "paymentId": settled.ID})
				return
			}
		}
		if !shouldSettle {
			if webhookID != "" {
				duplicate, err := ledger.RecordWebhook(webhookID)
				if err != nil {
					writeJSON(writer, http.StatusInternalServerError, map[string]string{"message": domain.SaveMessage()})
					return
				}
				if duplicate {
					writeJSON(writer, http.StatusOK, map[string]any{"status": "duplicate"})
					return
				}
			}
			writeJSON(writer, http.StatusOK, map[string]any{"status": "acknowledged", "type": event.Type})
			return
		}

		settled, matched, duplicate, err := ledger.AcceptSettlement(webhookID, peyRef, internalRef, now().UTC().Format(time.RFC3339Nano))
		if err != nil {
			writeJSON(writer, http.StatusInternalServerError, map[string]string{"message": domain.SaveMessage()})
			return
		}
		if duplicate {
			writeJSON(writer, http.StatusOK, map[string]any{"status": "duplicate"})
			return
		}
		if !matched {
			log.Printf("payments: webhook %s type=%q unmatched keys=%v", webhookID, event.Type, keys)
			writeJSON(writer, http.StatusOK, map[string]any{"status": "unmatched", "type": event.Type})
			return
		}
		log.Printf("payments: webhook %s type=%q settled paymentId=%s", webhookID, event.Type, settled.ID)
		writeJSON(writer, http.StatusOK, map[string]any{"status": "settled", "paymentId": settled.ID})
	}
}

// parsePeyWebhook decodifica el cuerpo de forma tolerante para que campos extra,
// números en metadata o un objeto anidado `data` nunca provoquen un 400 tras validar firma.
func parsePeyWebhook(rawBody []byte) (peyWebhookEnvelope, []string, error) {
	decoder := json.NewDecoder(bytes.NewReader(rawBody))
	decoder.UseNumber()
	var top map[string]any
	if err := decoder.Decode(&top); err != nil {
		return peyWebhookEnvelope{}, nil, err
	}
	if top == nil {
		return peyWebhookEnvelope{}, nil, io.ErrUnexpectedEOF
	}
	nested, _ := top["data"].(map[string]any)
	pickString := func(names ...string) string {
		for _, source := range []map[string]any{top, nested} {
			if source == nil {
				continue
			}
			for _, name := range names {
				if value := coerceString(source[name]); value != "" {
					return value
				}
			}
		}
		return ""
	}
	amount := top["amount"]
	if amount == nil && nested != nil {
		amount = nested["amount"]
	}
	meta := parseMetadata(top["metadata"])
	if len(meta) == 0 && nested != nil {
		meta = parseMetadata(nested["metadata"])
	}
	keys := make([]string, 0, len(top))
	for k := range top {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	return peyWebhookEnvelope{
		Type:              pickString("type", "event"),
		Status:            pickString("status"),
		ID:                pickString("id"),
		CodiQRID:          pickString("codiQrId", "codi_qr_id"),
		TransactionID:     pickString("transactionId", "transaction_id"),
		PaymentLinkID:     pickString("paymentLinkId", "payment_link_id"),
		ClientReferenceID: pickString("clientReferenceId", "client_reference_id"),
		BankAccountID:     pickString("bankAccountId", "bank_account_id"),
		CodiStatus:        pickString("codiStatus", "codi_status"),
		Metadata:          meta,
		Amount:            amount,
	}, keys, nil
}

func coerceString(value any) string {
	switch typed := value.(type) {
	case string:
		return strings.TrimSpace(typed)
	case json.Number:
		return strings.TrimSpace(typed.String())
	case float64:
		return strconv.FormatFloat(typed, 'f', -1, 64)
	default:
		return ""
	}
}

func parseMetadata(raw any) map[string]string {
	switch typed := raw.(type) {
	case map[string]any:
		out := make(map[string]string, len(typed))
		for k, v := range typed {
			if s := coerceString(v); s != "" {
				out[k] = s
			}
		}
		return out
	case string:
		trimmed := strings.TrimSpace(typed)
		if trimmed == "" || !strings.HasPrefix(trimmed, "{") {
			return nil
		}
		var parsed map[string]any
		if err := json.Unmarshal([]byte(trimmed), &parsed); err != nil {
			return nil
		}
		return parseMetadata(parsed)
	default:
		return nil
	}
}

func recordWebhook(writer http.ResponseWriter, ledger domain.Repository, webhookID, eventType string) {
	if webhookID != "" {
		duplicate, err := ledger.RecordWebhook(webhookID)
		if err != nil {
			writeJSON(writer, http.StatusInternalServerError, map[string]string{"message": domain.SaveMessage()})
			return
		}
		if duplicate {
			writeJSON(writer, http.StatusOK, map[string]any{"status": "duplicate"})
			return
		}
	}
	writeJSON(writer, http.StatusOK, map[string]any{"status": "unmatched", "type": eventType})
}

// pesosToCents convierte el importe en pesos del webhook de Pey a centavos.
// Pey documenta `amount` en pesos. Sin un número mayor a cero el cartel queda sin cobro.
func pesosToCents(value any) (int64, bool) {
	var pesos float64
	switch typed := value.(type) {
	case json.Number:
		parsed, err := typed.Float64()
		if err != nil {
			return 0, false
		}
		pesos = parsed
	case float64:
		pesos = typed
	case string:
		parsed, err := strconv.ParseFloat(strings.TrimSpace(typed), 64)
		if err != nil {
			return 0, false
		}
		pesos = parsed
	default:
		return 0, false
	}
	if pesos <= 0 || math.IsNaN(pesos) || math.IsInf(pesos, 0) {
		return 0, false
	}
	cents := int64(math.Round(pesos * 100))
	if cents < 1 {
		return 0, false
	}
	return cents, true
}

func resolveSettlementTarget(event peyWebhookEnvelope) (peyRef string, internalRef string, shouldSettle bool) {
	metaID := ""
	if event.Metadata != nil {
		metaID = strings.TrimSpace(event.Metadata["paymentId"])
	}
	switch event.Type {
	case "codi.qr.payment_received":
		ref := firstNonEmpty(event.CodiQRID, event.TransactionID, event.ID)
		return ref, firstNonEmpty(event.ClientReferenceID, metaID), true
	case "codi.pn.payment_received":
		ref := firstNonEmpty(event.TransactionID, event.ID)
		return ref, firstNonEmpty(event.ClientReferenceID, metaID), true
	case "payment_link.payment_received":
		ref := firstNonEmpty(event.PaymentLinkID, event.TransactionID, event.ID)
		return ref, firstNonEmpty(event.ClientReferenceID, metaID), true
	case "payment_link.status_updated":
		st := strings.ToLower(strings.TrimSpace(event.Status))
		if st != "paid" && st != "settled" {
			return "", "", false
		}
		ref := firstNonEmpty(event.PaymentLinkID, event.ID)
		return ref, firstNonEmpty(event.ClientReferenceID, metaID), true
	default:
		return "", "", false
	}
}

func firstNonEmpty(values ...string) string {
	for _, value := range values {
		if trimmed := strings.TrimSpace(value); trimmed != "" {
			return trimmed
		}
	}
	return ""
}

func verifyStandardWebhook(secret, webhookID, timestamp string, body []byte, signatureHeader string) bool {
	if webhookID == "" || timestamp == "" || signatureHeader == "" {
		return false
	}
	key := decodeWebhookSecret(secret)
	mac := hmac.New(sha256.New, key)
	mac.Write([]byte(webhookID))
	mac.Write([]byte("."))
	mac.Write([]byte(timestamp))
	mac.Write([]byte("."))
	mac.Write(body)
	expected := mac.Sum(nil)

	for _, token := range strings.Fields(signatureHeader) {
		parts := strings.SplitN(token, ",", 2)
		if len(parts) != 2 || parts[0] != "v1" {
			continue
		}
		provided, err := base64.StdEncoding.DecodeString(parts[1])
		if err != nil {
			continue
		}
		if hmac.Equal(provided, expected) {
			return true
		}
	}
	return false
}

func decodeWebhookSecret(secret string) []byte {
	trimmed := strings.TrimPrefix(strings.TrimSpace(secret), "whsec_")
	if decoded, err := base64.StdEncoding.DecodeString(trimmed); err == nil && len(decoded) > 0 {
		return decoded
	}
	return []byte(trimmed)
}
