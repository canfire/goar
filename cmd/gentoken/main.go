// 开发工具: 生成测试用 JWT token.
package main

import (
	"fmt"
	"time"

	"github.com/canfire/goar/apis/runtime/auth"
	"github.com/golang-jwt/jwt/v5"
)

func main() {
	claims := &auth.UserClaims{
		Uin:       1,
		IssuedAt:  time.Now().Unix(),
		ExpiresAt: time.Now().Add(720 * time.Hour).Unix(),
		Issuer:    "test",
	}
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	s, err := token.SignedString([]byte("dev-jwt-secret-change-in-production"))
	if err != nil {
		panic(err)
	}
	fmt.Println(s)
}
