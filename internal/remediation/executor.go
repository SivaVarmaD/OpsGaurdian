package remediation

import (
	"context"
	"fmt"
	"log"
	"os"
	"strconv"

	"github.com/SivaVarmaD/OpsGuardian/internal/kubernetes"
)

// NewExecutor returns the appropriate executor for the current environment.
//
// When REMEDIATION_DRY_RUN=true, or when a Kubernetes client cannot be
// constructed (for example when running outside a cluster, such as in a local
// Docker Compose demo), a safe no-op executor is returned that logs the action
// it would have taken instead of mutating real workloads. In-cluster, a real
// KubernetesExecutor is used.
func NewExecutor() Executor {

	if os.Getenv("REMEDIATION_DRY_RUN") == "true" {
		log.Println("remediation: dry-run mode enabled, using no-op executor")
		return &NoopExecutor{}
	}

	client, err := kubernetes.NewClient()

	if err != nil {
		log.Printf(
			"remediation: kubernetes client unavailable (%v), falling back to no-op executor",
			err,
		)
		return &NoopExecutor{}
	}

	return &KubernetesExecutor{
		kube: client,
	}
}

// NoopExecutor logs the remediation it would perform without touching any
// cluster. It keeps the worker runnable in environments without Kubernetes.
type NoopExecutor struct{}

func (e *NoopExecutor) Execute(
	ctx context.Context,
	job Job,
) error {

	log.Printf(
		"remediation (dry-run): would execute %q on service %q",
		job.Action,
		job.Service,
	)

	return nil
}

var _ Executor = (*NoopExecutor)(nil)

type KubernetesExecutor struct {
	kube *kubernetes.Client
}

func (e *KubernetesExecutor) Execute(
	ctx context.Context,
	job Job,
) error {

	namespace := os.Getenv(
		"KUBERNETES_NAMESPACE",
	)

	if namespace == "" {
		namespace = "default"
	}

	switch job.Action {

	case ActionRestartDeployment:

		return e.kube.RestartDeployment(
			ctx,
			namespace,
			job.Service,
		)

	case ActionScaleDeployment:

		replicas := int32(2)

		if value := os.Getenv(
			"DEFAULT_SCALE_REPLICAS",
		); value != "" {

			n, err := strconv.Atoi(value)

			if err == nil {
				replicas = int32(n)
			}
		}

		return e.kube.ScaleDeployment(
			ctx,
			namespace,
			job.Service,
			replicas,
		)

	default:

		return fmt.Errorf(
			"unsupported action: %s",
			job.Action,
		)
	}
}
