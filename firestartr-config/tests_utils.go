package main

import (
	"dagger/firestartr-config/internal/dagger"
	"io/fs"
	"os"
	"path/filepath"
)

// This is a helper function that reads the files from a directory and returns a dagger.Directory
// Dagger cannot read files from testing go system with dag.CurrentModule(),
// so we need to read the files and create a simulated dagger.Directory
func getDir(dirPath string) *dagger.Directory {
	daggerDir := dag.Directory()

	filepath.Walk(dirPath, func(path string, info fs.FileInfo, err error) error {
		if err != nil {
			return err
		}
		if info.IsDir() {
			return nil
		}

		content, err := os.ReadFile(path)
		if err != nil {
			panic(err)
		}

		rel, err := filepath.Rel(dirPath, path)
		if err != nil {
			panic(err)
		}

		daggerDir = daggerDir.WithNewFile(rel, string(content), dagger.DirectoryWithNewFileOpts{
			Permissions: 0o777,
		})

		return nil
	})

	return daggerDir
}

func testFixturesDir() *dagger.Directory {
	return getDir("./fixtures/.firestartr")
}

func testSchemaDirectory() *dagger.Directory {
	return getDir("./testdata/dot-firestartr")
}

func testSchemaProvider() *schemaProvider {
	p, err := newSchemaProvider(DefaultSchemaVersion, "", testSchemaDirectory())
	if err != nil {
		panic(err)
	}
	return p
}

func str(d document, key string) string {
	v, _ := d[key].(string)
	return v
}

func strs(d document, key string) []string {
	items, _ := d[key].([]interface{})
	out := make([]string, 0, len(items))
	for _, item := range items {
		out = append(out, item.(string))
	}
	return out
}

func docs(d document, key string) []document {
	items, _ := d[key].([]interface{})
	out := make([]document, 0, len(items))
	for _, item := range items {
		out = append(out, item.(document))
	}
	return out
}
