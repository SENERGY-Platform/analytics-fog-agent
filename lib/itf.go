package lib

import (
	"context"

	"database/sql/driver"
	"github.com/SENERGY-Platform/analytics-fog-lib/lib/agent"
)

type StorageHandler interface {
	GetOperatorStates(ctx context.Context) ([]agent.OperatorState, error)
	SaveOperatorState(ctx context.Context, pipelineID, operatorID, state, containerID, errMsg string, txItf driver.Tx) error
	DeleteOperator(ctx context.Context, pipelineID, operatorID string, txItf driver.Tx) error
}
