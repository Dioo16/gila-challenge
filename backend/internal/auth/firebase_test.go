package auth

import (
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/rsa"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/json"
	"encoding/pem"
	"math/big"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/dioeng/ecommerce-challenge/internal/domain"
	"github.com/golang-jwt/jwt/v5"
)

func certPEM(t *testing.T, pub any, signer any) string {
	t.Helper()
	der, err := x509.CreateCertificate(rand.Reader, &x509.Certificate{
		SerialNumber: big.NewInt(1),
		Subject:      pkix.Name{CommonName: "test"},
		NotBefore:    time.Now().Add(-time.Hour),
		NotAfter:     time.Now().Add(time.Hour),
	}, &x509.Certificate{
		SerialNumber: big.NewInt(1),
		NotBefore:    time.Now().Add(-time.Hour),
		NotAfter:     time.Now().Add(time.Hour),
	}, pub, signer)
	if err != nil {
		t.Fatal(err)
	}
	return string(pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: der}))
}

func serveCerts(t *testing.T, body any, status int) *httptest.Server {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(status)
		if body == nil {
			return
		}
		_ = json.NewEncoder(w).Encode(body)
	}))
	t.Cleanup(srv.Close)
	return srv
}

func useCertURL(t *testing.T, raw string) {
	t.Helper()
	previous := firebaseCertsURL
	firebaseCertsURL = raw
	t.Cleanup(func() { firebaseCertsURL = previous })
}

func TestFirebaseTokenAndCertFetch(t *testing.T) {
	key, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatal(err)
	}
	ecKey, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	pemText := certPEM(t, &key.PublicKey, key)
	ecPEM := certPEM(t, &ecKey.PublicKey, ecKey)
	srv := serveCerts(t, map[string]string{"kid-1": pemText}, http.StatusOK)
	useCertURL(t, srv.URL)

	svc := NewTokenService("unit-test-secret-key", time.Hour)
	svc.UseFirebase("demo-project")
	claims := firebaseIDClaims{
		Email: "ada@example.com",
		Name:  "Ada",
		Role:  string(domain.UserRoleAdmin),
		RegisteredClaims: jwt.RegisteredClaims{
			Subject:   "uid-1",
			Audience:  jwt.ClaimStrings{"demo-project"},
			Issuer:    FirebaseIssuer("demo-project"),
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(time.Hour)),
		},
	}
	token := jwt.NewWithClaims(jwt.SigningMethodRS256, claims)
	token.Header["kid"] = "kid-1"
	signed, err := token.SignedString(key)
	if err != nil {
		t.Fatal(err)
	}
	if !tokenUsesRS256(signed) || tokenUsesRS256("not-a-token") {
		t.Fatal("unexpected RS256 detection")
	}
	parsed, err := svc.Parse(signed)
	if err != nil || parsed.UserID != "uid-1" || parsed.Role != domain.UserRoleAdmin {
		t.Fatalf("parse = %+v, %v", parsed, err)
	}
	srv.Close()
	if _, err := svc.Parse(signed); err != nil {
		t.Fatal(err)
	}

	svc.certsUntil = time.Now().Add(-time.Minute)
	if _, err := svc.Parse(signed); err == nil {
		t.Fatal("expected refresh failure after the cert server closed")
	}

	customer := claims
	customer.Role = ""
	customerToken := jwt.NewWithClaims(jwt.SigningMethodRS256, customer)
	customerToken.Header["kid"] = "kid-1"
	customerSigned, err := customerToken.SignedString(key)
	if err != nil {
		t.Fatal(err)
	}
	fresh := serveCerts(t, map[string]string{"kid-1": pemText}, http.StatusOK)
	useCertURL(t, fresh.URL)
	svc.certs = nil
	svc.certsUntil = time.Time{}
	got, err := svc.Parse(customerSigned)
	if err != nil || got.Role != domain.UserRoleCustomer {
		t.Fatalf("customer parse = %+v, %v", got, err)
	}

	unknown := jwt.NewWithClaims(jwt.SigningMethodRS256, customer)
	unknown.Header["kid"] = "missing"
	unknownSigned, err := unknown.SignedString(key)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := svc.Parse(unknownSigned); err == nil {
		t.Fatal("expected unknown key")
	}

	plain := NewTokenService("unit-test-secret-key", time.Hour)
	if _, err := plain.Parse(signed); err == nil {
		t.Fatal("expected RS256 token to fail without firebase")
	}
	plain.UseFirebase("demo-project")
	if _, err := plain.parseFirebase("not-a-token"); err == nil {
		t.Fatal("expected malformed firebase token")
	}
	empty := NewTokenService("unit-test-secret-key", time.Hour)
	if _, err := empty.parseFirebase(signed); err == nil {
		t.Fatal("expected unconfigured firebase")
	}

	badStatus := serveCerts(t, nil, http.StatusBadGateway)
	useCertURL(t, badStatus.URL)
	if _, _, err := fetchFirebaseCerts(); err == nil {
		t.Fatal("expected status failure")
	}
	badJSON := serveCerts(t, nil, http.StatusOK)
	useCertURL(t, badJSON.URL)
	if _, _, err := fetchFirebaseCerts(); err == nil {
		t.Fatal("expected json failure")
	}
	badPEM := serveCerts(t, map[string]string{"kid": "not pem"}, http.StatusOK)
	useCertURL(t, badPEM.URL)
	if _, _, err := fetchFirebaseCerts(); err == nil {
		t.Fatal("expected pem failure")
	}
	notRSA := serveCerts(t, map[string]string{"kid": ecPEM}, http.StatusOK)
	useCertURL(t, notRSA.URL)
	if _, _, err := fetchFirebaseCerts(); err == nil {
		t.Fatal("expected non-rsa failure")
	}
	useCertURL(t, "http://127.0.0.1:1")
	if _, _, err := fetchFirebaseCerts(); err == nil {
		t.Fatal("expected transport failure")
	}

	noKid := jwt.NewWithClaims(jwt.SigningMethodRS256, customer)
	noKidSigned, err := noKid.SignedString(key)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := svc.Parse(noKidSigned); err == nil {
		t.Fatal("expected missing key id")
	}

	blank := customer
	blank.Subject = ""
	blankSignedToken := jwt.NewWithClaims(jwt.SigningMethodRS256, blank)
	blankSignedToken.Header["kid"] = "kid-1"
	blankSigned, err := blankSignedToken.SignedString(key)
	if err != nil {
		t.Fatal(err)
	}
	svc.certs = map[string]*rsa.PublicKey{"kid-1": &key.PublicKey}
	svc.certsUntil = time.Now().Add(time.Hour)
	if _, err := svc.Parse(blankSigned); err == nil {
		t.Fatal("expected empty subject")
	}

	hs := jwt.NewWithClaims(jwt.SigningMethodHS256, customer)
	hs.Header["kid"] = "kid-1"
	hsSigned, err := hs.SignedString([]byte("unit-test-secret-key"))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := svc.parseFirebase(hsSigned); err == nil {
		t.Fatal("expected unexpected signing method")
	}

	notCert := string(pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: []byte("not a certificate")}))
	badCert := serveCerts(t, map[string]string{"kid": notCert}, http.StatusOK)
	useCertURL(t, badCert.URL)
	if _, _, err := fetchFirebaseCerts(); err == nil {
		t.Fatal("expected certificate parse failure")
	}
}
