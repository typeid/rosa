// Copyright Red Hat
// SPDX-License-Identifier: Apache-2.0

package kubeconfig

import (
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
		Use:   "kubeconfig",
		Short: "Create a kubeconfig for AWS IAM login to a hosted cluster.",
		Long: "Create a kubeconfig that authenticates to a hosted cluster with your AWS IAM identity. " +
			"The kubeconfig calls the ROSA CLI as a credential plugin, so oc and kubectl obtain and " +
			"refresh short-lived tokens from your AWS credentials.",
		Example: `  # Write a kubeconfig for a cluster named "mycluster"
  rosa create kubeconfig --cluster=mycluster > kubeconfig`,
		Run:  run,
		Args: cobra.NoArgs,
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
		report.Errorf("rosa create kubeconfig requires a Platform API v2 endpoint")
		os.Exit(1)
	}
	config, err := seaplane.ClusterKubeconfig(cmd.Context(), rosa.NewRuntime().WithSeaplane().SeaplaneClient,
		clusterName, seaplane.ExplicitURL(), arguments.GetRegion(), arguments.GetProfile())
	if err != nil {
		report.Errorf("%s", err)
		os.Exit(1)
	}
	if _, err := cmd.OutOrStdout().Write(config); err != nil {
		report.Errorf("%s", err)
		os.Exit(1)
	}
}
