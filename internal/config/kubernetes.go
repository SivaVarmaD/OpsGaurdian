package config

type KubernetesConfig struct {
	Namespace string
	Kubeconfig string
}

func LoadKubernetesConfig() KubernetesConfig {

	return KubernetesConfig{
		Namespace: getEnv(
			"KUBERNETES_NAMESPACE",
			"default",
		),

		Kubeconfig: getEnv(
			"KUBECONFIG",
			"",
		),
	}
}