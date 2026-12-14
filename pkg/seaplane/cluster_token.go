// Copyright Red Hat
// SPDX-License-Identifier: Apache-2.0

package seaplane

import (
	"context"
	"encoding/json"
	"fmt"
	"net"
	"strconv"
	"time"

	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	clientauthentication "k8s.io/client-go/pkg/apis/clientauthentication/v1"
	clientcmdapi "k8s.io/client-go/tools/clientcmd/api"
	clientcmdlatest "k8s.io/client-go/tools/clientcmd/api/latest"

	seaplaneclientset "github.com/openshift-online/rosa-seaplane-api/clientset"
	"github.com/openshift-online/rosa-seaplane-api/clientset/platform"
)

func ClusterToken(ctx context.Context, client seaplaneclientset.Interface, name string) (*clientauthentication.ExecCredential, error) {
	data, err := client.SeaplaneV1alpha1().RESTClient().Post().
		Resource("clusters").Name(name).SubResource("token").DoRaw(ctx)
	if err != nil {
		return nil, fmt.Errorf("request cluster token: %w", err)
	}
	var response struct {
		Token               string    `json:"token"`
		ExpirationTimestamp time.Time `json:"expirationTimestamp"`
	}
	if err := json.Unmarshal(data, &response); err != nil {
		return nil, fmt.Errorf("decode cluster token response: %w", err)
	}
	if response.Token == "" || !response.ExpirationTimestamp.After(time.Now()) {
		return nil, fmt.Errorf("platform API returned missing or expired cluster credentials")
	}

	expiration := metav1.NewTime(response.ExpirationTimestamp)
	return &clientauthentication.ExecCredential{
		TypeMeta: metav1.TypeMeta{APIVersion: clientauthentication.SchemeGroupVersion.String(), Kind: "ExecCredential"},
		Status: &clientauthentication.ExecCredentialStatus{
			Token:               response.Token,
			ExpirationTimestamp: &expiration,
		},
	}, nil
}

func ClusterKubeconfig(ctx context.Context, client seaplaneclientset.Interface, name, apiURL, region, profile string) ([]byte, error) {
	cluster, err := client.SeaplaneV1alpha1().Clusters().Get(ctx, name, platform.GetOptions{})
	if err != nil {
		return nil, fmt.Errorf("get target cluster: %w", err)
	}
	endpoint := cluster.Status.ControlPlaneEndpoint
	if endpoint.Host == "" {
		return nil, fmt.Errorf("cluster %q has no control plane endpoint yet", name)
	}
	port := endpoint.Port
	if port == 0 {
		port = 6443
	}

	execArgs := []string{"get-token", "--cluster", name, "--seaplane-url", apiURL, "--region", region}
	if profile != "" {
		execArgs = append(execArgs, "--profile", profile)
	}
	config := clientcmdapi.NewConfig()
	config.Clusters[name] = &clientcmdapi.Cluster{Server: "https://" + net.JoinHostPort(endpoint.Host, strconv.Itoa(int(port)))}
	config.AuthInfos[name] = &clientcmdapi.AuthInfo{Exec: &clientcmdapi.ExecConfig{
		Command:         "rosa",
		Args:            execArgs,
		APIVersion:      clientauthentication.SchemeGroupVersion.String(),
		InteractiveMode: clientcmdapi.NeverExecInteractiveMode,
	}}
	config.Contexts[name] = &clientcmdapi.Context{Cluster: name, AuthInfo: name}
	config.CurrentContext = name
	// Equivalent to clientcmd.Write, without vendoring the kubeconfig loading,
	// merging and validation machinery that comes with that package.
	return runtime.Encode(clientcmdlatest.Codec, config)
}
