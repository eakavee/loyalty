package members

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"log/slog"
	"net/http"
	"oolio/loyalty-management-service/analytics"
	"oolio/loyalty-management-service/constants"
	"oolio/loyalty-management-service/core"
	"oolio/loyalty-management-service/eventbroker"
	"oolio/loyalty-management-service/models"
	"oolio/loyalty-management-service/models/inputs"
	oomResponse "oolio/loyalty-management-service/models/res"
	"oolio/loyalty-management-service/notifications"
	"oolio/loyalty-management-service/providers"
	"oolio/loyalty-management-service/repositories"
	"oolio/loyalty-management-service/services"
	"oolio/loyalty-management-service/utils"
	"oolio/loyalty-management-service/workers"
	"os"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/google/uuid"
	eventsLib "github.com/oolio-group/pkg/eventstreaming/events"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/render"
)

func (s *service) Routes(router chi.Router) {
	router.Group(func(r chi.Router) {
		r.Get("/", s.getMemberList)
		r.Get("/search", s.searchMembers)
		r.Get("/lookup", s.lookupMember)
		r.Get("/{memberId}", s.getMember)
		r.Get("/get-all", s.getAllMembers)
		r.Get("/{memberId}/balance", s.getMemberBalance)
		r.Get("/{memberId}/rewards", s.getAvailableRewards)
		r.Get("/{memberId}/redemptions", s.getMemberRedemptions)
		r.Get("/{memberId}/redemptions/search", s.searchMemberRedemptions)
		r.Get("/{memberId}/activities", s.getMemberActivity)
		r.Get("/export/{jobId}", s.getExportJobStatus)
	})

	router.Group(func(r chi.Router) {
		r.Post("/", s.createAndEnrollMember)
		r.Post("/{memberId}/enroll", s.enrollMember)
		r.Post("/{memberId}/deactivate", s.deactivateMember)
		r.Post("/{memberId}/estimate-points", s.estimatePointEarned)
		r.Post("/{memberId}/estimate-redemption", s.getEstimatedRedeemedPoints)
		r.Post("/{memberId}/estimate", s.estimateSnapshot)
		r.Post("/reward-summary", s.sendMemberRewardSummary)
		r.Post("/export", s.exportMembers)
		r.Post("/bulk", s.bulkGetMembers)
	})

	router.Group(func(r chi.Router) {
		r.Patch("/{memberId}", s.updateMember)
		r.Patch("/{memberId}/balance", s.updateBalance)
	})

	router.Group(func(r chi.Router) {
		r.Delete("/{memberId}", s.deleteMember)
	})
}

func NewService(bepoz providers.LoyaltyProvider, oolio providers.LoyaltyProvider) *service {
	return &service{
		BepozProvider: bepoz,
		OolioProvider: oolio,
	}
}

type service struct {
	BepozProvider providers.LoyaltyProvider
	OolioProvider providers.LoyaltyProvider
}

func (s *service) getProvider(locationId string, orgId string) (providers.LoyaltyProvider, error) {
	if len(locationId) > 0 {
		// 1. whether to use bepoz provider or not
		// 2. bepoz settings
		loc, err := services.RetrieveLocation(orgId, locationId)
		if err != nil {
			return nil, err
		}

		if loc.POSBrand == oomResponse.BEPOZ_POS {
			if loc.PosConnectionSettings == nil {
				return nil, errors.New("config not found")
			}
			return s.BepozProvider, nil
		}
	}

	return s.OolioProvider, nil
}

func (s *service) getMember(w http.ResponseWriter, r *http.Request) {
	slog.Info("                       API getMember")

	ctx := r.Context()
	orgId := chi.URLParam(r, "orgId")
	memberId := chi.URLParam(r, "memberId")

	// retrieve locationId via QueryString
	locationId := r.URL.Query().Get("locationId")
	repo, err := s.getProvider(locationId, orgId)
	if err != nil {
		slog.Error("Error getting provider: ", slog.Any("error", err))
		render.Status(r, http.StatusInternalServerError)
		render.JSON(w, r, models.ErrorMessageResponse{
			Status:  http.StatusText(http.StatusInternalServerError),
			Message: "[getMember] An unexpected error occurred: " + err.Error(),
		})
		return
	}

	memberGroupRepo := repositories.GetMemberGroupRepository()

	member, err := repo.GetMemberById(ctx, orgId, locationId, memberId)

	if err != nil {
		slog.Error("Error getting member: ", slog.Any("error", err))
		render.Status(r, http.StatusInternalServerError)
		render.JSON(w, r, models.ErrorMessageResponse{
			Status:  http.StatusText(http.StatusInternalServerError),
			Message: "[getMember] An unexpected error occurred: " + err.Error(),
		})
		return
	}
	if member == nil {
		render.Status(r, http.StatusNotFound)
		render.JSON(w, r, models.ErrorMessageResponse{
			Status:  http.StatusText(http.StatusNotFound),
			Message: fmt.Sprintf("Member with ID '%s' not found", memberId),
		})
		return
	}

	balance, err := repo.GetMemberBalance(ctx, orgId, locationId, memberId)
	if err != nil {
		slog.Error("Error getting member balance: ", slog.Any("error", err))
		render.Status(r, http.StatusInternalServerError)
		render.JSON(w, r, models.ErrorMessageResponse{
			Status:  http.StatusText(http.StatusInternalServerError),
			Message: "[getMember] An unexpected error occurred: " + err.Error(),
		})
		return
	}
	if balance == nil {
		// TODO: revisit and re-assess this fallback
		balance = &models.Balance{
			AvailableBalance: 0,
			LifeTimeBalance:  0,
		}
	}

	member.Balance = balance

	groupIds, err := memberGroupRepo.GetMemberGroups(ctx, memberId)
	if err != nil {
		log.Printf("Error getting member groups: %s", err.Error())
		http.Error(w, http.StatusText(http.StatusInternalServerError), http.StatusInternalServerError)
		return
	}

	member.GroupIds = &groupIds

	render.JSON(w, r, member)
}

func (s *service) getMemberBalance(w http.ResponseWriter, r *http.Request) {
	slog.Info("                       API getMemberBalance")

	ctx := r.Context()
	orgId := chi.URLParam(r, "orgId")
	memberId := chi.URLParam(r, "memberId")

	// retrieve posLocationId via QueryString
	locationId := r.URL.Query().Get("locationId")
	repo, err := s.getProvider(locationId, orgId)
	if err != nil {
		slog.Error("Error getting provider: ", slog.Any("error", err))
		render.Status(r, http.StatusInternalServerError)
		render.JSON(w, r, models.ErrorMessageResponse{
			Status:  http.StatusText(http.StatusInternalServerError),
			Message: "[getMemberBalance] An unexpected error occurred: " + err.Error(),
		})
		return
	}

	balance, err := repo.GetMemberBalance(ctx, orgId, locationId, memberId)
	if err != nil {
		slog.Error("Error getting member balance: ", slog.Any("error", err))
		render.Status(r, http.StatusInternalServerError)
		render.JSON(w, r, models.ErrorMessageResponse{
			Status:  http.StatusText(http.StatusInternalServerError),
			Message: "[getMemberBalance] An unexpected error occurred: " + err.Error(),
		})
		return
	}

	render.JSON(w, r, balance)
}

func sendWelcomeNotifications(ctx context.Context, orgId string, member models.Member) {
	if len(member.Email) == 0 && len(member.Phone) == 0 {
		// skip if no email or phone provided
		return
	}

	programRepo := repositories.GetProgramRepository()
	program, err := programRepo.GetProgram(ctx, orgId)
	if err != nil {
		slog.Error("Error getting program", slog.Any("errors", err))
		return
	}

	if program.PageSlug == nil {
		return
	}

	earningRepo := repositories.GetEarningRuleRepository()
	rules, err := earningRepo.GetAllEarningRules(ctx, orgId, "")
	if err != nil {
		slog.Error("Error getting earning rules", slog.Any("errors", err))
		return
	}
	ruleNames := utils.Map(rules, func(rule models.EarningRule) string { return rule.Name })

	memberAppUrl := os.Getenv("LOYALTY_MEMBER_APP_URL")
	var rewardUrl string
	if len(memberAppUrl) > 0 {
		// making sure member app url is deployed and ready
		rewardUrl = fmt.Sprintf("%s/%s/member/%s", memberAppUrl, *program.PageSlug, member.ID)
	}

	payload := models.WelcomeEmailPayload{
		Program: models.ProgramInfo{
			Name:         program.Name,
			Term:         program.PluralTerm,
			EarningRules: ruleNames,
		},
		RewardUrl: rewardUrl,
		MemberId:  member.Code,
	}

	if program.Logo != nil && *program.Logo != "" {
		payload.Program.Logo = program.Logo
	}

	slog.Info("Sending Welcome email with ", "payload", payload)
	if err := notifications.TriggerNovuWorkflow(ctx, notifications.WELCOME_MEMBER, member.ID, member.Email, member.Phone, payload); err != nil {
		slog.Error("Error triggering Novu", "error", err)
	}
}

