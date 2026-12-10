package auth

import (
	"context"
	"errors"
	"net/http"
	"slices"
	"strings"

	"github.com/coreos/go-oidc/v3/oidc"
)

type User struct {
	ID          string `json:"sub"`
	Username    string `json:"preferred_username"`
	RealmAccess struct {
		Roles []string `json:"roles"`
	} `json:"realm_access"`
}

func (u *User) IsAdmin() bool {
	return slices.Contains(u.RealmAccess.Roles, "admin")
}

type Verifier struct {
	v *oidc.IDTokenVerifier
}

func NewVerifier(issuer, jwksURL string) *Verifier {
	keys := oidc.NewRemoteKeySet(context.Background(), jwksURL)
	return &Verifier{v: oidc.NewVerifier(issuer, keys, &oidc.Config{SkipClientIDCheck: true})}
}

func (a *Verifier) UserFromRequest(r *http.Request) (*User, error) {
	raw, ok := strings.CutPrefix(r.Header.Get("Authorization"), "Bearer ")
	if !ok {
		return nil, errors.New("missing token")
	}

	tok, err := a.v.Verify(r.Context(), raw)
	if err != nil {
		return nil, err
	}

	var u User
	err = tok.Claims(&u)
	if err != nil {
		return nil, err
	}
	return &u, nil
}
