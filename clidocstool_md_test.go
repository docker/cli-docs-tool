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

package clidocstool

import (
	"io/fs"
	"path/filepath"
	"strings"
	"testing"
)

func TestGenMarkdownTree(t *testing.T) {
	setup()
	tmpdir := t.TempDir()

	err := copyFile(filepath.Join("fixtures", "buildx_stop.pre.md"), filepath.Join(tmpdir, "buildx_stop.md"))
	if err != nil {
		t.Fatal(err)
	}

	c, err := New(Options{
		Root:      dockerCmd,
		SourceDir: tmpdir,
		Plugin:    false,
	})
	if err != nil {
		t.Fatal(err)
	}
	if err := c.GenMarkdownTree(dockerCmd); err != nil {
		t.Fatal(err)
	}

	seen := make(map[string]struct{})

	err = filepath.Walk("fixtures", func(path string, info fs.FileInfo, err error) error {
		if err != nil {
			return err
		}
		fname := filepath.Base(path)
		// ignore dirs, .pre.md files and any file that is not a .md file
		if info.IsDir() || !strings.HasSuffix(fname, ".md") || strings.HasSuffix(fname, ".pre.md") {
			return nil
		}
		t.Run(fname, func(t *testing.T) {
			seen[fname] = struct{}{}
			compareFiles(t, path, filepath.Join(tmpdir, fname))
		})
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}

	err = filepath.Walk(tmpdir, func(path string, info fs.FileInfo, err error) error {
		if err != nil {
			return err
		}
		fname := filepath.Base(path)
		// ignore dirs, .pre.md files and any file that is not a .md file
		if info.IsDir() || !strings.HasSuffix(fname, ".md") || strings.HasSuffix(fname, ".pre.md") {
			return nil
		}
		t.Run("seen_"+fname, func(t *testing.T) {
			if _, ok := seen[fname]; !ok {
				t.Errorf("file %s not found in fixtures", fname)
			}
		})
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
}
