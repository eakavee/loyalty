package members

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"log/slog"
	"net/http"
	"oolio/loyalty-management-service/analytics"
	"oolio/loyalty-management-service/constants"
	"oolio/loyalty-management-service/core"
	"oolio/loyalty-management-service/models"
	"oolio/loyalty-management-service/models/inputs"
	"oolio/loyalty-management-service/notifications"
	"oolio/loyalty-management-service/repositories"
	"oolio/loyalty-management-service/services"
	"oolio/loyalty-management-service/utils"
	"os"
	"strconv"
	"strings"
	"sync"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/render"
)

func Routes(router chi.Router) {
	router.Group(func(r chi.Router) {
		r.Get("/", getMemberList)
		r.Get("/search", searchMembers)
		r.Get("/lookup", lookupMember)
		r.Get("/{memberId}", getMember)
		r.Get("/get-all", getAllMembers)
		r.Get("/{memberId}/balance", getMemberBalance)
		r.Get("/{memberId}/rewards", getAvailableRewards)
		r.Get("/{memberId}/redemptions", getMemberRedemptions)
		r.Get("/{memberId}/redemptions/search", searchMemberRedemptions)
		r.Get("/{memberId}/activities", getMemberActivity)
	})

	router.Group(func(r chi.Router) {
		r.Post("/", createAndEnrollMember)
		r.Post("/{memberId}/enroll", enrollMember)
		r.Post("/{memberId}/deactivate", deactivateMember)
		r.Post("/{memberId}/estimate-points", estimatePointEarned)
		r.Post("/{memberId}/estimate-redemption", getEstimatedRedeemedPoints)
		r.Post("/{memberId}/estimate", estimateSnapshot)
		r.Post("/reward-summary", sendMemberRewardSummary)
	})

	router.Group(func(r chi.Router) {
		r.Patch("/{memberId}", updateMember)
		r.Patch("/{memberId}/balance", updateBalance)
	})

	router.Group(func(r chi.Router) {
		r.Delete("/{memberId}", deleteMember)
	})
}

