package auth

import (
	"time"

	"github.com/golang-jwt/jwt/v5"
)

// segredo é a chave usada para assinar e validar os tokens (HS256).
// Configurado uma vez, no início do programa, via DefinirSegredo.
var segredo []byte

// DefinirSegredo configura a chave usada para assinar/validar tokens.
func DefinirSegredo(chave string) {
	segredo = []byte(chave)
}

// Claims são os dados guardados dentro do token, além dos campos padrão de JWT (expiração etc.).
type Claims struct {
	Usuario string `json:"usuario"`
	Role    string `json:"role"`
	jwt.RegisteredClaims
}

// GerarToken cria um JWT assinado (HS256), válido por 1 hora.
func GerarToken(usuario, role string) (string, error) {
	claims := Claims{
		Usuario: usuario,
		Role:    role,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(1 * time.Hour)),
		},
	}
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString(segredo)
}

// ValidarToken verifica assinatura e expiração, e devolve os claims se o token for válido.
func ValidarToken(tokenString string) (*Claims, error) {
	claims := &Claims{}
	_, err := jwt.ParseWithClaims(tokenString, claims, func(t *jwt.Token) (interface{}, error) {
		return segredo, nil
	})
	if err != nil {
		return nil, err
	}
	return claims, nil
}
