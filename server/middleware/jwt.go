package middleware

import (
	"context"
	"crypto/rand"
	"errors"
	"net/http"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
	log "github.com/sirupsen/logrus"

	"NanoKVM-Server/config"
)

var getConfig = config.GetInstance

type Token struct {
	Username string `json:"username"`
	jwt.RegisteredClaims
}

type meshPeerKey struct{}
type meshRouteCheckKey struct{}

// WithMeshPeer carries the identity already admitted by the Site transport.
func WithMeshPeer(r *http.Request, peer string) *http.Request {
	return r.WithContext(context.WithValue(r.Context(), meshPeerKey{}, peer))
}

func MeshPeer(r *http.Request) string {
	peer, _ := r.Context().Value(meshPeerKey{}).(string)
	return peer
}

// WithMeshRouteCheck carries a check for the Site route that authorized an
// operation that may outlive its original HTTP request.
func WithMeshRouteCheck(r *http.Request, active func() bool) *http.Request {
	return r.WithContext(context.WithValue(r.Context(), meshRouteCheckKey{}, active))
}

func MeshRouteCheck(r *http.Request) func() bool {
	active, _ := r.Context().Value(meshRouteCheckKey{}).(func() bool)
	return active
}

// MeshBrowserSession is used only to bind a second-factor challenge to the
// browser and peer that requested it. The cookie is never a login credential.
func MeshBrowserSession(r *http.Request) string {
	peer := MeshPeer(r)
	marker, err := r.Cookie("nano-kvm-auth")
	if peer == "" || err != nil || !strings.HasPrefix(marker.Value, "mesh-") {
		return ""
	}
	return "mesh:" + peer + ":" + marker.Value
}

func SetMeshBrowserSession(w http.ResponseWriter, r *http.Request) {
	if MeshPeer(r) != "" && MeshBrowserSession(r) == "" {
		http.SetCookie(w, &http.Cookie{
			Name: "nano-kvm-auth", Value: "mesh-" + rand.Text(), Path: "/", SameSite: http.SameSiteStrictMode,
		})
	}
}

func CheckToken() gin.HandlerFunc {
	return func(c *gin.Context) {
		conf := getConfig()

		if conf.Authentication == "disable" || MeshPeer(c.Request) != "" {
			c.Next()
			return
		}

		token := ""
		authHeader := c.GetHeader("Authorization")
		if strings.HasPrefix(authHeader, "Bearer ") {
			token = strings.TrimPrefix(authHeader, "Bearer ")
		} else if cookie, err := c.Cookie("nano-kvm-token"); err == nil && cookie != "" {
			token = cookie
		}

		if token != "" {
			if claims, err := ParseJWT(token); err == nil {
				c.Set("username", claims.Username)
				c.Set("jwtToken", token)
				c.Next()
				return
			}
		}

		c.JSON(http.StatusUnauthorized, "unauthorized")
		c.Abort()
	}
}

func GenerateJWT(username string) (string, error) {
	conf := getConfig()

	expireDuration := config.JWTRefreshTokenLifetime(conf.JWT.RefreshTokenDuration)

	claims := Token{
		Username: username,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(expireDuration)),
		},
	}

	t := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)

	return t.SignedString([]byte(conf.JWT.SecretKey))
}

func ParseJWT(jwtToken string) (*Token, error) {
	conf := getConfig()

	t, err := jwt.ParseWithClaims(jwtToken, &Token{}, func(token *jwt.Token) (interface{}, error) {
		return []byte(conf.JWT.SecretKey), nil
	})
	if err != nil {
		log.Debugf("parse jwt error: %s", err)
		return nil, err
	}

	if claims, ok := t.Claims.(*Token); ok && t.Valid {
		return claims, nil
	}

	return nil, errors.New("invalid token")
}