func SendUnlockRewardNotifications(ctx context.Context, orgId string, member models.Member, rewards []string) {
	if len(member.Email) == 0 && len(member.Phone) == 0 {
		// skip if no email or phone provided
		return
	}

	programRepo := repositories.GetProgramRepository()
	program, err := programRepo.GetProgram(ctx, orgId)
	if err != nil {
		slog.Error("Error getting program", slog.Any("errors", err))
		return
	}

	if program.PageSlug == nil {
		return
	}

	memberAppUrl := os.Getenv("LOYALTY_MEMBER_APP_URL")
	var rewardUrl string
	if len(memberAppUrl) > 0 {
		// making sure member app url is deployed and ready
		rewardUrl = fmt.Sprintf("%s/%s/member/%s", memberAppUrl, *program.PageSlug, member.ID)
	}

	payload := models.UnlockRewardsPayload{
		Program: models.ProgramRewards{
			Name:    program.Name,
			Rewards: rewards,
		},
		RewardUrl: rewardUrl,
		MemberId:  member.Code,
	}

	if program.Logo != nil && *program.Logo != "" {
		payload.Program.Logo = program.Logo
	}
	slog.Info("Sending unlock reward email with ", "payload", payload)
	if err := notifications.TriggerNovuWorkflow(ctx, notifications.UNLOCK_REWARD, member.ID, member.Email, member.Phone, payload); err != nil {
		slog.Error("Error triggering Novu", "error", err)
	}
}

func CreateRewardsForMember(ctx context.Context, orgId string, member models.Member, rewards []models.RewardRule) {
	// Early return if no rewards to process
	if len(rewards) == 0 {
		slog.Info("Successfully created rewards for member", "memberId", member.ID)
		return
	}
	memberRewardRepo := repositories.GetMemberRewardRepository()

	// Create error channel to collect errors from goroutines
	errChan := make(chan error, len(rewards))
	var wg sync.WaitGroup

	// Process each reward
	for _, reward := range rewards {
		wg.Add(1)
		go func(reward models.RewardRule) {
			defer wg.Done()

			select {
			case <-ctx.Done():
				errChan <- fmt.Errorf("context cancelled for reward %s: %w", reward.ID, ctx.Err())
				return
			default:
				// Check if reward already exists
				existingMap, err := memberRewardRepo.GetMemberRewardsById(ctx, member.ID, reward.ID)
				if err != nil {
					errChan <- fmt.Errorf("failed to check existing reward for member %s: %w", member.ID, err)
					return
				}

				// Only create if reward doesn't exist
				if existingMap == nil {
					input := inputs.CreateMemberReward{
						MemberID:     member.ID,
						RewardRuleID: reward.ID,
					}

					if _, err := memberRewardRepo.CreateMemberReward(ctx, input); err != nil {
						errChan <- fmt.Errorf("failed to create reward %s for member %s: %w",
							reward.ID, member.ID, err)
						return
					}

					if eb := eventbroker.GetEventBroker(); eb != nil {
						unlockedAt := time.Now()
						eventType := "NONE"
						if reward.EventType != nil {
							eventType = string(*reward.EventType)
						}
						unlockedRewards := []models.UnlockRewardEvent{
							{
								UnlockId:       fmt.Sprintf("%s-%d", reward.ID, unlockedAt.UnixMilli()),
								MemberId:       member.ID,
								RewardId:       reward.ID,
								RewardName:     reward.Name,
								OrganizationId: orgId,
								UnlockedAt:     unlockedAt.UTC(),
								RewardType:     reward.RewardType,
								EventType:      eventType,
							},
						}

						event := models.OrderEvent{
							MemberId:        member.ID,
							MemberName:      member.GetFullName(),
							MemberEmail:     member.Email,
							MemberPhone:     member.Phone,
							OrganizationId:  orgId,
							UnlockedRewards: unlockedRewards,
						}

						dataBytes, err := json.Marshal(event)
						if err != nil {
							slog.Error("Error serializing order event:", "error", err)
						} else {
							orderErr := eb.Publish(context.Background(), eventsLib.Message{
								AggregateId:   fmt.Sprintf("org#%s#member#%s#unlock#%s", orgId, member.ID, reward.ID),
								AggregateType: workers.GetEventSubjectWithPrefix("Loyalty.orders"),
								Data:          dataBytes,
							})

							if orderErr != nil {
								slog.Error("Error publishing order event:", "error", orderErr)
							}
						}
					}
				}
			}
		}(reward)
	}

	wg.Wait()
	close(errChan)

	// Collect and log errors
	var errors []error
	for err := range errChan {
		errors = append(errors, err)
	}

	// Log results
	if len(errors) > 0 {
		errMsg := fmt.Sprintf("Encountered %d errors while creating rewards for member %s:",
			len(errors), member.ID)
		for _, err := range errors {
			errMsg += "\n" + err.Error()
		}
		slog.Error(errMsg)
	} else {
		slog.Info("Successfully created rewards for member", "memberId", member.ID)
	}
}

func DeActivateAllRewardsForMember(ctx context.Context, memberRewardRepo *repositories.MemberRewardRepository, memberId string) {
	memberRewards, err := memberRewardRepo.GetAllMemberRewards(ctx, memberId)
	if err != nil {
		slog.Error("Error getting member rewards", "error", err)
		return
	}

	if memberRewards == nil {
		slog.Info("No member rewards to de-activate", "memberId", memberId)
		return
	}

	// Process each member reward
	for _, memberReward := range *memberRewards {
		input := inputs.UpdateMemberReward{
			IsActive: false,
		}
		if _, err := memberRewardRepo.UpdateMemberReward(ctx, memberReward, input); err != nil {
			slog.Error(fmt.Sprintf("Error deactivating member %s reward %s", memberId, memberReward.RewardRuleID), "error", err)
			return
		}
	}
}

func (s *service) createAndEnrollMember(w http.ResponseWriter, r *http.Request) {
	slog.Info("                       API createAndEnrollMember")

	var input inputs.CreateCustomerInput
	validationError := utils.ValidateRequestBody(r, &input)
	if validationError != nil {
		render.JSON(w, r, validationError)
		return
	}

	ctx := r.Context()
	orgId := chi.URLParam(r, "orgId")
	locationId := r.URL.Query().Get("locationId")
	repo, err := s.getProvider(locationId, orgId)
	if err != nil {
		slog.Error("Error getting provider: ", slog.Any("error", err))
		render.Status(r, http.StatusInternalServerError)
		render.JSON(w, r, models.ErrorMessageResponse{
			Status:  http.StatusText(http.StatusInternalServerError),
			Message: "[createAndEnrollMember] An unexpected error occurred: " + err.Error(),
		})
		return
	}

	rewardRuleRepo := repositories.GetRewardRuleRepository()

	duplicated, err := repo.ExistByEmailOrPhoneOrCode(ctx, orgId, locationId, input.Email, input.Phone, input.Code)
	if err != nil {
		slog.Error("Error checking member duplication: ", slog.Any("error", err))
		render.Status(r, http.StatusInternalServerError)
		render.JSON(w, r, models.ErrorMessageResponse{
			Status:  http.StatusText(http.StatusInternalServerError),
			Message: "[createAndEnrollMember] An unexpected error occurred: " + err.Error(),
		})
		return
	}
	if duplicated != nil {
		render.Status(r, http.StatusBadRequest)
		render.JSON(w, r, models.ErrorMessageResponseWithData{
			ErrorMessageResponse: models.ErrorMessageResponse{
				Status:  http.StatusText(http.StatusBadRequest),
				Code:    "DUPLICATED_MEMBER",
				Message: "Duplicated email or phone number or code",
			},
			Data: map[string]interface{}{
				"id":       duplicated.ID,
				"enrolled": duplicated.Enrolled,
				"email":    duplicated.Email,
			},
		})
		return
	}

	member, err := repo.CreateMember(ctx, orgId, locationId, input)

	if err != nil {
		slog.Error("Error creating member: ", slog.Any("error", err))
		render.Status(r, http.StatusInternalServerError)
		render.JSON(w, r, models.ErrorMessageResponse{
			Status:  http.StatusText(http.StatusInternalServerError),
			Message: "[createAndEnrollMember] An unexpected error occurred: " + err.Error(),
		})
		return
	}

	analyticsService, err := analytics.NewAnalyticsService()
	if err != nil {
		slog.Error("Analytics unavailable:", "error", err)
	}
	// Track enrol event
	if err := analyticsService.TrackEvent(member, analytics.EVENT_ENROLL_TO_LOYALTY, orgId, map[string]interface{}{
		"source":    member.EnrolledThrough,
		"timestamp": member.EnrolledAt,
	}); err != nil {
		slog.Error("Error tracking enrol event", "error", err)
	}

	balance, err := repo.CreateNewBalance(ctx, orgId, locationId, member.ID)
	if err != nil {
		slog.Error("Error creating member balance: ", slog.Any("error", err))
		render.Status(r, http.StatusInternalServerError)
		render.JSON(w, r, models.ErrorMessageResponse{
			Status:  http.StatusText(http.StatusInternalServerError),
			Message: "[createAndEnrollMember] An unexpected error occurred: " + err.Error(),
		})
		return
	}
	member.Balance = balance

	if member.Enrolled {
		memberActivity := models.Activity{
			Action: string(constants.Action(constants.ENROLLED)),
		}
		err = core.MemberActivities(ctx, orgId, member.ID, locationId, memberActivity)
		if err != nil {
			slog.Error("Error creating member enroll activity: ", slog.Any("error", err))
			render.Status(r, http.StatusInternalServerError)
			render.JSON(w, r, models.ErrorMessageResponse{
				Status:  http.StatusText(http.StatusInternalServerError),
				Message: "[createAndEnrollMember] An unexpected error occurred: " + err.Error(),
			})
			return
		}

		//create associations with only event based rules when creating member.
		rewardRules, err := rewardRuleRepo.GetAllNonPointBasedRewardRules(
			ctx, orgId, constants.SIGN_UP)

		if err != nil {
			slog.Error("Error getting rewards when creating and enrolling member: ", slog.Any("error", err))
			render.Status(r, http.StatusInternalServerError)
			render.JSON(w, r, models.ErrorMessageResponse{
				Status:  http.StatusText(http.StatusInternalServerError),
				Message: "[createAndEnrollMember] An unexpected error occurred: " + err.Error(),
			})
			return
		}

		// send notification in non-blocking fashion
		go sendWelcomeNotifications(context.Background(), orgId, *member)
		if len(rewardRules) > 0 {
			go CreateRewardsForMember(context.Background(), orgId, *member, rewardRules)

			for _, reward := range rewardRules {
				activity := models.Activity{
					Action: string(constants.UNLOCK_REWARD),
					Payload: &models.RewardPayload{
						AppliedReward: models.AppliedReward{
							Reward: reward,
						},
					},
				}

				err := core.BatchActivityToCtx(ctx, orgId, member.ID, locationId, activity)
				if err != nil {
					slog.Error("Error creating unlock reward activity when creating and enrolling member:", "error", err)
				}
			}

			rewardNames := utils.Map(rewardRules, func(reward models.RewardRule) string { return reward.Name })
			go SendUnlockRewardNotifications(context.Background(), orgId, *member, rewardNames)
		}
	}

	go core.PersistActivitiesFromCtx(ctx)

	render.JSON(w, r, member)
}

