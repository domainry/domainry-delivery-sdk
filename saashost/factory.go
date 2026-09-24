package saashost

import (
	"context"
	"net/http"

	"github.com/domainry/domainry-delivery-sdk/contract"
)

type Config struct {
	BaseURL   string
	RuntimeID string
	Client    *http.Client
}

type Factory interface {
	OpenSaaS(context.Context, contract.ApplicationRef, Config) (contract.Binding, error)
}
