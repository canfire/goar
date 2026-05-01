package auth

import (
	"github.com/gin-gonic/gin"
)

const (
	AuthBearer       = "Bearer "
	AuthAPIKeyPrefix = "goar-"
)

type InjectorFunc func(ctx *gin.Context, ls *LoginStatus) error

type State int

const (
	StateNil    State = 0
	StateSucc   State = 1
	StateFailed State = 2
)

type Role int

const (
	RoleNil Role = iota
	RoleUser
	RoleEmployee
	RoleAPI
)

type LoginStatus struct {
	Token  string
	Claim  *UserClaims
	Err    error
	Role   Role
	State  State
	idmap  map[string]uint
}

func (ls *LoginStatus) SetID(idname string, id uint) {
	if ls.idmap == nil {
		ls.idmap = map[string]uint{}
	}
	ls.idmap[idname] = id
}

func (ls *LoginStatus) GetID(idname string) uint {
	return ls.idmap[idname]
}