func (s *service) enrollMember(w http.ResponseWriter, r *http.Request) {
	slog.Info("                       API enrollMember")

	ctx := r.Context()
	orgId := chi.URLParam(r, "orgId")
	memberId := chi.URLParam(r, "memberId")

	locationId := r.URL.Query().Get("locationId")
	repo, err := s.getProvider(locationId, orgId)
	if err != nil {
		slog.Error("Error getting provider: ", slog.Any("error", err))
		render.Status(r, http.StatusInternalServerError)
		render.JSON(w, r, models.ErrorMessageResponse{
			Status:  http.StatusText(http.StatusInternalServerError),
			Message: "[enrollMember] An unexpected error occurred: " + err.Error(),
		})
		return
	}

	rewardRuleRepo := repositories.GetRewardRuleRepository()
	memberRewardRepo := repositories.GetMemberRewardRepository()

	member, err := repo.GetMemberById(ctx, orgId, locationId, memberId)
	var input inputs.EnrollCustomerInput
	if validationError := utils.ValidateRequestBody(r, &input); validationError != nil {
		render.JSON(w, r, validationError)
		return
	}

	if err != nil {
		slog.Error("Error getting member: ", slog.Any("error", err))
		render.Status(r, http.StatusInternalServerError)
		render.JSON(w, r, models.ErrorMessageResponse{
			Status:  http.StatusText(http.StatusInternalServerError),
			Message: "[enrollMember] An unexpected error occurred: " + err.Error(),
		})
		return
	}
	if member == nil {
		render.Status(r, http.StatusBadRequest)
		render.JSON(w, r, models.ErrorMessageResponse{
			Status:  http.StatusText(http.StatusBadRequest),
			Message: "Invalid member ID",
		})
		return
	}
	memberGroupRepo := repositories.GetMemberGroupRepository()

	groupIds, err := memberGroupRepo.GetMemberGroups(ctx, memberId)
	if err != nil {
		log.Printf("Error getting member groups: %s", err.Error())
		http.Error(w, http.StatusText(http.StatusInternalServerError), http.StatusInternalServerError)
		return
	}

	member.GroupIds = &groupIds

	if member.Enrolled == input.Enrolled {
		render.Status(r, http.StatusOK)
		render.JSON(w, r, member)
		return
	}

	member, err = repo.EnrolMember(ctx, orgId, locationId, member, input)

	if err != nil {
		if input.Enrolled {
			slog.Error("Error enrolling customer: ", slog.Any("errors", err))
			render.JSON(w, r, models.ErrorMessageResponse{
				Status:  http.StatusText(http.StatusInternalServerError),
				Message: "[enrollMember] An unexpected error occurred: " + err.Error(),
			})
			return
		} else {
			slog.Error("Error delisting customer: ", slog.Any("errors", err))
			render.JSON(w, r, models.ErrorMessageResponse{
				Status:  http.StatusText(http.StatusInternalServerError),
				Message: "[enrollMember] An unexpected error occurred: " + err.Error(),
			})
			return
		}
	}

	analyticsService, err := analytics.NewAnalyticsService()
	if err != nil {
		slog.Error("Analytics unavailable:", "error", slog.Any("errors", err))
	}
	// Track enrol event
	if err := analyticsService.TrackEvent(member, analytics.EVENT_ENROLL_TO_LOYALTY, orgId, map[string]interface{}{
		"source":    member.EnrolledThrough,
		"timestamp": member.EnrolledAt,
	}); err != nil {
		slog.Error("Error tracking enrol event", "error", slog.Any("errors", err))
	}

	balance, err := repo.GetMemberBalance(ctx, orgId, locationId, member.ID)
	if balance == nil || err != nil {
		slog.Error("Error getting member balance:", slog.Any("errors", err))
	}
	if balance != nil && !input.Enrolled {
		balance.AvailableBalance = 0
		balance.LifeTimeBalance = 0

		balance, err = repo.UpdateMemberBalance(ctx, orgId, locationId, balance)
		if balance == nil || err != nil {
			slog.Error("Error clearing member balance:", slog.Any("errors", err))
		}
	}

	var memberActivity models.Activity

	if input.Enrolled {
		memberActivity = models.Activity{
			Action: string(constants.Action(constants.ENROLLED)),
		}
	} else {
		memberActivity = models.Activity{
			Action: string(constants.Action(constants.DELISTED)),
		}
	}

	err = core.MemberActivities(ctx, orgId, member.ID, "", memberActivity)
	if err != nil {
		slog.Error("Error creating member activity:", slog.Any("errors", err))
		render.JSON(w, r, models.ErrorMessageResponse{
			Status:  http.StatusText(http.StatusInternalServerError),
			Message: "[enrollMember] An unexpected error occurred: " + err.Error(),
		})
		return
	}

	if input.Enrolled {
		member.Balance = balance
		//create associations with only event based rules when creating member.
		rewardRules, err := rewardRuleRepo.GetAllNonPointBasedRewardRules(
			ctx, orgId, constants.SIGN_UP)

		if err != nil {
			slog.Error("Error getting based reward rules: ", slog.Any("error", err))
			render.Status(r, http.StatusInternalServerError)
			render.JSON(w, r, models.ErrorMessageResponse{
				Status:  http.StatusText(http.StatusInternalServerError),
				Message: "[enrollMember] An unexpected error occurred: " + err.Error(),
			})
			return
		}

		if len(rewardRules) > 0 {
			// Filter out existing rewards
			filteredRewards := make([]models.RewardRule, 0)

			for _, reward := range rewardRules {
				// Check if reward already exists skip storing activity
				existingReward, getMemberRewardErr := memberRewardRepo.GetMemberRewardsById(ctx, memberId, reward.ID)
				if getMemberRewardErr != nil {
					slog.Error("Error creating unlock reward activity when enrolling:", "error", err)
				}

				if existingReward == nil {
					filteredRewards = append(filteredRewards, reward)
				} else {
					continue
				}

				activity := models.Activity{
					Action: string(constants.UNLOCK_REWARD),
					Payload: &models.RewardPayload{
						AppliedReward: models.AppliedReward{
							Reward: reward,
						},
					},
				}

				err := core.BatchActivityToCtx(ctx, orgId, memberId, "", activity)
				if err != nil {
					slog.Error("Error creating unlock reward activity when enrolling:", "error", err)
				}
			}

			// send notification in non-blocking fashion
			go sendWelcomeNotifications(context.Background(), orgId, *member)

			if len(filteredRewards) > 0 {
				// create rewards for member
				go CreateRewardsForMember(context.Background(), orgId, *member, filteredRewards)
				rewardNames := utils.Map(filteredRewards, func(reward models.RewardRule) string { return reward.Name })
				go SendUnlockRewardNotifications(context.Background(), orgId, *member, rewardNames)
			}
		}
	} else {
		// De-active all member rewards
		go DeActivateAllRewardsForMember(context.Background(), memberRewardRepo, member.ID)
	}

	go core.PersistActivitiesFromCtx(ctx)

	render.JSON(w, r, member)
}

func bulkGetMembersBalance(ctx context.Context, members []models.Member) {
	if len(members) == 0 {
		return
	}
	repo := repositories.GetMemberRepository()
	balances, err := repo.BulkGetMemberBalances(ctx, utils.Map(members, func(member models.Member) string { return member.ID }))
	if err != nil {
		slog.Error("Error getting members' balances", slog.Any("err", err))
		return
	}

	balanceMap := utils.MapBy(balances, func(v models.Balance) string { return v.MemberId })
	for i := 0; i < len(members); i++ {
		member := &members[i]
		balance := balanceMap[member.ID]
		member.Balance = &balance
	}
}

func bulkGetMembersGroup(ctx context.Context, members []models.Member) {
	repo := repositories.GetMemberGroupRepository()
	memberIds := utils.Map(members, func(member models.Member) string {
		return member.ID
	})

	memberToGroupsMap, err := repo.BulkGetMemberGroup(ctx, memberIds)
	if err != nil {
		slog.Error("Error getting members' groups", slog.Any("err", err))
		return
	}

	for i := 0; i < len(members); i++ {
		member := &members[i]
		if groupIds, exists := memberToGroupsMap[member.ID]; exists {
			member.GroupIds = &groupIds
		}
	}
}

