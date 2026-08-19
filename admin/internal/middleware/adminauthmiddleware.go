package middleware

import (
	"net/http"
	"strings"

	"gozero-info/admin/internal/biz"
	model "gozero-info/admin/internal/model/gorm"

	"github.com/golang-jwt/jwt/v4"
)

// AdminAuth 校验请求头中的 JWT 是否为管理员。
// 校验通过后把用户身份写入请求上下文，供后续逻辑使用。
func AdminAuth(secret string) func(http.HandlerFunc) http.HandlerFunc {
	return func(next http.HandlerFunc) http.HandlerFunc {
		return func(w http.ResponseWriter, r *http.Request) {
			auth := r.Header.Get("Authorization")
			tokenStr := strings.TrimPrefix(auth, "Bearer ")
			if tokenStr == "" || tokenStr == auth {
				biz.WriteErrorResponse(w, biz.NotLogin, http.StatusUnauthorized)
				return
			}

			token, err := jwt.Parse(tokenStr, func(t *jwt.Token) (interface{}, error) {
				if _, ok := t.Method.(*jwt.SigningMethodHMAC); !ok {
					return nil, jwt.ErrSignatureInvalid
				}
				return []byte(secret), nil
			})
			if err != nil || !token.Valid {
				biz.WriteErrorResponse(w, biz.NotLogin, http.StatusUnauthorized)
				return
			}

			claims, ok := token.Claims.(jwt.MapClaims)
			if !ok || claims["role"] != model.RoleAdmin {
				biz.WriteErrorResponse(w, biz.NotAdmin, http.StatusForbidden)
				return
			}

			next(w, r)
		}
	}
}
