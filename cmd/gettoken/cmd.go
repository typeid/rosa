// Copyright Red Hat
// SPDX-License-Identifier: Apache-2.0

// Package gettoken implements the credential plugin that kubeconfigs written
// by `rosa create kubeconfig` invoke. It is hidden because kubectl calls it,
// not people.
package gettoken

import (
	"encoding/json"
	"os"

	"github.com/spf13/cobra"

	"github.com/openshift/rosa/pkg/arguments"
	"github.com/openshift/rosa/pkg/reporter"
	"github.com/openshift/rosa/pkg/rosa"
	"github.com/openshift/rosa/pkg/seaplane"
)

var clusterName string

var Cmd = makeCmd()

func makeCmd() *cobra.Command {
	return &cobra.Command{
		Use:    "get-token",
		Short:  "Print an AWS IAM exec credential for a hosted cluster.",
		Long:   "Print a client.authentication.k8s.io ExecCredential for a hosted cluster, for use as a kubectl credential plugin.",
		Hidden: true,
		Run:    run,
		Args:   cobra.NoArgs,
	}
}

func init() {
	flags := Cmd.Flags()
	flags.StringVarP(&clusterName, "cluster", "c", "", "Name of the cluster.")
	_ = Cmd.MarkFlagRequired("cluster")
	arguments.AddRegionFlag(flags)
	arguments.AddProfileFlag(flags)
}

func run(cmd *cobra.Command, _ []string) {
	report := reporter.CreateReporter()
	if !seaplane.Enabled() {
		report.Errorf("rosa get-token requires a Platform API v2 endpoint")
		os.Exit(1)
	}
	credential, err := seaplane.ClusterToken(cmd.Context(), rosa.NewRuntime().WithSeaplane().SeaplaneClient, clusterName)
	if err != nil {
		report.Errorf("%s", err)
		os.Exit(1)
	}
	if err := json.NewEncoder(cmd.OutOrStdout()).Encode(credential); err != nil {
		report.Errorf("%s", err)
		os.Exit(1)
	}
}