func (s *service) getMemberList(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	orgId := chi.URLParam(r, "orgId")
	cursor := r.URL.Query().Get("cursor")
	group := r.URL.Query().Get("group")
	limit := int32(20)
	if r.URL.Query().Has("limit") {
		parsed, _ := strconv.ParseInt(r.URL.Query().Get("limit"), 10, 32)
		limit = int32(parsed)
	}

	repo := repositories.GetMemberRepository()

	memberList, err := repo.GetMemberList(ctx, orgId, cursor, limit, group)
	if err != nil {
		slog.Error("Error getting member list: ", slog.Any("error", err))
		render.Status(r, http.StatusInternalServerError)
		render.JSON(w, r, models.ErrorMessageResponse{
			Status:  http.StatusText(http.StatusInternalServerError),
			Message: "[getMemberList] An unexpected error occurred: " + err.Error(),
		})
		return
	}

	bulkGetMembersBalance(ctx, memberList.Items)
	bulkGetMembersGroup(ctx, memberList.Items)

	render.JSON(w, r, memberList)
}

func (s *service) getAllMembers(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	orgId := chi.URLParam(r, "orgId")
	getBalance := true
	if r.URL.Query().Has("getBalance") {
		parsed, _ := strconv.ParseBool(r.URL.Query().Get("getBalance"))
		getBalance = parsed
	}
	repo := repositories.GetMemberRepository()

	allMembers, err := repo.GetAllMembers(ctx, orgId)
	if err != nil {
		slog.Error("Error getting all members: ", slog.Any("errors", err))
		render.JSON(w, r, models.ErrorMessageResponse{
			Status:  http.StatusText(http.StatusInternalServerError),
			Message: "[getAllMembers] An unexpected error occurred: " + err.Error(),
		})
		return
	}

	if getBalance {
		bulkGetMembersBalance(ctx, allMembers)
	}
	bulkGetMembersGroup(ctx, allMembers)
	render.JSON(w, r, allMembers)
}

func (s *service) bulkGetMembers(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	orgId := chi.URLParam(r, "orgId")
	repo := repositories.GetMemberRepository()

	var input inputs.BulkGetMembers
	if validationError := utils.ValidateRequestBody(r, &input); validationError != nil {
		render.JSON(w, r, validationError)
		return
	}

	memberList, err := repo.BulkGetMembers(ctx, orgId, input.Ids)

	if err != nil {
		slog.Error("Error getting bulk members", slog.Any("error", err))
		render.Status(r, http.StatusInternalServerError)
		render.JSON(w, r, models.ErrorMessageResponse{
			Status:  http.StatusText(http.StatusInternalServerError),
			Message: "[bulkGetMembers] An unexpected error occurred: " + err.Error(),
		})
		return
	}

	if len(memberList) > 0 {
		bulkGetMembersBalance(ctx, memberList)
		bulkGetMembersGroup(ctx, memberList)
	}

	render.JSON(w, r, memberList)

}

func (s *service) searchMembers(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	orgId := chi.URLParam(r, "orgId")
	query := r.URL.Query().Get("query")
	cursor := r.URL.Query().Get("cursor")
	group := r.URL.Query().Get("group")     // Keep this for ALL/LOYALTY/REGULAR
	groupId := r.URL.Query().Get("groupId") // Parameters for Custom Groups
	enrollmentSource := r.URL.Query().Get("enrollmentSource")
	marketingSubscriber := r.URL.Query().Get("marketingSubscriber")

	limit := int32(20)
	if r.URL.Query().Has("limit") {
		parsed, _ := strconv.ParseInt(r.URL.Query().Get("limit"), 10, 32)
		limit = int32(parsed)
	}

	repo := repositories.GetMemberRepository()
	var memberList *models.CursorPage[models.Member]
	var err error
	var memberIds []string

	// Get member IDs for specific group if groupId is provided
	if groupId != "" && groupId != "undefined" && groupId != "null" {
		memberGroupRepo := repositories.GetMemberGroupRepository()
		memberIds, err = memberGroupRepo.GetMemberIDsForGroup(ctx, groupId)
		if err != nil {
			slog.Error("Error getting member IDs for group", slog.Any("error", err))
			render.Status(r, http.StatusInternalServerError)
			render.JSON(w, r, models.ErrorMessageResponse{
				Status:  http.StatusText(http.StatusInternalServerError),
				Message: "[searchMembers] An unexpected error occurred: " + err.Error(),
			})
			return
		}

		if len(memberIds) == 0 {
			memberList = &models.CursorPage[models.Member]{
				Items:      []models.Member{},
				NextCursor: "",
				Limit:      limit,
			}
			render.JSON(w, r, memberList)
			return
		}
	}

	memberList, err = repo.SearchMember(ctx, orgId, query, cursor, limit, group, enrollmentSource, marketingSubscriber, memberIds)

	if err != nil {
		slog.Error("Error getting member list ", slog.Any("error", err))
		render.Status(r, http.StatusInternalServerError)
		render.JSON(w, r, models.ErrorMessageResponse{
			Status:  http.StatusText(http.StatusInternalServerError),
			Message: "[searchMembers] An unexpected error occurred: " + err.Error(),
		})
		return
	}

	if len(memberList.Items) > 0 {
		bulkGetMembersBalance(ctx, memberList.Items)
		bulkGetMembersGroup(ctx, memberList.Items)
	}

	render.JSON(w, r, memberList)
}

func (s *service) lookupMember(w http.ResponseWriter, r *http.Request) {
	slog.Info("                       API lookupMember")
	ctx := r.Context()
	orgId := chi.URLParam(r, "orgId")
	email := r.URL.Query().Get("email")
	phone := r.URL.Query().Get("phone")
	code := r.URL.Query().Get("code")
	locationId := r.URL.Query().Get("locationId")

	repo, err := s.getProvider(locationId, orgId)
	if err != nil {
		slog.Error("Error getting provider: ", slog.Any("error", err))
		render.Status(r, http.StatusInternalServerError)
		render.JSON(w, r, models.ErrorMessageResponse{
			Status:  http.StatusText(http.StatusInternalServerError),
			Message: "[lookupMember] An unexpected error occurred: " + err.Error(),
		})
		return
	}

	var member *models.Member

	// If code is provided, use code lookup
	if code != "" {
		member, err = repo.GetMemberByCode(ctx, orgId, locationId, code)
		if err != nil {
			slog.Error("Error looking up member by code:", slog.Any("err", err))
			render.Render(w, r, models.ErrorMessageResponse{
				StatusCode: 500,
				Status:     http.StatusText(http.StatusInternalServerError),
				Message:    "Error looking up member by code",
			})
			return
		}
	} else {
		member, err = repo.GetMemberByPhoneOrEmail(ctx, orgId, locationId, phone, email)
		if err != nil {
			slog.Error("Error looking up member:", slog.Any("err", err))
			render.Render(w, r, models.ErrorMessageResponse{
				StatusCode: 500,
				Status:     http.StatusText(http.StatusInternalServerError),
				Message:    "Error looking up member",
			})
			return
		}
	}

	if member == nil {
		render.Render(w, r, models.ErrorMessageResponse{
			StatusCode: 404,
			Status:     http.StatusText(http.StatusNotFound),
			Message:    "Member not found",
		})
		return
	}

	memberGroupRepo := repositories.GetMemberGroupRepository()
	groupIds, err := memberGroupRepo.GetMemberGroups(ctx, member.ID)
	if err != nil {
		slog.Error("Error getting member groups:", slog.Any("err", err))
		render.Render(w, r, models.ErrorMessageResponse{
			StatusCode: http.StatusInternalServerError,
			Status:     http.StatusText(http.StatusInternalServerError),
			Message:    "Error getting member groups",
		})
		return
	}

	member.GroupIds = &groupIds
	render.JSON(w, r, member)
}

