package main

import (
	"context"
	"testing"
)

func TestNewImage(t *testing.T) {

	ctx := context.Background()

	t.Run("DefaultsToFirestartrSlimImage", func(t *testing.T) {

		m := New(ctx, dag.Directory(), dag.Directory(), dag.Directory())

		if m.Config.Image != FIRESTARTR_DOCKER_IMAGE {
			t.Errorf("Expected image %s, got %s", FIRESTARTR_DOCKER_IMAGE, m.Config.Image)
		}

		if FIRESTARTR_DOCKER_IMAGE != "ghcr.io/firestartr-pro/firestartr:v3.2.0_slim" {
			t.Errorf("Unexpected default image %s", FIRESTARTR_DOCKER_IMAGE)
		}
	})

	t.Run("ConfigFileImageOverridesDefault", func(t *testing.T) {

		override := "ghcr.io/firestartr-pro/firestartr:v3.1.1_slim"

		valuesDir := dag.Directory().
			WithNewFile(".github/hydrate_tfworkspaces_config.yaml", "image: "+override+"\n")

		m := New(ctx, valuesDir, dag.Directory(), dag.Directory())

		if m.Config.Image != override {
			t.Errorf("Expected image %s, got %s", override, m.Config.Image)
		}
	})

	t.Run("ConfigFileWithoutImageKeepsDefault", func(t *testing.T) {

		valuesDir := dag.Directory().
			WithNewFile(".github/hydrate_tfworkspaces_config.yaml", "{}\n")

		m := New(ctx, valuesDir, dag.Directory(), dag.Directory())

		if m.Config.Image != FIRESTARTR_DOCKER_IMAGE {
			t.Errorf("Expected image %s, got %s", FIRESTARTR_DOCKER_IMAGE, m.Config.Image)
		}
	})
}
