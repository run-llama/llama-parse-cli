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

var organizationsGrantsCreate = cli.Command{
	Name:    "create",
	Usage:   "Grant a member a role on the organization or one of its projects.",
	Suggest: true,
	Flags: []cli.Flag{
		&requestflag.Flag[string]{
			Name:      "organization-id",
			Required:  true,
			PathParam: "organization_id",
		},
		&requestflag.Flag[string]{
			Name:     "role",
			Usage:    "The role to grant.",
			Required: true,
			BodyPath: "role",
		},
		&requestflag.Flag[*string]{
			Name:     "email",
			Usage:    "A pending invitation's email address. Set this or `user_id`.",
			BodyPath: "email",
		},
		&requestflag.Flag[*string]{
			Name:     "project-id",
			Usage:    "The project to grant the role on. Omit it to grant the role on the organization.",
			BodyPath: "project_id",
		},
		&requestflag.Flag[*string]{
			Name:     "user-id",
			Usage:    "The member to grant the role to. Set this or `email`.",
			BodyPath: "user_id",
		},
	},
	Action:          handleOrganizationsGrantsCreate,
	HideHelpCommand: true,
}

var organizationsGrantsUpdate = cli.Command{
	Name:    "update",
	Usage:   "Change the role a grant holds.",
	Suggest: true,
	Flags: []cli.Flag{
		&requestflag.Flag[string]{
			Name:      "organization-id",
			Required:  true,
			PathParam: "organization_id",
		},
		&requestflag.Flag[string]{
			Name:      "grant-id",
			Required:  true,
			PathParam: "grant_id",
		},
		&requestflag.Flag[string]{
			Name:     "role",
			Usage:    "The new role.",
			Required: true,
			BodyPath: "role",
		},
	},
	Action:          handleOrganizationsGrantsUpdate,
	HideHelpCommand: true,
}

var organizationsGrantsList = cli.Command{
	Name:    "list",
	Usage:   "List the grants on an organization and its projects, newest first.",
	Suggest: true,
	Flags: []cli.Flag{
		&requestflag.Flag[string]{
			Name:      "organization-id",
			Required:  true,
			PathParam: "organization_id",
		},
		&requestflag.Flag[*string]{
			Name:      "email",
			Usage:     "Only this pending invitation's grants.",
			QueryPath: "email",
		},
		&requestflag.Flag[bool]{
			Name:      "include-total",
			Usage:     "Include `total_size`, the count of matching items. Adds latency, so leave it off unless you need it.",
			Default:   false,
			QueryPath: "include_total",
		},
		&requestflag.Flag[int64]{
			Name:      "page-size",
			Usage:     "Number of items per page",
			Default:   50,
			QueryPath: "page_size",
		},
		&requestflag.Flag[*string]{
			Name:      "page-token",
			Usage:     "Cursor from the previous page's `next_page_token`.",
			QueryPath: "page_token",
		},
		&requestflag.Flag[*string]{
			Name:      "project-id",
			Usage:     "Only grants on this project.",
			QueryPath: "project_id",
		},
		&requestflag.Flag[*string]{
			Name:      "scope-type",
			Usage:     "Only grants on the organization, or only grants on its projects.",
			QueryPath: "scope_type",
		},
		&requestflag.Flag[*string]{
			Name:      "user-id",
			Usage:     "Only this user's grants.",
			QueryPath: "user_id",
		},
		&requestflag.Flag[int64]{
			Name:  "max-items",
			Usage: "The maximum number of items to return (use -1 for unlimited).",
		},
	},
	Action:          handleOrganizationsGrantsList,
	HideHelpCommand: true,
}

var organizationsGrantsDelete = cli.Command{
	Name:    "delete",
	Usage:   "Delete a grant.",
	Suggest: true,
	Flags: []cli.Flag{
		&requestflag.Flag[string]{
			Name:      "organization-id",
			Required:  true,
			PathParam: "organization_id",
		},
		&requestflag.Flag[string]{
			Name:      "grant-id",
			Required:  true,
			PathParam: "grant_id",
		},
	},
	Action:          handleOrganizationsGrantsDelete,
	HideHelpCommand: true,
}