func getMember(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	orgId := chi.URLParam(r, "orgId")
	memberId := chi.URLParam(r, "memberId")

	repo := repositories.GetMemberRepository()
	member, err := repo.GetMemberById(ctx, orgId, memberId)

	if err != nil {
		log.Printf("Error getting member: %s", err.Error())
		http.Error(w, http.StatusText(http.StatusInternalServerError), http.StatusInternalServerError)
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

	balance, err := repo.GetMemberBalance(ctx, memberId)
	if err != nil {
		log.Printf("Error getting member balance: %s", err.Error())
		http.Error(w, http.StatusText(http.StatusInternalServerError), http.StatusInternalServerError)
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

	render.JSON(w, r, member)
}

func getMemberBalance(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	memberId := chi.URLParam(r, "memberId")

	repo := repositories.GetMemberRepository()
	balance, err := repo.GetMemberBalance(ctx, memberId)
	if err != nil {
		log.Printf("Error getting member balance: %s", err.Error())
		http.Error(w, http.StatusText(http.StatusInternalServerError), http.StatusInternalServerError)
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
		slog.Error("Error getting program", err)
		return
	}

	if program.PageSlug == nil {
		return
	}

	earningRepo := repositories.GetEarningRuleRepository()
	rules, err := earningRepo.GetAllEarningRules(ctx, orgId, "")
	if err != nil {
		slog.Error("Error getting earning rules", err)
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
		slog.Error("Error getting program", err)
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

func CreateRewardsForMember(ctx context.Context, memberRewardRepo *repositories.MemberRewardRepository, memberId string, rewards []models.RewardRule) {
	// Early return if no rewards to process
	if len(rewards) == 0 {
		slog.Info("Successfully created rewards for member", "memberId", memberId)
		return
	}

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
				existingMap, err := memberRewardRepo.GetMemberRewardsById(ctx, memberId, reward.ID)
				if err != nil {
					errChan <- fmt.Errorf("failed to check existing reward for member %s: %w", memberId, err)
					return
				}

				// Only create if reward doesn't exist
				if existingMap == nil {
					input := inputs.CreateMemberReward{
						MemberID:     memberId,
						RewardRuleID: reward.ID,
					}

					if _, err := memberRewardRepo.CreateMemberReward(ctx, input); err != nil {
						errChan <- fmt.Errorf("failed to create reward %s for member %s: %w",
							reward.ID, memberId, err)
						return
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
			len(errors), memberId)
		for _, err := range errors {
			errMsg += "\n" + err.Error()
		}
		slog.Error(errMsg)
	} else {
		slog.Info("Successfully created rewards for member", "memberId", memberId)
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

func createAndEnrollMember(w http.ResponseWriter, r *http.Request) {
	var input inputs.CreateCustomerInput
	validationError := utils.ValidateRequestBody(r, &input)
	if validationError != nil {
		render.JSON(w, r, validationError)
		return
	}

	ctx := r.Context()
	orgId := chi.URLParam(r, "orgId")
	locationId := r.URL.Query().Get("locationId")
	repo := repositories.GetMemberRepository()
	rewardRuleRepo := repositories.GetRewardRuleRepository()
	memberRewardRepo := repositories.GetMemberRewardRepository()

	duplicated, err := repo.ExistByEmailOrPhoneOrCode(ctx, orgId, input.Email, input.Phone, input.Code)
	if err != nil {
		log.Printf("Error checking member duplication: %s", err.Error())
		http.Error(w, http.StatusText(http.StatusInternalServerError), http.StatusInternalServerError)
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

	member, err := repo.CreateMember(ctx, orgId, input)

	if err != nil {
		log.Printf("Error creating member: %s", err.Error())
		http.Error(w, http.StatusText(http.StatusInternalServerError), http.StatusInternalServerError)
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

	balance, err := repo.CreateNewBalance(ctx, member.ID)
	if err != nil {
		log.Printf("Error creating member balance: %s", err.Error())
		http.Error(w, http.StatusText(http.StatusInternalServerError), http.StatusInternalServerError)
		return
	}
	member.Balance = balance

	if member.Enrolled {
		memberActivity := models.Activity{
			Action: string(constants.Action(constants.ENROLLED)),
		}
		err = core.MemberActivities(ctx, orgId, member.ID, locationId, memberActivity)
		if err != nil {
			log.Printf("Error creating member enroll activity: %s", err.Error())
			http.Error(w, http.StatusText(http.StatusInternalServerError), http.StatusInternalServerError)
		}

		//create associations with only event based rules when creating member.
		rewardRules, err := rewardRuleRepo.GetAllNonPointBasedRewardRules(
			ctx, orgId, constants.SIGN_UP)

		if err != nil {
			slog.Error("Error getting rewards when creating and enrolling member", err)
			http.Error(w, http.StatusText(http.StatusInternalServerError), http.StatusInternalServerError)
			return
		}

		// send notification in non-blocking fashion
		go sendWelcomeNotifications(context.Background(), orgId, *member)
		if len(rewardRules) > 0 {
			go CreateRewardsForMember(context.Background(), memberRewardRepo, member.ID, rewardRules)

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

func enrollMember(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	orgId := chi.URLParam(r, "orgId")
	memberId := chi.URLParam(r, "memberId")

	repo := repositories.GetMemberRepository()
	rewardRuleRepo := repositories.GetRewardRuleRepository()
	memberRewardRepo := repositories.GetMemberRewardRepository()

	member, err := repo.GetMemberById(ctx, orgId, memberId)
	var input inputs.EnrollCustomerInput
	if validationError := utils.ValidateRequestBody(r, &input); validationError != nil {
		render.JSON(w, r, validationError)
		return
	}

	if err != nil {
		slog.Error("Error getting member:", err)
		http.Error(w, http.StatusText(http.StatusInternalServerError), http.StatusInternalServerError)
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

	if member.Enrolled == input.Enrolled {
		render.Status(r, http.StatusOK)
		render.JSON(w, r, member)
		return
	}

	member, err = repo.EnrolMember(ctx, member, input)

	if err != nil {
		if input.Enrolled {
			slog.Error("Error enrolling customer: ", err)
			render.JSON(w, r, models.ErrorMessageResponse{
				Status:  http.StatusText(http.StatusInternalServerError),
				Message: "Error enrolling customer",
			})
			return
		} else {
			slog.Error("Error delisting customer: ", err)
			render.JSON(w, r, models.ErrorMessageResponse{
				Status:  http.StatusText(http.StatusInternalServerError),
				Message: "Error delisting customer",
			})
			return
		}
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

	balance, err := repo.GetMemberBalance(ctx, member.ID)
	if balance == nil || err != nil {
		slog.Error("Error getting member balance:", err)
	}
	if balance != nil && !input.Enrolled {
		balance.AvailableBalance = 0
		balance.LifeTimeBalance = 0

		balance, err = repo.UpdateMemberBalance(ctx, balance)
		if balance == nil || err != nil {
			slog.Error("Error clearing member balance:", err)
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
		slog.Error("Error creating member activity:", err)
		render.JSON(w, r, models.ErrorMessageResponse{
			Status:  http.StatusText(http.StatusInternalServerError),
			Message: "Error creating member activity",
		})
		return
	}

	if input.Enrolled {
		member.Balance = balance
		//create associations with only event based rules when creating member.
		rewardRules, err := rewardRuleRepo.GetAllNonPointBasedRewardRules(
			ctx, orgId, constants.SIGN_UP)

		if err != nil {
			slog.Error("", err)
			http.Error(w, http.StatusText(http.StatusInternalServerError), http.StatusInternalServerError)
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
				go CreateRewardsForMember(context.Background(), memberRewardRepo, member.ID, filteredRewards)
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

func getMemberList(w http.ResponseWriter, r *http.Request) {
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
		log.Printf("Error getting member list: %s", err.Error())
		http.Error(w, http.StatusText(http.StatusInternalServerError), http.StatusInternalServerError)
		return
	}

	bulkGetMembersBalance(ctx, memberList.Items)

	render.JSON(w, r, memberList)
}

func getAllMembers(w http.ResponseWriter, r *http.Request) {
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
		slog.Error("Error getting all members: ", err)
		render.JSON(w, r, models.ErrorMessageResponse{
			Status:  http.StatusText(http.StatusInternalServerError),
			Message: "Error getting all members",
		})
		return
	}

	if getBalance {
		bulkGetMembersBalance(ctx, allMembers)
	}
	render.JSON(w, r, allMembers)
}

func searchMembers(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	orgId := chi.URLParam(r, "orgId")
	query := r.URL.Query().Get("query")
	cursor := r.URL.Query().Get("cursor")
	group := r.URL.Query().Get("group")
	limit := int32(20)
	if r.URL.Query().Has("limit") {
		parsed, _ := strconv.ParseInt(r.URL.Query().Get("limit"), 10, 32)
		limit = int32(parsed)
	}

	repo := repositories.GetMemberRepository()

	memberList, err := repo.SearchMember(ctx, orgId, query, cursor, limit, group)
	if err != nil {
		log.Printf("Error getting member list: %s", err.Error())
		http.Error(w, http.StatusText(http.StatusInternalServerError), http.StatusInternalServerError)
		return
	}

	bulkGetMembersBalance(ctx, memberList.Items)

	render.JSON(w, r, memberList)
}

func lookupMember(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	orgId := chi.URLParam(r, "orgId")
	email := r.URL.Query().Get("email")
	phone := r.URL.Query().Get("phone")

	repo := repositories.GetMemberRepository()
	member, err := repo.GetMemberByPhoneOrEmail(ctx, orgId, phone, email)
	if err != nil {
		slog.Error("Error looking up member:", slog.Any("err", err))
		render.Render(w, r, models.ErrorMessageResponse{
			StatusCode: 500,
			Status:     http.StatusText(http.StatusInternalServerError),
			Message:    "Error looking up member",
		})
		return
	}
	if member == nil {
		render.Render(w, r, models.ErrorMessageResponse{
			StatusCode: 404,
			Status:     http.StatusText(http.StatusNotFound),
			Message:    "Member not found",
		})
		return
	}

	render.JSON(w, r, member)
}

func updateMember(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	orgId := chi.URLParam(r, "orgId")
	memberId := chi.URLParam(r, "memberId")
	var input inputs.UpdateCustomerInput
	if validationError := utils.ValidateRequestBody(r, &input); validationError != nil {
		render.JSON(w, r, validationError)
		return
	}

	repo := repositories.GetMemberRepository()
	member, err := repo.GetMemberById(ctx, orgId, memberId)

	if err != nil {
		log.Printf("Error getting member: %s", err.Error())
		http.Error(w, http.StatusText(http.StatusInternalServerError), http.StatusInternalServerError)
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

	duplicated, err := repo.ExistByEmailOrPhoneOrCode(ctx, orgId, email, phone, code, memberId)
	if err != nil {
		log.Printf("Error checking duplication: %s", err.Error())
		http.Error(w, http.StatusText(http.StatusInternalServerError), http.StatusInternalServerError)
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

	member, err = repo.UpdateMember(ctx, member, input)
	if err != nil {
		log.Printf("Error updating member: %s", err.Error())
		http.Error(w, http.StatusText(http.StatusInternalServerError), http.StatusInternalServerError)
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

	balance, err := repo.GetMemberBalance(ctx, memberId)
	if err != nil {
		log.Printf("Error getting member balance: %s", err.Error())
		http.Error(w, http.StatusText(http.StatusInternalServerError), http.StatusInternalServerError)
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

	render.JSON(w, r, member)
}

func deactivateMember(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	orgId := chi.URLParam(r, "orgId")
	memberId := chi.URLParam(r, "memberId")
	locationId := r.URL.Query().Get("locationId")

	repo := repositories.GetMemberRepository()
	member, err := repo.GetMemberById(ctx, orgId, memberId)

	if err != nil {
		log.Printf("Error getting member: %s", err.Error())
		http.Error(w, http.StatusText(http.StatusInternalServerError), http.StatusInternalServerError)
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
		log.Printf("Error updating member: %s", err.Error())
		http.Error(w, http.StatusText(http.StatusInternalServerError), http.StatusInternalServerError)
		return
	}

	memberActivity := models.Activity{
		Action: string(constants.Action(constants.DELISTED)),
	}

	err = core.MemberActivities(ctx, orgId, member.ID, locationId, memberActivity)
	if err != nil {
		log.Printf("Error creating member delist activity: %s", err.Error())
		http.Error(w, http.StatusText(http.StatusInternalServerError), http.StatusInternalServerError)
	}

	render.JSON(w, r, member)
}

func getAvailableRewards(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	orgId := chi.URLParam(r, "orgId")
	memberId := chi.URLParam(r, "memberId")
	locationId := r.URL.Query().Get("locationId")
	programRepo := repositories.GetProgramRepository()
	program, err := programRepo.GetProgram(ctx, orgId)

	if err != nil {
		log.Printf("Error getting program: %s", err.Error())
		render.Status(r, http.StatusInternalServerError)
		render.JSON(w, r, models.ErrorMessageResponse{
			Message: "Error getting loyalty program",
			Status:  http.StatusText(http.StatusInternalServerError),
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
			Message: "Error getting member",
			Status:  http.StatusText(http.StatusInternalServerError),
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

	rewards, err := core.GetAvailableRewards(ctx, orgId, memberId, locationId)

	if err != nil {
		log.Printf("Error fetching available rewards: %s", err.Error())
		http.Error(w, http.StatusText(http.StatusInternalServerError), http.StatusInternalServerError)
		return
	}
	render.JSON(w, r, rewards)
}

func estimatePointEarned(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	orgId := chi.URLParam(r, "orgId")
	memberId := chi.URLParam(r, "memberId")

	programRepo := repositories.GetProgramRepository()
	program, err := programRepo.GetProgram(ctx, orgId)
	if err != nil {
		log.Printf("Error getting program: %s", err.Error())
		render.Status(r, http.StatusInternalServerError)
		render.JSON(w, r, models.ErrorMessageResponse{
			Message: "Error getting loyalty program",
			Status:  http.StatusText(http.StatusInternalServerError),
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
			Message: "Error getting member",
			Status:  http.StatusText(http.StatusInternalServerError),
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
		log.Printf("Error parsing order: %s", err.Error())
		render.Status(r, http.StatusInternalServerError)
		render.JSON(w, r, models.ErrorMessageResponse{
			Message: "Error parsing order",
			Status:  http.StatusText(http.StatusInternalServerError),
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
			Message: "Error estimating points",
			Status:  http.StatusText(http.StatusInternalServerError),
		})
		return
	}

	render.JSON(w, r, models.EstimatedResult{
		BalanceChange: points,
	})
}

func getEstimatedRedeemedPoints(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	orgId := chi.URLParam(r, "orgId")
	memberId := chi.URLParam(r, "memberId")

	programRepo := repositories.GetProgramRepository()
	program, err := programRepo.GetProgram(ctx, orgId)
	if err != nil {
		log.Printf("Error getting program: %s", err.Error())
		render.Status(r, http.StatusInternalServerError)
		render.JSON(w, r, models.ErrorMessageResponse{
			Message: "Error getting loyalty program",
			Status:  http.StatusText(http.StatusInternalServerError),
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
			Message: "Error getting member",
			Status:  http.StatusText(http.StatusInternalServerError),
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
		log.Printf("Error parsing order: %s", err.Error())
		render.Status(r, http.StatusInternalServerError)
		render.JSON(w, r, models.ErrorMessageResponse{
			Message: "Error parsing order",
			Status:  http.StatusText(http.StatusInternalServerError),
		})
		return
	}

	points, err := core.EstimatePointsRedeemed(ctx, orgId, order)

	if err != nil {
		log.Printf("Error while calculating estimated points: %s", err.Error())
		http.Error(w, http.StatusText(http.StatusInternalServerError), http.StatusInternalServerError)
		return
	}

	render.JSON(w, r, models.EstimatedResult{
		BalanceChange: points,
	})
}

func getMemberRedemptions(w http.ResponseWriter, r *http.Request) {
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
		log.Printf("Error getting member redemptions: %s", err.Error())
		render.Status(r, http.StatusInternalServerError)
		render.JSON(w, r, models.ErrorMessageResponse{
			Message: "Error getting member redemptions",
			Status:  http.StatusText(http.StatusInternalServerError),
		})
		return
	}

	render.JSON(w, r, result)
}

func searchMemberRedemptions(w http.ResponseWriter, r *http.Request) {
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
			Message: "Error getting member redemptions",
			Status:  http.StatusText(http.StatusInternalServerError),
		})
		return
	}

	render.JSON(w, r, result)
}

func getMemberActivity(w http.ResponseWriter, r *http.Request) {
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
		log.Printf("Error getting program: %s", err.Error())
		render.Status(r, http.StatusInternalServerError)
		render.JSON(w, r, models.ErrorMessageResponse{
			Message: "Error getting loyalty program",
			Status:  http.StatusText(http.StatusInternalServerError),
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
			Message: "Error getting member",
			Status:  http.StatusText(http.StatusInternalServerError),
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
		log.Printf("Error getting member: %s", err.Error())
		render.Status(r, http.StatusInternalServerError)
		render.JSON(w, r, models.ErrorMessageResponse{
			Message: "Error getting activities",
			Status:  http.StatusText(http.StatusInternalServerError),
		})
		return
	}
	render.JSON(w, r, activities)
}

func updateBalance(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	orgId := chi.URLParam(r, "orgId")
	memberId := chi.URLParam(r, "memberId")
	locationId := r.URL.Query().Get("locationId")
	memberRepo := repositories.GetMemberRepository()
	var input inputs.UpdatePoints
	validationError := utils.ValidateRequestBody(r, &input)
	if validationError != nil {
		render.JSON(w, r, validationError)
		return
	}
	programRepo := repositories.GetProgramRepository()
	program, err := programRepo.GetProgram(ctx, orgId)
	if err != nil {
		log.Printf("Error getting program: %s", err.Error())
		render.Status(r, http.StatusInternalServerError)
		render.JSON(w, r, models.ErrorMessageResponse{
			Message: "Error getting loyalty program",
			Status:  http.StatusText(http.StatusInternalServerError),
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
	memberRewardRepo := repositories.GetMemberRewardRepository()
	member, err := memberRepo.GetMemberById(ctx, orgId, memberId)
	if err != nil {
		log.Printf("Error getting member: %s", err.Error())
		render.Status(r, http.StatusInternalServerError)
		render.JSON(w, r, models.ErrorMessageResponse{
			Message: "Error getting member",
			Status:  http.StatusText(http.StatusInternalServerError),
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

	bal, err := memberRepo.GetMemberBalance(ctx, memberId)
	if err != nil {
		log.Printf("Error getting member balance: %s", err.Error())
		render.Status(r, http.StatusInternalServerError)
		render.JSON(w, r, models.ErrorMessageResponse{
			Message: "Error getting member balance",
			Status:  http.StatusText(http.StatusInternalServerError),
		})
		return
	}

	pointsChanged := *input.Points - bal.AvailableBalance
	var prevAvailableRewards *models.RewardList

	bal.AvailableBalance = *input.Points
	if pointsChanged > 0 {
		prevAvailableRewards, err = core.GetAvailableRewards(ctx, orgId, memberId, "")
		if err != nil {
			slog.Error("Error fetching old rewards:", err)
			render.Status(r, http.StatusInternalServerError)
			render.JSON(w, r, models.ErrorMessageResponse{
				Message: "Error fetching old rewards",
				Status:  http.StatusText(http.StatusInternalServerError),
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
		log.Printf("Error creating update balance activity: %s", err.Error())
	}

	balance, err := memberRepo.UpdateMemberBalance(ctx, bal)

	if err != nil {
		log.Printf("Error updating member balance: %s", err.Error())
		http.Error(w, http.StatusText(http.StatusInternalServerError), http.StatusInternalServerError)
		return
	}
	if pointsChanged != 0 {
		go services.PushPassUpdates(context.Background(), *member)
		go services.UpdateExistingGooglePass(context.Background(), *program, *member)
	}

	newAvailableRewards, err := core.GetAvailableRewards(ctx, orgId, memberId, "")

	if err != nil {
		slog.Error("Error fetching newly available rewards:", err)
		render.Status(r, http.StatusInternalServerError)
		render.JSON(w, r, models.ErrorMessageResponse{
			Message: "Error fetching newly available rewards",
			Status:  http.StatusText(http.StatusInternalServerError),
		})
	}

	if newAvailableRewards != nil && prevAvailableRewards != nil {
		newRewards := core.GetNewlyAvailableRewards(prevAvailableRewards.AvailableRewards, newAvailableRewards.AvailableRewards)

		if len(newRewards) > 0 {
			go CreateRewardsForMember(context.Background(), memberRewardRepo, memberId, newRewards)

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

func deleteMember(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	orgId := chi.URLParam(r, "orgId")
	memberId := chi.URLParam(r, "memberId")

	repo := repositories.GetMemberRepository()
	member, err := repo.GetMemberById(ctx, orgId, memberId)

	if err != nil {
		slog.Error("Error getting member:", err)
		http.Error(w, http.StatusText(http.StatusInternalServerError), http.StatusInternalServerError)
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
		slog.Error("Error deleting member:", err)
		http.Error(w, http.StatusText(http.StatusInternalServerError), http.StatusInternalServerError)
		return
	}

	render.Status(r, 200)
}

func estimateSnapshot(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	orgId := chi.URLParam(r, "orgId")
	memberId := chi.URLParam(r, "memberId")

	programRepo := repositories.GetProgramRepository()
	program, err := programRepo.GetProgram(ctx, orgId)
	if err != nil {
		log.Printf("Error getting program: %s", err.Error())
		render.Status(r, http.StatusInternalServerError)
		render.JSON(w, r, models.ErrorMessageResponse{
			Message: "Error getting loyalty program",
			Status:  http.StatusText(http.StatusInternalServerError),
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
			Message: "Error getting member",
			Status:  http.StatusText(http.StatusInternalServerError),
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
		slog.Error("Error estimating snapshot:", err)
		render.JSON(w, r, models.ErrorMessageResponse{
			Status:  http.StatusText(http.StatusInternalServerError),
			Message: "Error estimating snapshot",
		})
	}

	render.JSON(w, r, snapshot)
}

func sendMemberRewardSummary(w http.ResponseWriter, r *http.Request) {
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
		slog.Error("Error getting program:", err)
		render.Status(r, http.StatusInternalServerError)
		render.JSON(w, r, models.ErrorMessageResponse{
			Message: "An error occurred while trying to get loyalty program. Try again later!",
			Status:  http.StatusText(http.StatusInternalServerError),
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
				Message: "An error occurred while trying to get member. Try again later!",
				Status:  http.StatusText(http.StatusInternalServerError),
			})
			return
		}
	} else {
		// Search by ID
		foundMember, err = memberRepo.GetMemberById(ctx, orgId, identifier)
		if err != nil {
			slog.Error("Error searching member", "error", err)
			render.JSON(w, r, models.ErrorMessageResponse{
				Message: "An error occurred while trying to get member. Try again later!",
				Status:  http.StatusText(http.StatusInternalServerError),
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
		slog.Error("Error getting member balance: %s", err)
		http.Error(w, http.StatusText(http.StatusInternalServerError), http.StatusInternalServerError)
		return
	}

	rewards, err := core.GetAvailableRewards(ctx, orgId, foundMember.ID, "")

	if err != nil {
		slog.Error("An error occurred while trying to fetch available rewards: %s", err)
		http.Error(w, http.StatusText(http.StatusInternalServerError), http.StatusInternalServerError)
		return
	}

	locationsFromOOM, err := services.GetLocations(orgId)

	if err != nil {
		slog.Error("Error getting locations from OOM:", "error", err)
		render.Render(w, r, models.ErrorMessageResponse{
			StatusCode: 500,
			Status:     http.StatusText(http.StatusInternalServerError),
			Message:    "An error occurred while trying to get locations. Try again later!",
		})
		return
	}

	if locationsFromOOM == nil || len(*locationsFromOOM) == 0 {
		slog.Error("No location available in OOM")
		http.Error(w, http.StatusText(http.StatusBadRequest), http.StatusBadRequest)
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
				Message: "An error occurred while trying to end reward summary. Try again later!",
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
				Message: "An error occurred while trying to end reward summary. Try again later!",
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
