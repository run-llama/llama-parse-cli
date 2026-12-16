// File generated from our OpenAPI spec by Stainless. See CONTRIBUTING.md for details.

package cmd

import (
	"context"
	"fmt"

	"github.com/run-llama/llama-parse-cli/internal/apiquery"
	"github.com/run-llama/llama-parse-cli/internal/requestflag"
	"github.com/run-llama/llama-parse-go"
	"github.com/run-llama/llama-parse-go/option"
	"github.com/tidwall/gjson"
	"github.com/urfave/cli/v3"
)

var organizationsUsersSetAccess = requestflag.WithInnerFlags(cli.Command{
	Name:    "set-access",
	Usage:   "Set every role a member holds in the organization, replacing the ones they hold\nnow.",
	Suggest: true,
	Flags: []cli.Flag{
		&requestflag.Flag[string]{
			Name:      "organization-id",
			Required:  true,
			PathParam: "organization_id",
		},
		&requestflag.Flag[string]{
			Name:      "user-id",
			Required:  true,
			PathParam: "user_id",
		},
		&requestflag.Flag[*string]{
			Name:     "organization-role",
			Usage:    "The member's role on the organization, which covers its projects as the role allows. Omit it to give project roles only.",
			BodyPath: "organization_role",
		},
		&requestflag.Flag[[]map[string]any]{
			Name:     "project-role",
			Usage:    "The member's role on each project, beside any organization role.",
			BodyPath: "project_roles",
		},
	},
	Action:          handleOrganizationsUsersSetAccess,
	HideHelpCommand: true,
}, map[string][]requestflag.HasOuterFlag{
	"project-role": {
		&requestflag.InnerFlag[string]{
			Name:       "project-role.project-id",
			Usage:      "The project's ID.",
			InnerField: "project_id",
		},
		&requestflag.InnerFlag[string]{
			Name:       "project-role.role",
			Usage:      "The role on that project.",
			InnerField: "role",
		},
	},
})

func handleOrganizationsUsersSetAccess(ctx context.Context, cmd *cli.Command) error {
	client := llamacloud.NewClient(getDefaultRequestOptions(cmd)...)
	unusedArgs := cmd.Args().Slice()
	if !cmd.IsSet("user-id") && len(unusedArgs) > 0 {
		cmd.Set("user-id", unusedArgs[0])
		unusedArgs = unusedArgs[1:]
	}
	if len(unusedArgs) > 0 {
		return fmt.Errorf("Unexpected extra arguments: %v", unusedArgs)
	}

	options, err := flagOptions(
		cmd,
		apiquery.NestedQueryFormatBrackets,
		apiquery.ArrayQueryFormatRepeat,
		ApplicationJSON,
		false,
	)
	if err != nil {
		return err
	}

	params := llamacloud.OrganizationUserSetAccessParams{
		OrganizationID: cmd.Value("organization-id").(string),
	}

	var res []byte
	options = append(options, option.WithResponseBodyInto(&res))
	_, err = client.Organizations.Users.SetAccess(
		ctx,
		cmd.Value("user-id").(string),
		params,
		options...,
	)
	if err != nil {
		return err
	}

	obj := gjson.ParseBytes(res)
	format := cmd.Root().String("format")
	explicitFormat := cmd.Root().IsSet("format")
	transform := cmd.Root().String("transform")
	return ShowJSON(obj, ShowJSONOpts{
		ExplicitFormat: explicitFormat,
		Format:         format,
		RawOutput:      cmd.Root().Bool("raw-output"),
		Title:          "organizations:users set-access",
		Transform:      transform,
	})
}