func handleOrganizationsGrantsCreate(ctx context.Context, cmd *cli.Command) error {
	client := llamacloud.NewClient(getDefaultRequestOptions(cmd)...)
	unusedArgs := cmd.Args().Slice()
	if !cmd.IsSet("organization-id") && len(unusedArgs) > 0 {
		cmd.Set("organization-id", unusedArgs[0])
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

	params := llamacloud.OrganizationGrantNewParams{}

	var res []byte
	options = append(options, option.WithResponseBodyInto(&res))
	_, err = client.Organizations.Grants.New(
		ctx,
		cmd.Value("organization-id").(string),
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
		Title:          "organizations:grants create",
		Transform:      transform,
	})
}

func handleOrganizationsGrantsUpdate(ctx context.Context, cmd *cli.Command) error {
	client := llamacloud.NewClient(getDefaultRequestOptions(cmd)...)
	unusedArgs := cmd.Args().Slice()
	if !cmd.IsSet("grant-id") && len(unusedArgs) > 0 {
		cmd.Set("grant-id", unusedArgs[0])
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

	params := llamacloud.OrganizationGrantUpdateParams{
		OrganizationID: cmd.Value("organization-id").(string),
	}

	var res []byte
	options = append(options, option.WithResponseBodyInto(&res))
	_, err = client.Organizations.Grants.Update(
		ctx,
		cmd.Value("grant-id").(string),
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
		Title:          "organizations:grants update",
		Transform:      transform,
	})
}

func handleOrganizationsGrantsList(ctx context.Context, cmd *cli.Command) error {
	client := llamacloud.NewClient(getDefaultRequestOptions(cmd)...)
	unusedArgs := cmd.Args().Slice()
	if !cmd.IsSet("organization-id") && len(unusedArgs) > 0 {
		cmd.Set("organization-id", unusedArgs[0])
		unusedArgs = unusedArgs[1:]
	}
	if len(unusedArgs) > 0 {
		return fmt.Errorf("Unexpected extra arguments: %v", unusedArgs)
	}

	options, err := flagOptions(
		cmd,
		apiquery.NestedQueryFormatBrackets,
		apiquery.ArrayQueryFormatRepeat,
		EmptyBody,
		false,
	)
	if err != nil {
		return err
	}

	params := llamacloud.OrganizationGrantListParams{}

	format := cmd.Root().String("format")
	explicitFormat := cmd.Root().IsSet("format")
	transform := cmd.Root().String("transform")
	if format == "raw" {
		var res []byte
		options = append(options, option.WithResponseBodyInto(&res))
		_, err = client.Organizations.Grants.List(
			ctx,
			cmd.Value("organization-id").(string),
			params,
			options...,
		)
		if err != nil {
			return err
		}
		obj := gjson.ParseBytes(res)
		return ShowJSON(obj, ShowJSONOpts{
			ExplicitFormat: explicitFormat,
			Format:         format,
			RawOutput:      cmd.Root().Bool("raw-output"),
			Title:          "organizations:grants list",
			Transform:      transform,
		})
	} else {
		iter := client.Organizations.Grants.ListAutoPaging(
			ctx,
			cmd.Value("organization-id").(string),
			params,
			options...,
		)
		maxItems := int64(-1)
		if cmd.IsSet("max-items") {
			maxItems = cmd.Value("max-items").(int64)
		}
		return ShowJSONIterator(iter, maxItems, ShowJSONOpts{
			ExplicitFormat: explicitFormat,
			Format:         format,
			RawOutput:      cmd.Root().Bool("raw-output"),
			Title:          "organizations:grants list",
			Transform:      transform,
		})
	}
}

func handleOrganizationsGrantsDelete(ctx context.Context, cmd *cli.Command) error {
	client := llamacloud.NewClient(getDefaultRequestOptions(cmd)...)
	unusedArgs := cmd.Args().Slice()
	if !cmd.IsSet("grant-id") && len(unusedArgs) > 0 {
		cmd.Set("grant-id", unusedArgs[0])
		unusedArgs = unusedArgs[1:]
	}
	if len(unusedArgs) > 0 {
		return fmt.Errorf("Unexpected extra arguments: %v", unusedArgs)
	}

	options, err := flagOptions(
		cmd,
		apiquery.NestedQueryFormatBrackets,
		apiquery.ArrayQueryFormatRepeat,
		EmptyBody,
		false,
	)
	if err != nil {
		return err
	}

	params := llamacloud.OrganizationGrantDeleteParams{
		OrganizationID: cmd.Value("organization-id").(string),
	}

	return client.Organizations.Grants.Delete(
		ctx,
		cmd.Value("grant-id").(string),
		params,
		options...,
	)
}
