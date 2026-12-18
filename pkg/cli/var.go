package cli

import (
	"errors"
	"strings"

	"github.com/hirosassa/tfcmt-gitlab/pkg/config"
	"github.com/urfave/cli/v3"
)

func parseVarOpts(vars []string, varsM map[string]string) error {
	for _, v := range vars {
		a := strings.Index(v, ":")
		if a == -1 {
			return errors.New("the value of var option is invalid. the format should be '<name>:<value>': " + v)
		}
		varsM[v[:a]] = v[a+1:]
	}
	return nil
}

func parseOpts(cmd *cli.Command, cfg *config.Config) error {
	if namespace := cmd.String("namespace"); namespace != "" {
		cfg.CI.NameSpace = namespace
	}

	if project := cmd.String("project"); project != "" {
		cfg.CI.Project = project
	}

	if sha := cmd.String("sha"); sha != "" {
		cfg.CI.SHA = sha
	}

	if mr := cmd.Int("mr"); mr != 0 {
		cfg.CI.MRNumber = mr
	}

	if cmd.IsSet("patch") {
		cfg.PlanPatch = cmd.Bool("patch")
	}

	if buildURL := cmd.String("build-url"); buildURL != "" {
		cfg.CI.Link = buildURL
	}

	if cmd.IsSet("skip-no-changes") {
		cfg.Terraform.Plan.WhenNoChanges.DisableComment = cmd.Bool("skip-no-changes")
	}

	vars := cmd.StringSlice("var")
	vm := make(map[string]string, len(vars))
	if err := parseVarOpts(vars, vm); err != nil {
		return err
	}
	cfg.Vars = vm

	return nil
}
