package casbin

import (
	"log"

	"github.com/casbin/casbin/v2"
	fileadapter "github.com/casbin/casbin/v2/persist/file-adapter"
)

var Enforcer *casbin.Enforcer

func InitEnforcer() {
	adapter := fileadapter.NewAdapter("internal/casbin/policy.csv")

	e, err := casbin.NewEnforcer("internal/casbin/model.conf", adapter)
	if err != nil {
		log.Fatalf("failed to create casbin enforcer: %v", err)
	}

	if err := e.LoadPolicy(); err != nil {
		log.Fatalf("failed to load casbin policy: %v", err)
	}

	Enforcer = e
}