func (s *service) updateMember(w http.ResponseWriter, r *http.Request) {
	slog.Info("                       API updateMember")

	ctx := r.Context()
	orgId := chi.URLParam(r, "orgId")
	memberId := chi.URLParam(r, "memberId")
	var input inputs.UpdateCustomerInput
	if validationError := utils.ValidateRequestBody(r, &input); validationError != nil {
		render.JSON(w, r, validationError)
		return
	}

	// retrieve locationId via QueryString
	locationId := r.URL.Query().Get("locationId")
	repo, err := s.getProvider(locationId, orgId)
	if err != nil {
		slog.Error("Error getting provider: ", slog.Any("error", err))
		render.Status(r, http.StatusInternalServerError)
		render.JSON(w, r, models.ErrorMessageResponse{
			Status:  http.StatusText(http.StatusInternalServerError),
			Message: "[updateMember] An unexpected error occurred: " + err.Error(),
		})
		return
	}
	member, err := repo.GetMemberById(ctx, orgId, locationId, memberId)

	if err != nil {
		slog.Error("Error getting member: ", slog.Any("error", err))
		render.Status(r, http.StatusInternalServerError)
		render.JSON(w, r, models.ErrorMessageResponse{
			Status:  http.StatusText(http.StatusInternalServerError),
			Message: "[updateMember] An unexpected error occurred: " + err.Error(),
		})
		return
	}
	if member == nil {
		render.Status(r, http.StatusBadRequest)
		render.JSON(w, r, models.ErrorMessageResponse{
			Status:  http.StatusText(http.StatusBadRequest),
			Message: "Invalid member ID",
		})
		return
	}
	var email, phone, code string
	if input.Email != nil {
		email = *input.Email
	}
	if input.Phone != nil {
		phone = *input.Phone
	}
	if input.Code != nil {
		code = *input.Code
	}

	duplicated, err := repo.ExistByEmailOrPhoneOrCode(ctx, orgId, locationId, email, phone, code, memberId)
	if err != nil {
		slog.Error("Error checking duplication: ", slog.Any("error", err))
		render.Status(r, http.StatusInternalServerError)
		render.JSON(w, r, models.ErrorMessageResponse{
			Status:  http.StatusText(http.StatusInternalServerError),
			Message: "[updateMember] An unexpected error occurred: " + err.Error(),
		})
		return
	}
	if duplicated != nil {
		render.Status(r, http.StatusBadRequest)
		render.JSON(w, r, models.ErrorMessageResponse{
			Status:  http.StatusText(http.StatusBadRequest),
			Code:    "DUPLICATED_MEMBER",
			Message: "Duplicated email or phone number or code",
		})
		return
	}

	member, err = repo.UpdateMember(ctx, orgId, locationId, member, input)
	if err != nil {
		slog.Error("Error updating member: ", slog.Any("error", err))
		render.Status(r, http.StatusInternalServerError)
		render.JSON(w, r, models.ErrorMessageResponse{
			Status:  http.StatusText(http.StatusInternalServerError),
			Message: "[updateMember] An unexpected error occurred: " + err.Error(),
		})
		return
	}

	analyticsService, err := analytics.NewAnalyticsService()
	if err != nil {
		slog.Error("Analytics unavailable:", "error", err)
	}
	// Track update member event
	if err := analyticsService.TrackEvent(member, analytics.EVENT_UPDATE_MEMBER, orgId, map[string]interface{}{
		"timestamp": member.UpdatedAt,
	}); err != nil {
		slog.Error("Error tracking update member event", "error", err)
	}

	balance, err := repo.GetMemberBalance(ctx, orgId, locationId, memberId)
	if err != nil {
		slog.Error("Error getting member balance: ", slog.Any("error", err))
		render.Status(r, http.StatusInternalServerError)
		render.JSON(w, r, models.ErrorMessageResponse{
			Status:  http.StatusText(http.StatusInternalServerError),
			Message: "[updateMember] An unexpected error occurred: " + err.Error(),
		})
		return
	}
	if balance == nil {
		// TODO: revisit and re-assess this fallback
		balance = &models.Balance{
			AvailableBalance: 0,
			LifeTimeBalance:  0,
		}
	}

	member.Balance = balance

	memberGroupRepo := repositories.GetMemberGroupRepository()

	groupIds, err := memberGroupRepo.GetMemberGroups(ctx, memberId)
	if err != nil {
		log.Printf("Error getting member groups: %s", err.Error())
		http.Error(w, http.StatusText(http.StatusInternalServerError), http.StatusInternalServerError)
		return
	}

	member.GroupIds = &groupIds

	render.JSON(w, r, member)
}

func (s *service) deactivateMember(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	orgId := chi.URLParam(r, "orgId")
	memberId := chi.URLParam(r, "memberId")
	locationId := r.URL.Query().Get("locationId")

	repo := repositories.GetMemberRepository()
	member, err := repo.GetMemberById(ctx, orgId, memberId)

	if err != nil {
		slog.Error("Error updating member: ", slog.Any("error", err))
		render.Status(r, http.StatusInternalServerError)
		render.JSON(w, r, models.ErrorMessageResponse{
			Status:  http.StatusText(http.StatusInternalServerError),
			Message: "[deactivateMember] An unexpected error occurred: " + err.Error(),
		})
		return
	}
	if member == nil {
		render.Status(r, http.StatusBadRequest)
		render.JSON(w, r, models.ErrorMessageResponse{
			Status:  http.StatusText(http.StatusBadRequest),
			Message: "Invalid member ID",
		})
		return
	}

	enabled := false
	if r.URL.Query().Has("enabled") && r.URL.Query().Get("enabled") == "true" {
		// allow passing query param to activate instead of deactivate
		enabled = true
	}
	member, err = repo.DeactivateMember(ctx, member, enabled)
	if err != nil {
		slog.Error("Error updating member: ", slog.Any("error", err))
		render.Status(r, http.StatusInternalServerError)
		render.JSON(w, r, models.ErrorMessageResponse{
			Status:  http.StatusText(http.StatusInternalServerError),
			Message: "[deactivateMember] An unexpected error occurred: " + err.Error(),
		})
		return
	}

	memberActivity := models.Activity{
		Action: string(constants.Action(constants.DELISTED)),
	}

	err = core.MemberActivities(ctx, orgId, member.ID, locationId, memberActivity)
	if err != nil {
		slog.Error("Error creating member delist activity: ", slog.Any("error", err))
		render.Status(r, http.StatusInternalServerError)
		render.JSON(w, r, models.ErrorMessageResponse{
			Status:  http.StatusText(http.StatusInternalServerError),
			Message: "[deactivateMember] An unexpected error occurred: " + err.Error(),
		})
		return
	}

	memberGroupRepo := repositories.GetMemberGroupRepository()

	groupIds, err := memberGroupRepo.GetMemberGroups(ctx, memberId)
	if err != nil {
		log.Printf("Error getting member groups: %s", err.Error())
		http.Error(w, http.StatusText(http.StatusInternalServerError), http.StatusInternalServerError)
		return
	}

	member.GroupIds = &groupIds

	render.JSON(w, r, member)
}

func (s *service) getAvailableRewards(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	orgId := chi.URLParam(r, "orgId")
	memberId := chi.URLParam(r, "memberId")
	locationId := r.URL.Query().Get("locationId")
	repo, err := s.getProvider(locationId, orgId)
	if err != nil {
		slog.Error("Error getting provider: ", slog.Any("error", err))
		render.Status(r, http.StatusInternalServerError)
		render.JSON(w, r, models.ErrorMessageResponse{
			Status:  http.StatusText(http.StatusInternalServerError),
			Message: "[getAvailableRewards] An unexpected error occurred: " + err.Error(),
		})
		return
	}

	program, err := repo.GetProgram(ctx, orgId, locationId)

	if err != nil {
		log.Printf("Error getting program: %s", err.Error())
		render.Status(r, http.StatusInternalServerError)
		render.JSON(w, r, models.ErrorMessageResponse{
			Status:  http.StatusText(http.StatusInternalServerError),
			Message: "[getAvailableRewards] An unexpected error occurred: " + err.Error(),
		})
		return
	}
	if program == nil || !program.Enabled {
		render.Status(r, http.StatusBadRequest)
		render.JSON(w, r, models.ErrorMessageResponse{
			Message: "Loyalty program is not enabled",
			Status:  http.StatusText(http.StatusBadRequest),
		})
		return
	}

	member, err := repo.GetMemberById(ctx, orgId, locationId, memberId)
	if err != nil {
		log.Printf("Error getting member: %s", err.Error())
		render.Status(r, http.StatusInternalServerError)
		render.JSON(w, r, models.ErrorMessageResponse{
			Status:  http.StatusText(http.StatusInternalServerError),
			Message: "[getAvailableRewards] An unexpected error occurred: " + err.Error(),
		})
		return
	}
	if member == nil || member.Status == constants.INACTIVE {
		render.Status(r, http.StatusBadRequest)
		render.JSON(w, r, models.ErrorMessageResponse{
			Message: "Invalid member",
			Status:  http.StatusText(http.StatusBadRequest),
		})
		return
	}

	rewards, err := repo.GetAvailableRewards(ctx, orgId, memberId, locationId)

	if err != nil {
		slog.Error("Error fetching available rewards: ", slog.Any("error", err))
		render.Status(r, http.StatusInternalServerError)
		render.JSON(w, r, models.ErrorMessageResponse{
			Status:  http.StatusText(http.StatusInternalServerError),
			Message: "[getAvailableRewards] An unexpected error occurred: " + err.Error(),
		})
		return
	}
	render.JSON(w, r, rewards)
}

func (s *service) estimatePointEarned(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	orgId := chi.URLParam(r, "orgId")
	memberId := chi.URLParam(r, "memberId")

	programRepo := repositories.GetProgramRepository()
	program, err := programRepo.GetProgram(ctx, orgId)
	if err != nil {
		log.Printf("Error getting program: %s", err.Error())
		render.Status(r, http.StatusInternalServerError)
		render.JSON(w, r, models.ErrorMessageResponse{
			Status:  http.StatusText(http.StatusInternalServerError),
			Message: "[estimatePointEarned] An unexpected error occurred: " + err.Error(),
		})
		return
	}
	if program == nil || !program.Enabled {
		render.Status(r, http.StatusBadRequest)
		render.JSON(w, r, models.ErrorMessageResponse{
			Status:  http.StatusText(http.StatusBadRequest),
			Message: "Loyalty program is not enabled",
		})
		return
	}

	memberRepo := repositories.GetMemberRepository()
	member, err := memberRepo.GetMemberById(ctx, orgId, memberId)
	if err != nil {
		log.Printf("Error getting member: %s", err.Error())
		render.Status(r, http.StatusInternalServerError)
		render.JSON(w, r, models.ErrorMessageResponse{
			Status:  http.StatusText(http.StatusInternalServerError),
			Message: "[estimatePointEarned] An unexpected error occurred: " + err.Error(),
		})
		return
	}
	if member == nil || member.Status == constants.INACTIVE {
		render.Status(r, http.StatusBadRequest)
		render.JSON(w, r, models.ErrorMessageResponse{
			Message: "Invalid member",
			Status:  http.StatusText(http.StatusBadRequest),
		})
		return
	}

	var order models.Order
	if err := json.NewDecoder(r.Body).Decode(&order); err != nil {
		render.Status(r, http.StatusInternalServerError)
		render.JSON(w, r, models.ErrorMessageResponse{
			Status:  http.StatusText(http.StatusInternalServerError),
			Message: "[estimatePointEarned] An unexpected error occurred: " + err.Error(),
		})
		return
	}
	cleanOrder, err := core.ApplyFreeItemQuantityReduction(ctx, orgId, order)
	if err != nil {
		slog.Error(fmt.Sprintf("Error parsing order: %s", err.Error()))
		render.Status(r, http.StatusInternalServerError)
		render.JSON(w, r, models.ErrorMessageResponse{
			Status:  http.StatusText(http.StatusInternalServerError),
			Message: http.StatusText(http.StatusInternalServerError),
		})
		return
	}
	points, err := core.CalculatePointsForOrder(ctx, orgId, cleanOrder)
	if err != nil {
		log.Printf("Error estimating points: %s", err.Error())
		render.Status(r, http.StatusInternalServerError)
		render.JSON(w, r, models.ErrorMessageResponse{
			Status:  http.StatusText(http.StatusInternalServerError),
			Message: "[estimatePointEarned] An unexpected error occurred: " + err.Error(),
		})
		return
	}

	render.JSON(w, r, models.EstimatedResult{
		BalanceChange: points,
	})
}

