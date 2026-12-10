// Copyright (c) Cruxstack
// SPDX-License-Identifier: MPL-2.0

package provider

import (
	"context"
	"os"
	"path/filepath"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-go/tftypes"
)

func readArtifact(t *testing.T, m artifactResourceModel) (artifactResourceModel, bool) {
	t.Helper()
	ctx := context.Background()
	r := &artifactResource{}

	var sr resource.SchemaResponse
	r.Schema(ctx, resource.SchemaRequest{}, &sr)

	state := tfsdk.State{Schema: sr.Schema, Raw: tftypes.NewValue(sr.Schema.Type().TerraformType(ctx), nil)}
	if diags := state.Set(ctx, &m); diags.HasError() {
		t.Fatalf("setting state: %v", diags)
	}

	resp := &resource.ReadResponse{State: state}
	r.Read(ctx, resource.ReadRequest{State: state}, resp)
	if resp.Diagnostics.HasError() {
		t.Fatalf("read: %v", resp.Diagnostics)
	}
	if resp.State.Raw.IsNull() {
		return artifactResourceModel{}, false
	}

	var got artifactResourceModel
	if diags := resp.State.Get(ctx, &got); diags.HasError() {
		t.Fatalf("getting state: %v", diags)
	}
	return got, true
}

func artifactModel(path, sum string) artifactResourceModel {
	str := func(s string) types.String {
		if s == "" {
			return types.StringNull()
		}
		return types.StringValue(s)
	}
	return artifactResourceModel{
		ID:              str(sum),
		BuildContext:    types.StringValue("assets"),
		Dockerfile:      types.StringValue("Dockerfile"),
		Target:          types.StringNull(),
		BuildArgs:       types.MapNull(types.StringType),
		ArtifactSrcPath: types.StringValue("/tmp/package.zip"),
		ArtifactSrcType: types.StringValue("zip"),
		ArtifactDstPath: types.StringValue(path),
		Triggers:        types.MapNull(types.StringType),
		ArtifactPath:    str(path),
		ArtifactSHA256:  str(sum),
		ContextDigest:   types.StringNull(),
	}
}

func TestArtifactReadKeepsBuiltState(t *testing.T) {
	dir := t.TempDir()
	const recorded = "recorded-sha"

	t.Run("missing file", func(t *testing.T) {
		got, ok := readArtifact(t, artifactModel(filepath.Join(dir, "missing.zip"), recorded))
		if !ok || got.ArtifactSHA256.ValueString() != recorded {
			t.Fatalf("got kept=%v sha=%q, want state kept with %q", ok, got.ArtifactSHA256.ValueString(), recorded)
		}
	})

	t.Run("different file", func(t *testing.T) {
		p := filepath.Join(dir, "other.zip")
		if err := os.WriteFile(p, []byte("another build"), 0o644); err != nil {
			t.Fatal(err)
		}
		got, ok := readArtifact(t, artifactModel(p, recorded))
		if !ok || got.ArtifactSHA256.ValueString() != recorded {
			t.Fatalf("got kept=%v sha=%q, want state kept with %q", ok, got.ArtifactSHA256.ValueString(), recorded)
		}
	})
}

func TestArtifactReadImport(t *testing.T) {
	dir := t.TempDir()

	t.Run("existing file", func(t *testing.T) {
		p := filepath.Join(dir, "package.zip")
		if err := os.WriteFile(p, []byte("package"), 0o644); err != nil {
			t.Fatal(err)
		}
		want, err := sha256File(p)
		if err != nil {
			t.Fatal(err)
		}
		got, ok := readArtifact(t, artifactModel(p, ""))
		if !ok || got.ArtifactSHA256.ValueString() != want || got.ID.ValueString() != want {
			t.Fatalf("got kept=%v sha=%q id=%q, want %q", ok, got.ArtifactSHA256.ValueString(), got.ID.ValueString(), want)
		}
	})

	t.Run("missing file", func(t *testing.T) {
		if _, ok := readArtifact(t, artifactModel(filepath.Join(dir, "missing.zip"), "")); ok {
			t.Fatal("want state removed when importing a missing file")
		}
	})
}
