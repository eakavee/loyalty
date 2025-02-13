package commands

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"oolio/loyalty-tasks/repositories"
	"strings"

	"github.com/peterbourgon/ff/v4"
)

type MigrateCmd struct {
	Organizations string `ff:"long=orgs,short=o"`
}

func (m MigrateCmd) Validate() error {
	if m.Organizations == "" {
		return errors.New("organizations is required")
	}

	return nil
}

func (m *MigrateCmd) MigrateCmd(rootFlags *ff.FlagSet) *ff.Command {
	flags := ff.NewFlagSetFrom("migrate", m).SetParent(rootFlags)

	migrateCmd := &ff.Command{
		Name:      "migrate",
		Usage:     "loyalty migrate [FLAGS]",
		ShortHelp: "Run DB Migration",
		Flags:     flags,
		Exec: func(ctx context.Context, args []string) error {
			if err := m.Validate(); err != nil {
				return err
			}

			organizations := strings.Split(m.Organizations, ",")
			for _, org := range organizations {
				orgId := strings.TrimSpace(org)

				orgRepo := repositories.GetOrgRepository()
				// Get organization general settings
				orgSetting, err := orgRepo.GetOrgGeneralSetting(ctx, orgId)
				if err != nil {
					slog.Error(fmt.Sprintf("Get orgId %s failed", orgId), "error", err)
					continue
				}

				if orgSetting == nil {
					slog.Error(fmt.Sprintf("orgId %s is not found", orgId), "error", err)
					continue
				}

				// Update each organization into the database
				error := orgRepo.UpdateSettingsGlobalIndex(ctx, orgSetting)
				if error != nil {
					slog.Error("Failed to migrate organization %s: %w", org, error)
					continue
				}

				fmt.Printf("Successfully migrated organization: %s\n", org)
			}

			return nil
		},
	}

	return migrateCmd
}
