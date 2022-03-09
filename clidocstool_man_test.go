// Copyright 2024 cli-docs-tool authors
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
	"regexp"
	"strconv"
	"testing"
	"time"

	"github.com/spf13/cobra/doc"
)

func TestGenManTree(t *testing.T) {
	setup()
	tmpdir := t.TempDir()

	epoch := time.Date(2020, time.January, 10, 0, 0, 0, 0, time.UTC)
	t.Setenv("SOURCE_DATE_EPOCH", strconv.FormatInt(epoch.Unix(), 10))

	if err := copyFile(filepath.Join("fixtures", "buildx_stop.pre.md"), filepath.Join(tmpdir, "buildx_stop.md")); err != nil {
		t.Fatal(err)
	}

	c, err := New(Options{
		Root:      dockerCmd,
		SourceDir: tmpdir,
		Plugin:    false,
		ManHeader: &doc.GenManHeader{
			Title:   "DOCKER",
			Section: "1",
			Source:  "Docker Community",
			Manual:  "Docker User Manuals",
		},
	})
	if err != nil {
		t.Fatal(err)
	}

	if err := c.GenManTree(dockerCmd); err != nil {
		t.Fatal(err)
	}

	seen := make(map[string]struct{})
	remanpage := regexp.MustCompile(`\.\d+$`)

	err = filepath.Walk("fixtures", func(path string, info fs.FileInfo, err error) error {
		if err != nil {
			return err
		}
		fname := filepath.Base(path)
		// ignore dirs and any file that is not a manpage
		if info.IsDir() || !remanpage.MatchString(fname) {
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
		// ignore dirs and any file that is not a manpage
		if info.IsDir() || !remanpage.MatchString(fname) {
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
