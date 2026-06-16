package kubernetes

import (
	"os"

	"k8s.io/client-go/kubernetes"
	"k8s.io/client-go/rest"
	"k8s.io/client-go/tools/clientcmd"
)

type Client struct {
	Clientset *kubernetes.Clientset
}

func NewClient() (*Client, error) {

	var config *rest.Config
	var err error

	kubeconfig := os.Getenv("KUBECONFIG")

	if kubeconfig != "" {
		config, err = clientcmd.BuildConfigFromFlags(
			"",
			kubeconfig,
		)
	} else {
		config, err = rest.InClusterConfig()
	}

	if err != nil {
		return nil, err
	}

	clientset, err := kubernetes.NewForConfig(config)

	if err != nil {
		return nil, err
	}

	return &Client{
		Clientset: clientset,
	}, nil
}