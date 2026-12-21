// Copyright 2021 cli-docs-tool authors
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//    http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.

// Package main demonstrates how to generate reference documentation
// for a fictional Docker CLI plugin.
package main

import (
	"log"

	clidocstool "github.com/docker/cli-docs-tool"
	"github.com/spf13/cobra/doc"
)

func main() {
	if err := generate("docs", "generated"); err != nil {
		log.Fatal(err)
	}
}

// generate generates Markdown in mdDir, and YAML and man pages in targetDir.
func generate(mdDir, targetDir string) error {
	root := newRootCommand()
	opts := clidocstool.Options{
		Root:      root,
		Plugin:    true,
		SourceDir: "docs",
		TargetDir: mdDir,
		ManHeader: &doc.GenManHeader{Title: "DOCKER-DEMO", Section: "1"},
	}

	// Update the Markdown files, preserving handwritten content outside
	// the generation markers.
	client, err := clidocstool.New(opts)
	if err != nil {
		return err
	}
	if err := client.GenMarkdownTree(root); err != nil {
		return err
	}

	// Generate YAML and man pages in a separate directory.
	opts.TargetDir = targetDir
	client, err = clidocstool.New(opts)
	if err != nil {
		return err
	}
	if err := client.GenYamlTree(root); err != nil {
		return err
	}
	return client.GenManTree(root)
}
