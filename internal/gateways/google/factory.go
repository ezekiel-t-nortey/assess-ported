package google

import (
	"context"
	"fmt"
	"net/http"

	"assess/internal/store"
)

type GatewayFactory struct {
	ctx    context.Context
	client *http.Client
	store  *store.Store
}

func NewGatewayFactory(ctx context.Context, client *http.Client, appStore *store.Store) *GatewayFactory {
	return &GatewayFactory{
		ctx:    ctx,
		client: client,
		store:  appStore,
	}
}

func (f *GatewayFactory) Create(entity string) (any, error) {

	if f.client == nil {
		return nil, fmt.Errorf("Google HTTP client is nil")
	}

	switch entity {

	case "student":
		return NewStudentGateway(
			f.ctx,
			f.client,
			f.store,
		)

	case "result":
		return NewResultGateway(
			f.ctx,
			f.client,
			f.store,
		)

	case "drive":
		return NewDriveGateway(
			f.ctx,
			f.client,
			f.store,
		)

	case "onboarding":
		return NewOnboardingGateway(
			f.ctx,
			f.client,
			f.store,
		)

	case "sheets":
		return NewSheetsGateway(
			f.ctx,
			f.client,
			f.store,
		)

	case "sba_backup":
		return NewSBABackupGateway(
			f.ctx,
			f.client,
			f.store,
		)
	default:
		return nil, fmt.Errorf(
			"unsupported gateway entity: %s",
			entity,
		)
	}
}
