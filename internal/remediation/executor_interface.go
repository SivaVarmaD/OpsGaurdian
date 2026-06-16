package remediation

import (
	"context"
)

type Executor interface {
	Execute(
		ctx context.Context,
		job Job,
	) error
}

var _ Executor = (*KubernetesExecutor)(nil)
