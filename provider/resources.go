// Copyright 2016-2018, Pulumi Corporation.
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

package snowflake

import (
	"bytes"
	"fmt"
	"os"
	"path"
	"slices"
	"strings"

	// embed is used to store bridge-metadata.json in the compiled binary
	_ "embed"

	snowflake "github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/provider"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/provider/previewfeatures"

	"github.com/pulumi/pulumi-terraform-bridge/v3/pkg/tfbridge"
	"github.com/pulumi/pulumi-terraform-bridge/v3/pkg/tfbridge/info"
	"github.com/pulumi/pulumi-terraform-bridge/v3/pkg/tfbridge/tokens"
	"github.com/pulumi/pulumi-terraform-bridge/v3/pkg/tfgen"
	shimv2 "github.com/pulumi/pulumi-terraform-bridge/v3/pkg/tfshim/sdk-v2"

	"github.com/pulumi/pulumi-snowflake/provider/v2/pkg/version"
)

// all of the token components used below.
const (
	// packages:
	mainPkg = "snowflake"
	// modules:
	mainMod = "index" // the y module
)

// Provider returns additional overlaid schema and metadata associated with the provider..
func Provider() info.Provider {
	// Instantiate the Terraform provider
	tfProvider := snowflake.Provider()
	description := tfProvider.Schema["preview_features_enabled"].Description
	for _, feature := range previewfeatures.ValidPreviewFeatures {
		description = strings.ReplaceAll(
			description,
			"`"+feature+"`",
			"<code>"+feature+"</code>",
		)
	}
	tfProvider.Schema["preview_features_enabled"].Description = description
	p := shimv2.NewProvider(tfProvider)

	// Create a Pulumi provider mapping
	prov := info.Provider{
		P:                p,
		Name:             "snowflake",
		Description:      "A Pulumi package for creating and managing snowflake cloud resources.",
		Keywords:         []string{"pulumi", "snowflake"},
		License:          "Apache-2.0",
		Homepage:         "https://pulumi.io",
		GitHubOrg:        "Snowflake-Labs",
		UpstreamRepoPath: "./upstream",
		Repository:       "https://github.com/pulumi/pulumi-snowflake",
		Version:          version.Version,
		DocRules:         &info.DocRule{EditRules: docEditRules},
		Config: map[string]*info.Schema{
			// Fix pluralization.
			//
			// Previously was "previewFeaturesEnableds".
			"preview_features_enabled": {Name: "previewFeaturesEnabled"},

			"host":                   {Default: &info.Default{EnvVars: []string{"SNOWFLAKE_HOST"}}},
			"password":               {Default: &info.Default{EnvVars: []string{"SNOWFLAKE_PASSWORD"}}},
			"port":                   {Default: &info.Default{EnvVars: []string{"SNOWFLAKE_PORT"}}},
			"private_key_passphrase": {Default: &info.Default{EnvVars: []string{"SNOWFLAKE_PRIVATE_KEY_PASSPHRASE"}}},
			"protocol":               {Default: &info.Default{EnvVars: []string{"SNOWFLAKE_PROTOCOL"}}},
			"role":                   {Default: &info.Default{EnvVars: []string{"SNOWFLAKE_ROLE"}}},
			"warehouse":              {Default: &info.Default{EnvVars: []string{"SNOWFLAKE_WAREHOUSE"}}},
		},
		Resources: map[string]*info.Resource{
			"snowflake_execute": {Fields: map[string]*info.Schema{
				// Workaround for https://github.com/pulumi/pulumi/issues/13294
				"execute": {CSharpName: "ExecuteSQL"},
			}},
		},
		DataSources: map[string]*info.DataSource{
			// Because "privatelink" is translated to "PrivateLink", this must be manually mapped.
			"snowflake_system_get_privatelink_config": {
				Tok: tfbridge.MakeDataSource(mainPkg, mainMod, "getSystemGetPrivateLinkConfig"),
			},
		},
		JavaScript: &info.JavaScript{
			DevDependencies: map[string]string{
				"@types/node": "^10.0.0",
				"@types/mime": "^2.0.0",
			},
			RespectSchemaVersion: true,
		},
		Python: &info.Python{
			RespectSchemaVersion: true,
			PyProject:            struct{ Enabled bool }{true},
		},

		Golang: &info.Golang{
			ImportBasePath: path.Join(
				fmt.Sprintf("github.com/pulumi/pulumi-%[1]s/sdk/", mainPkg),
				tfbridge.GetModuleMajorVersion(version.Version),
				"go",
				mainPkg,
			),
			GenerateResourceContainerTypes: true,
			RespectSchemaVersion:           true,
		},
		CSharp: &info.CSharp{
			RespectSchemaVersion: true,
			PackageReferences: map[string]string{
				"Pulumi": "3.*",
			},
		}, MetadataInfo: info.NewProviderMetadata(metadata),
	}

	prov.MustComputeTokens(tokens.SingleModule("snowflake_",
		mainMod, tokens.MakeStandard(mainPkg)))

	prov.MustApplyAutoAliases()

	prov.SetAutonaming(255, "-")

	return prov
}

const indexPath = "index.md"

