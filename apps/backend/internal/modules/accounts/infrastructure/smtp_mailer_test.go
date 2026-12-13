package infrastructure

import (
	"strings"
	"testing"
)

func TestEnvelopeAddressExtractsBareAddressFromDisplayName(t *testing.T) {
	cases := []struct {
		name string
		raw  string
		want string
	}{
		{
			name: "display name and angle brackets",
			raw:  "Praxis <no-reply@praxis.mx>",
			want: "no-reply@praxis.mx",
		},
		{
			name: "quoted display name",
			raw:  `"Praxis Pagos" <hola@praxis.mx>`,
			want: "hola@praxis.mx",
		},
		{
			name: "bare email",
			raw:  "no-reply@praxis.mx",
			want: "no-reply@praxis.mx",
		},
		{
			name: "bare email with whitespace",
			raw:  "  no-reply@praxis.mx  ",
			want: "no-reply@praxis.mx",
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := envelopeAddress(tc.raw); got != tc.want {
				t.Fatalf("envelopeAddress(%q) = %q, want %q", tc.raw, got, tc.want)
			}
		})
	}
}

func TestBuildMessageEncodesUTF8SubjectAndPreservesFromHeader(t *testing.T) {
	raw := string(buildMessage(
		"Praxis <no-reply@praxis.mx>",
		"ana@ejemplo.mx",
		"Código de verificación de Praxis",
		"Tu código es 123456.",
	))

	if !strings.Contains(raw, "From: Praxis <no-reply@praxis.mx>\r\n") {
		t.Fatalf("missing formatted From header: %q", raw)
	}
	if !strings.Contains(raw, "To: ana@ejemplo.mx\r\n") {
		t.Fatalf("missing To header: %q", raw)
	}
	if !strings.Contains(raw, "Subject: =?UTF-8?q?") {
		t.Fatalf("expected MIME Q-encoded UTF-8 Subject header, got: %q", raw)
	}
	if !strings.HasSuffix(raw, "\r\n\r\nTu código es 123456.") {
		t.Fatalf("unexpected message body: %q", raw)
	}
}
