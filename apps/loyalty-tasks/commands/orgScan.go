package commands

import (
	"context"
	"fmt"
	"log/slog"
	"oolio/loyalty-tasks/constants"
	"oolio/loyalty-tasks/models"
	"oolio/loyalty-tasks/repositories"

	"github.com/peterbourgon/ff/v4"
)

func OrgScanCmd(rootFlags *ff.FlagSet) *ff.Command {
	orgScanCmd := &ff.Command{
		Name:      "orgscan",
		Usage:     "loyalty orgscan",
		ShortHelp: "Add all organization tasks",
		Flags:     ff.NewFlagSet("orgscan").SetParent(rootFlags),
		Exec: func(ctx context.Context, args []string) error {
			orgRepo := repositories.GetOrgRepository()
			taskRepo := repositories.GetTaskRepository()
			rewardRuleRepo := repositories.GetRewardRuleRepository()
			var orgs *models.CursorPage[models.Org]
			var err error
			var nextCursor string

			for {
				orgs, err = orgRepo.GetOrgs(ctx, nextCursor, nil)
				if err != nil {
					slog.Error("Get orgs failed", "error", err)
					break
				}

				if orgs == nil || len(orgs.Items) == 0 {
					slog.Info("No more orgs")
					break // No more orgs
				}

				slog.Info("Number of orgs which need to be considered create pending task", "count", len(orgs.Items))
				for _, org := range orgs.Items {
					orgId := org.GetOrgId()
					// Check if organization birthday reward feature enable
					rewardRules, getRewardError := rewardRuleRepo.GetRewardRuleByType(ctx, orgId, constants.BIRTHDAY)
					if getRewardError != nil {
						slog.Error(fmt.Sprintf("Get birthday reward rule of org id %s failed", orgId), "error", getRewardError)
						continue
					}

					if len(rewardRules) > 0 {
						// Create pending task of organization while reward rule is active and not expiry
						slog.Info("Create pending task of organization", "orgId", orgId)
						_, error := taskRepo.CreateOrgTask(ctx, constants.PENDING, constants.MEMBER_BIRTHDAY, orgId)
						if error != nil {
							slog.Error("Create org task failed", "error", error)
							continue
						}
					}
				}

				// Update nextCursor from the fetched data
				nextCursor = orgs.NextCursor

				if nextCursor == "" {
					break // No more pages
				}
			}

			return nil
		},
	}

	return orgScanCmd
}
