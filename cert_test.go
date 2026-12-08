package fiskalhrgo

import (
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/asn1"
	"strings"
	"testing"
)

func TestGetCertOIB(t *testing.T) {
	identifier := func(value interface{}) pkix.AttributeTypeAndValue {
		return pkix.AttributeTypeAndValue{Type: asn1.ObjectIdentifier{2, 5, 4, 97}, Value: value}
	}
	for _, tc := range []struct {
		name    string
		subject pkix.Name
		wantErr string
	}{
		{"FINA", pkix.Name{Country: []string{"HR"}, Organization: []string{"HR65049901548"}}, ""},
		{"AKD", pkix.Name{Country: []string{"HR"}, Organization: []string{"Demo company"}, Names: []pkix.AttributeTypeAndValue{identifier("VATHR-65049901548")}}, ""},
		{"AKD without organization", pkix.Name{Names: []pkix.AttributeTypeAndValue{identifier("VATHR-65049901548")}}, ""},
		{"AKD company starting with HR", pkix.Name{Country: []string{"HR"}, Organization: []string{"HRVATSKA DEMO"}, Names: []pkix.AttributeTypeAndValue{identifier("VATHR-65049901548")}}, ""},
		{"matching fields", pkix.Name{Country: []string{"HR"}, Organization: []string{"HR65049901548"}, Names: []pkix.AttributeTypeAndValue{identifier("VATHR-65049901548")}}, ""},
		{"conflicting fields", pkix.Name{Country: []string{"HR"}, Organization: []string{"HR58843087891"}, Names: []pkix.AttributeTypeAndValue{identifier("VATHR-65049901548")}}, "conflicting"},
		{"invalid AKD OIB", pkix.Name{Names: []pkix.AttributeTypeAndValue{identifier("VATHR-12345678900")}}, "invalid OIB"},
		{"invalid FINA OIB", pkix.Name{Country: []string{"HR"}, Organization: []string{"HR65049901548-extra"}}, "invalid OIB"},
		{"non-string identifier", pkix.Name{Names: []pkix.AttributeTypeAndValue{identifier(123)}}, "unsupported"},
		{"foreign identifier", pkix.Name{Names: []pkix.AttributeTypeAndValue{identifier("VATDE-65049901548")}}, "unsupported"},
		{"no taxpayer identifier", pkix.Name{CommonName: "65049901548", SerialNumber: "65049901548", Organization: []string{"Demo company"}}, "failed to extract"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			cm := newCertManager()
			cm.publicCert = &x509.Certificate{Subject: tc.subject}
			got, err := cm.getCertOIB()
			if tc.wantErr != "" {
				if err == nil || !strings.Contains(err.Error(), tc.wantErr) || got != "" {
					t.Fatalf("got OIB %q, error %v; want error containing %q", got, err, tc.wantErr)
				}
				return
			}
			if err != nil || got != "65049901548" {
				t.Fatalf("got OIB %q, error %v", got, err)
			}
		})
	}
	t.Run("not loaded", func(t *testing.T) {
		if _, err := newCertManager().getCertOIB(); err == nil {
			t.Fatal("accepted an unloaded certificate")
		}
	})
}

func TestCertificateOIBComparison(t *testing.T) {
	if testEntity.cert.certOIB != testOIB {
		t.Fatalf("certificate OIB %q does not match test OIB %q", testEntity.cert.certOIB, testOIB)
	}
	otherOIB := "58843087891"
	if otherOIB == testOIB {
		otherOIB = "65049901548"
	}
	_, err := NewFiskalEntity(otherOIB, true, "TEST3", true, true, true, certPath, certPassword)
	if err == nil || !strings.Contains(err.Error(), "OIB does not match the certificate") {
		t.Fatalf("expected certificate OIB mismatch, got %v", err)
	}
}