func docEditRules(defaults []info.DocsEdit) []info.DocsEdit {
	//nolint:lll
	const (
		roadmap = `-> **Note** The current roadmap is available in our GitHub repository: [ROADMAP.md](https://github.com/snowflakedb/terraform-provider-snowflake/blob/main/ROADMAP.md).
`
		migration = `~> **Note** Please check the [migration guide](https://github.com/snowflakedb/terraform-provider-snowflake/blob/main/MIGRATION_GUIDE.md) when changing the version of the provider.
`
	)
	fixInvalidEdits := []info.DocsEdit{}
	for _, feature := range previewfeatures.ValidPreviewFeatures {
		invalidConverted := strings.ReplaceAll(feature, "datasource", "function")
		valid := "<code>" + feature + "</code>"
		fixInvalidEdits = append(fixInvalidEdits, info.DocsEdit{
			Path:  indexPath,
			Phase: info.PostCodeTranslation,
			Edit: func(_ string, content []byte) ([]byte, error) {
				return bytes.ReplaceAll(content, []byte("`"+invalidConverted+"`"), []byte(valid)), nil
			},
		})
	}
	edits := []info.DocsEdit{
		removeLiteralFromIndex(roadmap),
		removeLiteralFromIndex(migration),
		removeSnowflakeSupport,
		removeSupportedArchitectures,
		fixExample,
		removeMainTf,
		fixUpstreamLinks,
	}
	return slices.Concat(edits, defaults, fixInvalidEdits, []info.DocsEdit{restoreUpstreamRepoURLs})
}

func removeLiteralFromIndex(s string) info.DocsEdit {
	b := []byte(s)
	return info.DocsEdit{
		Path: indexPath,
		Edit: func(_ string, content []byte) ([]byte, error) {
			dst := bytes.ReplaceAll(content, b, nil)
			if len(dst) == len(content) {
				return nil, fmt.Errorf("could not find %q to remove", s)
			}
			return dst, nil
		},
	}
}

// Separates multiple "provider" declarations in top-level example
var fixExample = info.DocsEdit{
	Path: indexPath,
	Edit: func(_ string, content []byte) ([]byte, error) {
		replacesDir := "docs/index-md-replaces/"

		input, err := os.ReadFile(replacesDir + "example-input.md")
		if err != nil {
			return nil, err
		}
		desired, err := os.ReadFile(replacesDir + "example-desired.md")
		if err != nil {
			return nil, err
		}
		if bytes.Contains(content, input) {
			content = bytes.ReplaceAll(
				content,
				input,
				desired,
			)
		} else {
			// Hard error to ensure we keep this content up to date
			return nil, fmt.Errorf("could not find text in upstream index.md, "+ //nolint:staticcheck // user-facing
				"please verify file content at %s\n*****\n%s\n*****\n", replacesDir+"example-input.md", string(input))
		}
		return content, nil
	},
}

var removeMainTf = info.DocsEdit{
	Path: indexPath,
	Edit: func(_ string, content []byte) ([]byte, error) {
		removeBytes := []byte(" in `main.tf` in a configuration directory")
		return bytes.ReplaceAll(content, removeBytes, nil), nil
	},
}

// We do not want to send Pulumi users to Snowflake support
var removeSnowflakeSupport = info.DocsEdit{
	Path: indexPath,
	Edit: func(_ string, content []byte) ([]byte, error) {
		return tfgen.SkipSectionByHeaderContent(content, func(headerText string) bool {
			return headerText == "Support"
		})
	},
}

// This has TF/hashicorp-specific instructions in it
var removeSupportedArchitectures = info.DocsEdit{
	Path: indexPath,
	Edit: func(_ string, content []byte) ([]byte, error) {
		return tfgen.SkipSectionByHeaderContent(content, func(headerText string) bool {
			return headerText == "Supported architectures"
		})
	},
}

// Upstream index.md links to migration guide anchors that omit the heading's
// "(new feature)" prefix, so the links land at the top of the guide.
var fixUpstreamLinks = info.DocsEdit{
	Path: indexPath,
	Edit: func(_ string, content []byte) ([]byte, error) {
		return []byte(strings.NewReplacer(
			"MIGRATION_GUIDE.md#opt-in-experiment-parse-snowflake_object_parameter-values-on-set",
			"MIGRATION_GUIDE.md#new-feature-opt-in-experiment-parse-snowflake_object_parameter-values-on-set",
			"MIGRATION_GUIDE.md#opt-in-experiment-internal-quoting-for-snowflake_account_parameter",
			"MIGRATION_GUIDE.md#new-feature-opt-in-experiment-internal-quoting-for-snowflake_account_parameter",
		).Replace(string(content))), nil
	},
}

// The bridge's Terraform-to-Pulumi word replacement rewrites literal upstream
// identifiers and repo URLs into names that don't exist (including the Go driver
// application name reported in Snowflake Trust Center). The bridge also wraps a
// bare URL in angle brackets, and upstream follows one with ")", which ends up inside them.
var restoreUpstreamRepoURLs = info.DocsEdit{
	Path:  indexPath,
	Phase: info.PostCodeTranslation,
	Edit: func(_ string, content []byte) ([]byte, error) {
		return []byte(strings.NewReplacer(
			"github.com/snowflakedb/pulumi-provider-snowflake",
			"github.com/snowflakedb/terraform-provider-snowflake",
			"/issues/3332)>",
			"/issues/3332>)",
			"Go-<driver version>-pulumi-provider-snowflake",
			"Go-<driver version>-terraform-provider-snowflake",
		).Replace(string(content))), nil
	},
}

//go:embed cmd/pulumi-resource-snowflake/bridge-metadata.json
var metadata []byte
