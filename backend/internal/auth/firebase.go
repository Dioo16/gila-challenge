package auth

import (
	"crypto/rsa"
	"crypto/x509"
	"encoding/json"
	"encoding/pem"
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/dioeng/ecommerce-challenge/internal/domain"
	"github.com/golang-jwt/jwt/v5"
)

var firebaseCertsURL = "https://www.googleapis.com/robot/v1/metadata/x509/securetoken@system.gserviceaccount.com"

func (s *TokenService) UseFirebase(projectID string) {
	s.firebaseProject = strings.TrimSpace(projectID)
}

func (s *TokenService) parseFirebase(tokenStr string) (Claims, error) {
	if s.firebaseProject == "" {
		return Claims{}, fmt.Errorf("firebase auth is not configured")
	}
	parsed, err := jwt.ParseWithClaims(tokenStr, &firebaseIDClaims{}, func(t *jwt.Token) (any, error) {
		if t.Method != jwt.SigningMethodRS256 {
			return nil, fmt.Errorf("unexpected signing method")
		}
		kid, _ := t.Header["kid"].(string)
		if kid == "" {
			return nil, fmt.Errorf("missing key id")
		}
		return s.firebasePublicKey(kid)
	}, jwt.WithAudience(s.firebaseProject),
		jwt.WithIssuer(FirebaseIssuer(s.firebaseProject)),
	)
	if err != nil {
		return Claims{}, err
	}
	fc, ok := parsed.Claims.(*firebaseIDClaims)
	if !ok || !parsed.Valid || fc.Subject == "" {
		return Claims{}, fmt.Errorf("invalid firebase token")
	}
	role := domain.UserRoleCustomer
	if fc.Role == string(domain.UserRoleAdmin) {
		role = domain.UserRoleAdmin
	}
	return Claims{
		UserID: fc.Subject,
		Email:  fc.Email,
		Name:   fc.Name,
		Role:   role,
		RegisteredClaims: jwt.RegisteredClaims{
			Issuer:    FirebaseIssuer(s.firebaseProject),
			Subject:   fc.Subject,
			ExpiresAt: fc.ExpiresAt,
		},
	}, nil
}

func (s *TokenService) firebasePublicKey(kid string) (*rsa.PublicKey, error) {
	s.certMu.Lock()
	defer s.certMu.Unlock()
	if time.Now().After(s.certsUntil) || s.certs == nil {
		certs, until, err := fetchFirebaseCerts()
		if err != nil {
			return nil, err
		}
		s.certs = certs
		s.certsUntil = until
	}
	key, ok := s.certs[kid]
	if !ok {
		return nil, fmt.Errorf("unknown firebase key")
	}
	return key, nil
}

func fetchFirebaseCerts() (map[string]*rsa.PublicKey, time.Time, error) {
	client := &http.Client{Timeout: 5 * time.Second}
	res, err := client.Get(firebaseCertsURL)
	if err != nil {
		return nil, time.Time{}, err
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusOK {
		return nil, time.Time{}, fmt.Errorf("firebase certs status %d", res.StatusCode)
	}
	var raw map[string]string
	if err := json.NewDecoder(res.Body).Decode(&raw); err != nil {
		return nil, time.Time{}, err
	}
	keys := make(map[string]*rsa.PublicKey, len(raw))
	for kid, pemText := range raw {
		block, _ := pem.Decode([]byte(pemText))
		if block == nil {
			return nil, time.Time{}, fmt.Errorf("firebase cert %s is not pem", kid)
		}
		cert, err := x509.ParseCertificate(block.Bytes)
		if err != nil {
			return nil, time.Time{}, err
		}
		pub, ok := cert.PublicKey.(*rsa.PublicKey)
		if !ok {
			return nil, time.Time{}, fmt.Errorf("firebase cert %s is not rsa", kid)
		}
		keys[kid] = pub
	}
	return keys, time.Now().Add(time.Hour), nil
}

type firebaseIDClaims struct {
	Email string `json:"email"`
	Name  string `json:"name"`
	Role  string `json:"role"`
	jwt.RegisteredClaims
}

func tokenUsesRS256(tokenStr string) bool {
	tok, _, err := jwt.NewParser().ParseUnverified(tokenStr, jwt.MapClaims{})
	if err != nil || tok == nil {
		return false
	}
	alg, _ := tok.Header["alg"].(string)
	return alg == jwt.SigningMethodRS256.Alg()
}

func FirebaseIssuer(projectID string) string {
	return "https://securetoken.google.com/" + strings.TrimSpace(projectID)
}