func (s *service) getEstimatedRedeemedPoints(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	orgId := chi.URLParam(r, "orgId")
	memberId := chi.URLParam(r, "memberId")

	programRepo := repositories.GetProgramRepository()
	program, err := programRepo.GetProgram(ctx, orgId)
	if err != nil {
		render.Status(r, http.StatusInternalServerError)
		render.JSON(w, r, models.ErrorMessageResponse{
			Status:  http.StatusText(http.StatusInternalServerError),
			Message: "[getEstimatedRedeemedPoints] An unexpected error occurred: " + err.Error(),
		})
		return
	}
	if program == nil || !program.Enabled {
		render.Status(r, http.StatusBadRequest)
		render.JSON(w, r, models.ErrorMessageResponse{
			Message: "Loyalty program is not enabled",
			Status:  http.StatusText(http.StatusBadRequest),
		})
		return
	}
	memberRepo := repositories.GetMemberRepository()
	member, err := memberRepo.GetMemberById(ctx, orgId, memberId)
	if err != nil {
		log.Printf("Error getting member: %s", err.Error())
		render.Status(r, http.StatusInternalServerError)
		render.JSON(w, r, models.ErrorMessageResponse{
			Status:  http.StatusText(http.StatusInternalServerError),
			Message: "[getEstimatedRedeemedPoints] An unexpected error occurred: " + err.Error(),
		})
		return
	}
	if member == nil || member.Status == constants.INACTIVE {
		render.Status(r, http.StatusBadRequest)
		render.JSON(w, r, models.ErrorMessageResponse{
			Message: "Invalid member",
			Status:  http.StatusText(http.StatusBadRequest),
		})
		return
	}

	var order models.Order
	if err := json.NewDecoder(r.Body).Decode(&order); err != nil {
		render.Status(r, http.StatusInternalServerError)
		render.JSON(w, r, models.ErrorMessageResponse{
			Status:  http.StatusText(http.StatusInternalServerError),
			Message: "[getEstimatedRedeemedPoints] An unexpected error occurred: " + err.Error(),
		})
		return
	}

	points, err := core.EstimatePointsRedeemed(ctx, orgId, order)
	if err != nil {
		slog.Error("Error while calculating estimated points: ", slog.Any("error", err))
		render.Status(r, http.StatusInternalServerError)
		render.JSON(w, r, models.ErrorMessageResponse{
			Status:  http.StatusText(http.StatusInternalServerError),
			Message: "[getEstimatedRedeemedPoints] An unexpected error occurred: " + err.Error(),
		})
		return
	}

	render.JSON(w, r, models.EstimatedResult{
		BalanceChange: points,
	})
}

func (s *service) getMemberRedemptions(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	orgId, memberId := chi.URLParam(r, "orgId"), chi.URLParam(r, "memberId")
	cursor := r.URL.Query().Get("cursor")
	limit := int32(20)
	if r.URL.Query().Has("limit") {
		parsed, _ := strconv.ParseInt(r.URL.Query().Get("limit"), 10, 32)
		limit = int32(parsed)
	}

	redemptionRepo := repositories.GetRedemptionRepository()
	result, err := redemptionRepo.GetMemberRedemptions(ctx, orgId, memberId, cursor, limit)
	if err != nil {
		render.Status(r, http.StatusInternalServerError)
		render.JSON(w, r, models.ErrorMessageResponse{
			Status:  http.StatusText(http.StatusInternalServerError),
			Message: "[getMemberRedemptions] An unexpected error occurred: " + err.Error(),
		})
		return
	}

	render.JSON(w, r, result)
}

func (s *service) searchMemberRedemptions(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	orgId, memberId := chi.URLParam(r, "orgId"), chi.URLParam(r, "memberId")
	orderId := r.URL.Query().Get("orderId")
	if len(orderId) == 0 {
		render.Status(r, http.StatusBadRequest)
		render.JSON(w, r, models.ErrorMessageResponse{
			Message: "Order ID is required",
			Status:  http.StatusText(http.StatusBadRequest),
		})
		return
	}

	redemptionRepo := repositories.GetRedemptionRepository()
	result, err := redemptionRepo.GetRedemptionsByOrderId(ctx, orgId, memberId, orderId)
	if err != nil {
		log.Printf("Error getting member redemptions: %s", err.Error())
		render.Status(r, http.StatusInternalServerError)
		render.JSON(w, r, models.ErrorMessageResponse{
			Status:  http.StatusText(http.StatusInternalServerError),
			Message: "[searchMemberRedemptions] An unexpected error occurred: " + err.Error(),
		})
		return
	}

	render.JSON(w, r, result)
}

func (s *service) getMemberActivity(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	orgId := chi.URLParam(r, "orgId")
	memberId := chi.URLParam(r, "memberId")
	cursor := r.URL.Query().Get("cursor")
	limit := int32(20)
	if r.URL.Query().Has("limit") {
		parsed, _ := strconv.ParseInt(r.URL.Query().Get("limit"), 10, 32)
		limit = int32(parsed)
	}

	programRepo := repositories.GetProgramRepository()
	program, err := programRepo.GetProgram(ctx, orgId)
	if err != nil {
		render.Status(r, http.StatusInternalServerError)
		render.JSON(w, r, models.ErrorMessageResponse{
			Status:  http.StatusText(http.StatusInternalServerError),
			Message: "[getMemberActivity] An unexpected error occurred: " + err.Error(),
		})
		return
	}
	if program == nil || !program.Enabled {
		render.Status(r, http.StatusBadRequest)
		render.JSON(w, r, models.ErrorMessageResponse{
			Message: "Loyalty program is not enabled",
			Status:  http.StatusText(http.StatusBadRequest),
		})
		return
	}

	memberRepo := repositories.GetMemberRepository()
	member, err := memberRepo.GetMemberById(ctx, orgId, memberId)
	if err != nil {
		render.Status(r, http.StatusInternalServerError)
		render.JSON(w, r, models.ErrorMessageResponse{
			Status:  http.StatusText(http.StatusInternalServerError),
			Message: "[getMemberActivity] An unexpected error occurred: " + err.Error(),
		})
		return
	}
	if member == nil {
		render.Status(r, http.StatusBadRequest)
		render.JSON(w, r, models.ErrorMessageResponse{
			Message: "Invalid member",
			Status:  http.StatusText(http.StatusBadRequest),
		})
		return
	}
	activityRepo := repositories.GetActivityRepository()
	activities, err := activityRepo.GetMemberActivities(ctx, orgId, memberId, cursor, limit)
	if err != nil {
		render.Status(r, http.StatusInternalServerError)
		render.JSON(w, r, models.ErrorMessageResponse{
			Status:  http.StatusText(http.StatusInternalServerError),
			Message: "[getMemberActivity] An unexpected error occurred: " + err.Error(),
		})
		return
	}
	render.JSON(w, r, activities)
}

