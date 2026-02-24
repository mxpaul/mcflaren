package app

import (
	"github.com/mxpaul/mcflaren/internal/delivery/httpapi"
	"github.com/mxpaul/mcflaren/internal/repository/msgdb"
	"github.com/mxpaul/mcflaren/internal/repository/userdb"
)

type Config struct {
	HttpAPI httpapi.Config       `yaml:"httpapi"`
	UserDB  userdb.Config        `yaml:"userdb"`
	MsgDB   msgdb.InmemoryConfig `yaml:"msgdb"`
}
