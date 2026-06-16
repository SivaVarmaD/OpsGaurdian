package kubernetes

import (
	"context"
	"fmt"
	"time"

	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
)

func (c *Client) RestartDeployment(
	ctx context.Context,
	namespace string,
	deploymentName string,
) error {

	deployment, err := c.Clientset.
		AppsV1().
		Deployments(namespace).
		Get(
			ctx,
			deploymentName,
			metav1.GetOptions{},
		)

	if err != nil {
		return err
	}

	if deployment.Spec.Template.Annotations == nil {
		deployment.Spec.Template.Annotations =
			map[string]string{}
	}

	deployment.Spec.Template.Annotations[
		"kubectl.kubernetes.io/restartedAt",
	] = time.Now().Format(time.RFC3339)

	_, err = c.Clientset.
		AppsV1().
		Deployments(namespace).
		Update(
			ctx,
			deployment,
			metav1.UpdateOptions{},
		)

	if err != nil {
		return err
	}

	return nil
}

func (c *Client) ScaleDeployment(
	ctx context.Context,
	namespace string,
	deploymentName string,
	replicas int32,
) error {

	deployment, err := c.Clientset.
		AppsV1().
		Deployments(namespace).
		Get(
			ctx,
			deploymentName,
			metav1.GetOptions{},
		)

	if err != nil {
		return err
	}

	deployment.Spec.Replicas = &replicas

	_, err = c.Clientset.
		AppsV1().
		Deployments(namespace).
		Update(
			ctx,
			deployment,
			metav1.UpdateOptions{},
		)

	if err != nil {
		return err
	}

	return nil
}

func (c *Client) DeploymentExists(
	ctx context.Context,
	namespace string,
	name string,
) error {

	_, err := c.Clientset.
		AppsV1().
		Deployments(namespace).
		Get(
			ctx,
			name,
			metav1.GetOptions{},
		)

	if err != nil {
		return fmt.Errorf(
			"deployment not found: %w",
			err,
		)
	}

	return nil
}