package fetch_test

import (
	"context"
	"crypto/tls"
	"errors"
	"io"
	"log"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/lantervale/light/pkg/fetch"
)

func TestAnAnswerOverHTTPSCarriesTheConnectionItCameOver(t *testing.T) {
	secure := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write([]byte("secure"))
	}))
	t.Cleanup(secure.Close)
	client := fetch.New(secure.Client().Transport)

	answer, err := client.Get(context.Background(), secure.URL, "*/*")
	if err != nil {
		t.Fatal(err)
	}

	if answer.TLS == nil {
		t.Fatal("an answer over https has no connection")
	}
	if len(answer.TLS.VerifiedChains) == 0 || !answer.TLS.VerifiedChains[0][0].Equal(secure.Certificate()) {
		t.Errorf("the connection's verified chains are %v, want the server's certificate first", answer.TLS.VerifiedChains)
	}
}

func TestAnAnswerOverHTTPHasNoConnectionToTell(t *testing.T) {
	answer, err := fetch.New(nil).Get(context.Background(), site(t).URL, "*/*")
	if err != nil {
		t.Fatal(err)
	}

	if answer.TLS != nil {
		t.Errorf("an answer over http carries %v", answer.TLS)
	}
}

func TestARefusedCertificateIsAnErrorHoldingWhatTheServerSent(t *testing.T) {
	untrusted := httptest.NewTLSServer(http.HandlerFunc(func(http.ResponseWriter, *http.Request) {}))
	t.Cleanup(untrusted.Close)
	untrusted.Config.ErrorLog = quiet()

	_, err := fetch.New(nil).Get(context.Background(), untrusted.URL, "*/*")

	var refused *tls.CertificateVerificationError
	if !errors.As(err, &refused) {
		t.Fatalf("a certificate no authority signed is %v", err)
	}
	if len(refused.UnverifiedCertificates) == 0 || !refused.UnverifiedCertificates[0].Equal(untrusted.Certificate()) {
		t.Errorf("the refusal holds %v, want the server's certificate", refused.UnverifiedCertificates)
	}
}

// quiet is a server's error log that says nothing: a client refusing its
// certificate is what the test expects.
func quiet() *log.Logger { return log.New(io.Discard, "", 0) }