func (s *service) updateBalance(w http.ResponseWriter, r *http.Request) {
	slog.Info("                       API updateBalance")

	ctx := r.Context()
	orgId := chi.URLParam(r, "orgId")
	memberId := chi.URLParam(r, "memberId")
	locationId := r.URL.Query().Get("locationId")
	memberRepo, err := s.getProvider(locationId, orgId)
	if err != nil {
		slog.Error("Error getting provider: ", slog.Any("error", err))
		render.Status(r, http.StatusInternalServerError)
		render.JSON(w, r, models.ErrorMessageResponse{
			Status:  http.StatusText(http.StatusInternalServerError),
			Message: "[updateBalance] An unexpected error occurred: " + err.Error(),
		})
		return
	}
	var input inputs.UpdatePoints
	validationError := utils.ValidateRequestBody(r, &input)
	if validationError != nil {
		render.JSON(w, r, validationError)
		return
	}
	programRepo := repositories.GetProgramRepository()
	program, err := programRepo.GetProgram(ctx, orgId)
	if err != nil {
		render.Status(r, http.StatusInternalServerError)
		render.JSON(w, r, models.ErrorMessageResponse{
			Status:  http.StatusText(http.StatusInternalServerError),
			Message: "[updateBalance] An unexpected error occurred: " + err.Error(),
		})
		return
	}
	if program == nil || !program.Enabled {
		render.Status(r, http.StatusBadRequest)
		render.JSON(w, r, models.ErrorMessageResponse{
			Message: "Loyalty program is not enabled",
			Status:  http.StatusText(http.StatusBadRequest),
		})
		return
	}
	member, err := memberRepo.GetMemberById(ctx, orgId, locationId, memberId)
	if err != nil {
		render.Status(r, http.StatusInternalServerError)
		render.JSON(w, r, models.ErrorMessageResponse{
			Status:  http.StatusText(http.StatusInternalServerError),
			Message: "[updateBalance] An unexpected error occurred: " + err.Error(),
		})
		return
	}
	if member == nil || member.Status == constants.INACTIVE {
		render.Status(r, http.StatusBadRequest)
		render.JSON(w, r, models.ErrorMessageResponse{
			Message: "Invalid member",
			Status:  http.StatusText(http.StatusBadRequest),
		})
		return
	}

	bal, err := memberRepo.GetMemberBalance(ctx, orgId, locationId, memberId)
	if err != nil {
		render.Status(r, http.StatusInternalServerError)
		render.JSON(w, r, models.ErrorMessageResponse{
			Status:  http.StatusText(http.StatusInternalServerError),
			Message: "[updateBalance] An unexpected error occurred: " + err.Error(),
		})
		return
	}

	pointsChanged := *input.Points - bal.AvailableBalance
	var prevAvailableRewards *models.RewardList

	bal.AvailableBalance = *input.Points
	if pointsChanged > 0 {
		prevAvailableRewards, err = core.GetAvailableRewards(ctx, orgId, memberId, "")
		if err != nil {
			slog.Error("Error fetching old rewards:", slog.Any("errors", err))
			render.Status(r, http.StatusInternalServerError)
			render.JSON(w, r, models.ErrorMessageResponse{
				Status:  http.StatusText(http.StatusInternalServerError),
				Message: "[updateBalance] An unexpected error occurred: " + err.Error(),
			})
		}
		bal.LifeTimeBalance += pointsChanged
	}

	memberActivity := models.Activity{
		Action:        string(constants.Action(constants.ADJUSTED)),
		BalanceChange: &pointsChanged,
	}

	err = core.MemberActivities(ctx, orgId, memberId, locationId, memberActivity)
	if err != nil {
		slog.Error("Error creating member activity when updating balance:", "error", err)
	}

	balance, err := memberRepo.UpdateMemberBalance(ctx, orgId, locationId, bal)

	if err != nil {
		render.Status(r, http.StatusInternalServerError)
		render.JSON(w, r, models.ErrorMessageResponse{
			Status:  http.StatusText(http.StatusInternalServerError),
			Message: "[updateBalance] An unexpected error occurred: " + err.Error(),
		})
		return
	}
	if pointsChanged != 0 {
		go services.PushPassUpdates(context.Background(), *member)
		go services.UpdateExistingGooglePass(context.Background(), *program, *member)
	}

	newAvailableRewards, err := core.GetAvailableRewards(ctx, orgId, memberId, "")

	if err != nil {
		slog.Error("Error fetching newly available rewards:", slog.Any("errors", err))
		render.Status(r, http.StatusInternalServerError)
		render.JSON(w, r, models.ErrorMessageResponse{
			Status:  http.StatusText(http.StatusInternalServerError),
			Message: "[updateBalance] An unexpected error occurred: " + err.Error(),
		})
	}

	if newAvailableRewards != nil && prevAvailableRewards != nil {
		newRewards := core.GetNewlyAvailableRewards(prevAvailableRewards.AvailableRewards, newAvailableRewards.AvailableRewards)

		if len(newRewards) > 0 {
			for _, reward := range newRewards {
				activity := models.Activity{
					Action: string(constants.UNLOCK_REWARD),
					Payload: &models.RewardPayload{
						AppliedReward: models.AppliedReward{
							Reward: reward,
						},
					},
				}
				err := core.BatchActivityToCtx(ctx, orgId, memberId, locationId, activity)
				if err != nil {
					slog.Error("Error creating unlock reward activity when updating balance:", "error", err)
				}
			}

			rewardNames := utils.Map(newRewards, func(reward models.RewardRule) string { return reward.Name })
			go SendUnlockRewardNotifications(context.Background(), orgId, *member, rewardNames)
		}
	}

	go core.PersistActivitiesFromCtx(ctx)

	render.JSON(w, r, balance)
}

func (s *service) deleteMember(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	orgId := chi.URLParam(r, "orgId")
	memberId := chi.URLParam(r, "memberId")

	repo := repositories.GetMemberRepository()
	member, err := repo.GetMemberById(ctx, orgId, memberId)

	if err != nil {
		slog.Error("Error getting member: ", slog.Any("error", err))
		render.Status(r, http.StatusInternalServerError)
		render.JSON(w, r, models.ErrorMessageResponse{
			Status:  http.StatusText(http.StatusInternalServerError),
			Message: "[deleteMember] An unexpected error occurred: " + err.Error(),
		})
		return
	}
	if member == nil {
		render.Status(r, http.StatusBadRequest)
		render.JSON(w, r, models.ErrorMessageResponse{
			Status:  http.StatusText(http.StatusBadRequest),
			Message: "Invalid member ID",
		})
		return
	}

	err = repo.DeleteMember(ctx, *member)
	if err != nil {
		slog.Error("Error deleting member: ", slog.Any("error", err))
		render.Status(r, http.StatusInternalServerError)
		render.JSON(w, r, models.ErrorMessageResponse{
			Status:  http.StatusText(http.StatusInternalServerError),
			Message: "[deleteMember] An unexpected error occurred: " + err.Error(),
		})
		return
	}

	render.Status(r, 200)
}

func (s *service) estimateSnapshot(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	orgId := chi.URLParam(r, "orgId")
	memberId := chi.URLParam(r, "memberId")

	programRepo := repositories.GetProgramRepository()
	program, err := programRepo.GetProgram(ctx, orgId)
	if err != nil {
		render.Status(r, http.StatusInternalServerError)
		render.JSON(w, r, models.ErrorMessageResponse{
			Status:  http.StatusText(http.StatusInternalServerError),
			Message: "[estimateSnapshot] An unexpected error occurred: " + err.Error(),
		})
		return
	}
	if program == nil || !program.Enabled {
		render.Status(r, http.StatusBadRequest)
		render.JSON(w, r, models.ErrorMessageResponse{
			Message: "Loyalty program is not enabled",
			Status:  http.StatusText(http.StatusBadRequest),
		})
		return
	}

	memberRepo := repositories.GetMemberRepository()
	member, err := memberRepo.GetMemberById(ctx, orgId, memberId)
	if err != nil {
		render.Status(r, http.StatusInternalServerError)
		render.JSON(w, r, models.ErrorMessageResponse{
			Status:  http.StatusText(http.StatusInternalServerError),
			Message: "[estimateSnapshot] An unexpected error occurred: " + err.Error(),
		})
		return
	}
	if member == nil || member.Status == constants.INACTIVE || !member.Enrolled {
		render.Status(r, http.StatusBadRequest)
		render.JSON(w, r, models.ErrorMessageResponse{
			Message: "Invalid member",
			Status:  http.StatusText(http.StatusBadRequest),
		})
		return
	}

	var estimateRequest inputs.EstimateSnapshotInput
	validationError := utils.ValidateRequestBody(r, &estimateRequest)
	if validationError != nil {
		render.JSON(w, r, validationError)
		return
	}

	snapshot, err := core.EstimateSnapshot(ctx, orgId, estimateRequest, memberId)
	if err != nil {
		slog.Error("Error estimating snapshot:", slog.Any("errors", err))
		render.JSON(w, r, models.ErrorMessageResponse{
			Status:  http.StatusText(http.StatusInternalServerError),
			Message: "[estimateSnapshot] An unexpected error occurred: " + err.Error(),
		})
	}

	render.JSON(w, r, snapshot)
}

