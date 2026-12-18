package cli

import (
	"context"

	"github.com/hirosassa/tfcmt-gitlab/pkg/controller"
	"github.com/hirosassa/tfcmt-gitlab/pkg/terraform"
	"github.com/urfave/cli/v3"
)

func cmdPlan(ctx context.Context, cmd *cli.Command) error {
	logLevel := cmd.String("log-level")
	setLogLevel(logLevel)

	cfg, err := newConfig(cmd)
	if err != nil {
		return err
	}
	if logLevel == "" {
		logLevel = cfg.Log.Level
		setLogLevel(logLevel)
	}

	if err := parseOpts(cmd, &cfg); err != nil {
		return err
	}

	t := &controller.Controller{
		Config:             cfg,
		Parser:             terraform.NewPlanParser(),
		Template:           terraform.NewPlanTemplate(cfg.Terraform.Plan.Template),
		ParseErrorTemplate: terraform.NewPlanParseErrorTemplate(cfg.Terraform.Plan.WhenParseError.Template),
	}
	args := cmd.Args()

	return t.Run(ctx, controller.Command{
		Cmd:  args.First(),
		Args: args.Tail(),
	})
}
