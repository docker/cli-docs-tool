// Copyright 2026 cli-docs-tool authors
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//     http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.

package main

import (
	"github.com/docker/cli-docs-tool/annotation"
	"github.com/spf13/cobra"
)

// newRootCommand attaches the plugin to docker so documentation includes
// the full command path. Plugin mode skips the docker page itself.
func newRootCommand() *cobra.Command {
	root := &cobra.Command{Use: "docker"}
	demo := &cobra.Command{Use: "demo", Short: "Manage demo projects"}
	demo.PersistentFlags().Bool("debug", false, "Enable debug output")
	root.AddCommand(demo)

	// A non-nil Run distinguishes runnable commands from help topics.
	noop := func(*cobra.Command, []string) {}
	create := &cobra.Command{
		Use:   "create [OPTIONS] NAME",
		Short: "Create a project",
		Args:  cobra.ExactArgs(1),
		Run:   noop,
	}
	flags := create.Flags()
	flags.Int("replicas", 1, "Number of replicas")
	flags.StringSliceP("label", "l", nil, "Set project labels")
	flags.String("region", "", "Select a region")
	flags.Lookup("region").Annotations = map[string][]string{
		annotation.DefaultValue: {"Current region"},
	}

	list := &cobra.Command{
		Use:     "ls [OPTIONS]",
		Aliases: []string{"list"},
		Short:   "List projects",
		Run:     noop,
	}
	list.Flags().BoolP("all", "a", false, "Include archived projects")
	list.Flags().Bool("verbose", false, "Include debug output")
	list.Flags().Lookup("verbose").Deprecated = "use --debug instead"

	config := &cobra.Command{Use: "config", Short: "Manage project defaults"}
	config.AddCommand(&cobra.Command{
		Use:   "get KEY",
		Short: "Print a default value",
		Args:  cobra.ExactArgs(1),
		Run:   noop,
	})
	demo.AddCommand(create, list, config, &cobra.Command{
		Use:    "diagnose",
		Short:  "Print diagnostic information",
		Hidden: true,
		Run:    noop,
	})
	return root
}