func (s *service) sendMemberRewardSummary(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	orgId := chi.URLParam(r, "orgId")
	identifier := r.URL.Query().Get("identifier")
	identifier = strings.ReplaceAll(identifier, " ", "+")

	if identifier == "" {
		slog.Error("Missing required parameters")
		render.Status(r, http.StatusBadRequest)
		render.JSON(w, r, models.ErrorMessageResponse{
			Message: "Missing required parameter: email",
			Status:  http.StatusText(http.StatusBadRequest),
		})
		return
	}

	programRepo := repositories.GetProgramRepository()
	program, err := programRepo.GetProgram(ctx, orgId)

	if err != nil {
		slog.Error("Error getting program:", slog.Any("errors", err))
		render.Status(r, http.StatusInternalServerError)
		render.JSON(w, r, models.ErrorMessageResponse{
			Status:  http.StatusText(http.StatusInternalServerError),
			Message: "[sendMemberRewardSummary] An unexpected error occurred: " + err.Error(),
		})
		return
	}
	if program == nil || !program.Enabled || program.PageSlug == nil {
		render.Status(r, http.StatusBadRequest)
		render.JSON(w, r, models.ErrorMessageResponse{
			Message: "Loyalty program is not enabled",
			Status:  http.StatusText(http.StatusBadRequest),
		})
	}

	var foundMember *models.Member
	memberRepo := repositories.GetMemberRepository()
	if utils.IsEmail(identifier) {
		foundMember, err = memberRepo.GetMemberByEmail(ctx, orgId, identifier)
		if err != nil {
			slog.Error("Error searching member", "error", err)
			render.JSON(w, r, models.ErrorMessageResponse{
				Status:  http.StatusText(http.StatusInternalServerError),
				Message: "[sendMemberRewardSummary] An unexpected error occurred: " + err.Error(),
			})
			return
		}
	} else {
		// Search by ID
		foundMember, err = memberRepo.GetMemberById(ctx, orgId, identifier)
		if err != nil {
			slog.Error("Error searching member", "error", err)
			render.JSON(w, r, models.ErrorMessageResponse{
				Status:  http.StatusText(http.StatusInternalServerError),
				Message: "[sendMemberRewardSummary] An unexpected error occurred: " + err.Error(),
			})
			return
		}
	}

	if foundMember == nil || !foundMember.Enrolled {
		render.Status(r, http.StatusBadRequest)
		render.JSON(w, r, models.ErrorMessageResponse{
			Message: "We could not find a member with the email address provided.",
			Status:  http.StatusText(http.StatusBadRequest),
		})
		return
	}

	if foundMember.Status == constants.INACTIVE {
		render.Status(r, http.StatusBadRequest)
		render.JSON(w, r, models.ErrorMessageResponse{
			Message: "Member is not active.",
			Status:  http.StatusText(http.StatusBadRequest),
		})
		return
	}

	balance, err := memberRepo.GetMemberBalance(ctx, foundMember.ID)

	if err != nil {
		slog.Error("Error getting member balance: ", slog.Any("error", err))
		render.Status(r, http.StatusInternalServerError)
		render.JSON(w, r, models.ErrorMessageResponse{
			Status:  http.StatusText(http.StatusInternalServerError),
			Message: "[sendMemberRewardSummary] An unexpected error occurred: " + err.Error(),
		})
		return
	}

	rewards, err := core.GetAvailableRewards(ctx, orgId, foundMember.ID, "")

	if err != nil {
		slog.Error("Error fetching available rewards: ", slog.Any("error", err))
		render.Status(r, http.StatusInternalServerError)
		render.JSON(w, r, models.ErrorMessageResponse{
			Status:  http.StatusText(http.StatusInternalServerError),
			Message: "[sendMemberRewardSummary] An unexpected error occurred: " + err.Error(),
		})
		return
	}

	locationsFromOOM, err := services.GetLocations(orgId)

	if err != nil {
		slog.Error("Error getting locations from OOM:", "error", err)
		render.Render(w, r, models.ErrorMessageResponse{
			StatusCode: http.StatusInternalServerError,
			Status:     http.StatusText(http.StatusInternalServerError),
			Message:    "[sendMemberRewardSummary] An unexpected error occurred: " + err.Error(),
		})
		return
	}

	if locationsFromOOM == nil || len(*locationsFromOOM) == 0 {
		slog.Error("No location available in OOM")
		render.Render(w, r, models.ErrorMessageResponse{
			StatusCode: http.StatusBadRequest,
			Status:     http.StatusText(http.StatusBadRequest),
			Message:    "No location available in OOM",
		})
		return
	}

	locationMap := make(map[string]string)
	for _, location := range *locationsFromOOM {
		locationMap[location.PosLocationId] = location.Name
	}

	availableRewards := make([]models.RewardForSummary, 0, len(rewards.AvailableRewards))

	for _, reward := range rewards.AvailableRewards {
		locationNames := make([]string, 0, len(reward.Locations))
		for _, locID := range reward.Locations {
			if name, exists := locationMap[locID]; exists {
				locationNames = append(locationNames, name)
			}
		}

		availableRewards = append(availableRewards, models.RewardForSummary{
			Name:     reward.Name,
			Points:   reward.PointsRequired,
			Location: locationNames,
		})
	}

	var rewardUrl string
	memberAppUrl := os.Getenv("LOYALTY_MEMBER_APP_URL")
	if len(memberAppUrl) > 0 {
		rewardUrl = fmt.Sprintf("%s/%s/member/%s", memberAppUrl, *program.PageSlug, foundMember.ID)
	}

	var recipientMedium string

	if len(foundMember.Email) > 0 {
		payload := models.RewardSummaryPayload{
			Program: models.ProgramRewardSummary{
				Name:    program.Name,
				Term:    program.PluralTerm,
				Rewards: availableRewards,
			},
			Member: models.MemberForSummary{
				MemberId: foundMember.Code,
				Balance:  balance.AvailableBalance,
			},
			RewardUrl: rewardUrl,
		}

		if program.Logo != nil && *program.Logo != "" {
			payload.Program.Logo = program.Logo
		}
		slog.Info("Sending reward summary email with ", "payload", payload)
		if err := notifications.TriggerNovuWorkflow(ctx, notifications.REWARD_SUMMARY, foundMember.ID, foundMember.Email, foundMember.Phone, payload); err != nil {
			slog.Error("Error triggering Novu", "error", err)
			render.JSON(w, r, models.ErrorMessageResponse{
				Status:  http.StatusText(http.StatusInternalServerError),
				Message: "[sendMemberRewardSummary] An unexpected error occurred: " + err.Error(),
			})
			return
		}
		recipientMedium = "EMAIL"
	} else if len(foundMember.Phone) > 0 {
		payload := models.RewardSummarySmsPayload{
			RewardUrl:   rewardUrl,
			ProgramName: program.Name,
			Name:        &foundMember.FirstName,
		}
		slog.Info("Sending reward summary sms with ", "payload", payload)
		if err := notifications.TriggerNovuWorkflow(ctx, notifications.REWARD_SUMMARY_SMS, foundMember.ID, foundMember.Email, foundMember.Phone, payload); err != nil {
			slog.Error("Error triggering Novu", "error", err)
			render.JSON(w, r, models.ErrorMessageResponse{
				Status:  http.StatusText(http.StatusInternalServerError),
				Message: "[sendMemberRewardSummary] An unexpected error occurred: " + err.Error(),
			})
			return
		}
		recipientMedium = "PHONE"
	} else {
		render.JSON(w, r, models.ErrorMessageResponse{
			Status:  http.StatusText(http.StatusBadRequest),
			Message: "Missing email and phone number!",
		})
		return
	}

	analyticsService, err := analytics.NewAnalyticsService()
	if err != nil {
		slog.Error("Analytics unavailable:", "error", err)
	}
	// Track enrollment
	if err := analyticsService.TrackEvent(foundMember, analytics.EVENT_VIEW_REWARD_SUMMARY, orgId, map[string]interface{}{
		"recipientMedium": recipientMedium,
	}); err != nil {
		slog.Error("Error tracking reward summary view", "error", err)
	}

	render.Status(r, http.StatusOK)
	render.JSON(w, r, map[string]string{
		"Status":  http.StatusText(http.StatusOK),
		"Message": "Summary successfully sent!",
	})
}

func (s *service) exportMembers(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	orgId := chi.URLParam(r, "orgId")

	var input inputs.ExportCustomersInput
	if validationError := utils.ValidateRequestBody(r, &input); validationError != nil {
		render.JSON(w, r, validationError)
		return
	}

	jobId := uuid.New().String()
	now := time.Now().UnixMilli()

	exportJob := &models.ExportJob{
		ID:             jobId,
		OrganizationID: orgId,
		Status:         models.ExportJobStatusPending,
		CreatedAt:      now,
		UpdatedAt:      now,
	}

	// Save job to DynamoDB
	exportJobRepo := repositories.GetExportJobRepository()
	if err := exportJobRepo.CreateExportJob(ctx, exportJob); err != nil {
		slog.Error("Error creating export job", slog.Any("error", err))
		render.Status(r, http.StatusInternalServerError)
		render.JSON(w, r, models.ErrorMessageResponse{
			Status:  http.StatusText(http.StatusInternalServerError),
			Message: "[exportMembers] " + err.Error(),
		})
		return
	}

	if eb := eventbroker.GetEventBroker(); eb != nil {
		event := models.ExportEvent{
			JobID:               jobId,
			OrganizationId:      orgId,
			Groups:              input.Groups,
			CustomerType:        input.CustomerType,
			MarketingSubscriber: input.MarketingSubscriber,
			EnrollmentSource:    input.EnrollmentSource,
		}

		dataBytes, err := json.Marshal(event)

		if err != nil {
			slog.Error("Error serializing order event:", "error", err)
		} else {
			exportErr := eb.Publish(context.Background(), eventsLib.Message{
				AggregateId:   fmt.Sprintf("org#%s#export", orgId),
				AggregateType: workers.GetEventSubjectWithPrefix("Loyalty.export"),
				Data:          dataBytes,
			})

			if exportErr != nil {
				slog.Error("Error publishing customer export event:", "error", exportErr)
			}
		}
	}
	render.JSON(w, r, map[string]interface{}{
		"jobId":  jobId,
		"status": models.ExportJobStatusPending,
	})
}

func (s *service) getExportJobStatus(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	orgId := chi.URLParam(r, "orgId")
	jobId := chi.URLParam(r, "jobId")

	exportJobRepo := repositories.GetExportJobRepository()
	job, err := exportJobRepo.GetExportJob(ctx, orgId, jobId)
	if err != nil {
		slog.Error("Error getting export job", slog.Any("error", err))
		http.Error(w, http.StatusText(http.StatusInternalServerError), http.StatusInternalServerError)
		return
	}

	if job == nil {
		render.Status(r, http.StatusNotFound)
		render.JSON(w, r, models.ErrorMessageResponse{
			Status:  http.StatusText(http.StatusNotFound),
			Message: fmt.Sprintf("Export job with ID '%s' not found", jobId),
		})
		return
	}

	response := map[string]interface{}{
		"jobId":  job.ID,
		"status": job.Status,
	}

	if job.Status == models.ExportJobStatusCompleted && job.FileURL != nil {
		// Generate presigned URL for S3 download
		presignedURL, err := utils.GeneratePresignedURL(*job.FileURL)
		if err != nil {
			slog.Error("Error generating presigned URL", slog.Any("error", err))
			http.Error(w, http.StatusText(http.StatusInternalServerError), http.StatusInternalServerError)
			return
		}
		response["downloadUrl"] = presignedURL
	}

	if job.Status == models.ExportJobStatusFailed {
		response["error"] = "Export failed"
	}

	render.JSON(w, r, response)
}
