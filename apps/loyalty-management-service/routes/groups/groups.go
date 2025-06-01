package groups

import (
	"fmt"
	"log"
	"net/http"
	"oolio/loyalty-management-service/models"
	"oolio/loyalty-management-service/models/inputs"
	"oolio/loyalty-management-service/repositories"
	"oolio/loyalty-management-service/utils"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/render"
)

func Routes(router chi.Router) {
	router.Group(func(r chi.Router) {
		r.Get("/", getGroups)
		r.Get("/{groupId}", getGroupById)
	})

	router.Group(func(r chi.Router) {
		r.Post("/", createGroup)
		r.Post("/membership/extend", createMemberGroupAssociation)
		r.Post("/membership/replace", replaceMemberGroups)
	})

	router.Group(func(r chi.Router) {
		r.Patch("/{groupId}", updateGroup)
	})

	router.Group(func(r chi.Router) {
		r.Delete("/{groupId}", deleteGroup)
	})
}

func getGroupById(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	orgId := chi.URLParam(r, "orgId")
	groupId := chi.URLParam(r, "groupId")

	repo := repositories.GetGroupRepository()

	group, err := repo.GetGroupById(ctx, orgId, groupId)
	if err != nil {
		log.Printf("Error getting group: %s", err.Error())
		http.Error(w, http.StatusText(http.StatusInternalServerError), http.StatusInternalServerError)
		return
	}

	if group == nil {
		render.Status(r, http.StatusNotFound)
		render.JSON(w, r, models.ErrorMessageResponse{
			Status:  http.StatusText(http.StatusNotFound),
			Message: fmt.Sprintf("Group with ID '%s' not found", groupId),
		})
		return
	}

	render.JSON(w, r, group)
}

func getGroups(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	orgId := chi.URLParam(r, "orgId")
	locationId := r.URL.Query().Get("locationId")

	repo := repositories.GetGroupRepository()

	groups, err := repo.GetAllGroups(ctx, orgId, locationId)
	if err != nil {
		log.Printf("Error getting groups: %s", err.Error())
		http.Error(w, http.StatusText(http.StatusInternalServerError), http.StatusInternalServerError)
		return
	}

	render.JSON(w, r, groups)
}

func createGroup(w http.ResponseWriter, r *http.Request) {
	var input inputs.CreateGroupInput
	validationError := utils.ValidateRequestBody(r, &input)
	if validationError != nil {
		render.JSON(w, r, validationError)
		return
	}

	ctx := r.Context()
	orgId := chi.URLParam(r, "orgId")

	repo := repositories.GetGroupRepository()

	duplicated, err := repo.ExistsByName(ctx, orgId, input.Name)

	if err != nil {
		log.Printf("Error checking group duplication: %s", err.Error())
		http.Error(w, http.StatusText(http.StatusInternalServerError), http.StatusInternalServerError)
		return
	}
	if duplicated != nil {
		render.Status(r, http.StatusBadRequest)
		render.JSON(w, r, models.ErrorMessageResponse{
			Status:  http.StatusText(http.StatusBadRequest),
			Code:    "DUPLICATED_GROUP",
			Message: "Duplicated group name",
		},
		)
		return
	}

	group, err := repo.CreateGroup(ctx, orgId, input)

	if err != nil {
		log.Printf("Error creating group: %s", err.Error())
		http.Error(w, http.StatusText(http.StatusBadRequest), http.StatusBadRequest)
		return
	}

	render.JSON(w, r, group)

}

func updateGroup(w http.ResponseWriter, r *http.Request) {
	var input inputs.UpdateGroupInput
	validationError := utils.ValidateRequestBody(r, &input)
	if validationError != nil {
		render.JSON(w, r, validationError)
		return
	}

	ctx := r.Context()
	orgId := chi.URLParam(r, "orgId")
	groupId := chi.URLParam(r, "groupId")

	repo := repositories.GetGroupRepository()

	group, err := repo.GetGroupById(ctx, orgId, groupId)

	if err != nil {
		log.Printf("Error getting group: %s", err.Error())
		http.Error(w, http.StatusText(http.StatusInternalServerError), http.StatusInternalServerError)
		return
	}

	if group == nil {
		render.Status(r, http.StatusBadRequest)
		render.JSON(w, r, models.ErrorMessageResponse{
			Status:  http.StatusText(http.StatusBadRequest),
			Message: "Invalid group ID",
		})
		return
	}

	// Check if the group name is being updated
	if input.Name != "" && input.Name != group.Name {
		// Check for duplication only if the name is being changed
		duplicated, err := repo.ExistsByName(ctx, orgId, input.Name)

		if err != nil {
			log.Printf("Error checking group duplication: %s", err.Error())
			http.Error(w, http.StatusText(http.StatusInternalServerError), http.StatusInternalServerError)
			return
		}
		if duplicated != nil {
			render.Status(r, http.StatusBadRequest)
			render.JSON(w, r, models.ErrorMessageResponseWithData{
				ErrorMessageResponse: models.ErrorMessageResponse{
					Status:  http.StatusText(http.StatusBadRequest),
					Code:    "DUPLICATED_GROUP",
					Message: "Duplicated group name",
				},
			})
			return
		}
	}

	group, err = repo.UpdateGroup(ctx, group, input)

	if err != nil {
		log.Printf("Error updating group: %s", err.Error())
		http.Error(w, http.StatusText(http.StatusBadRequest), http.StatusBadRequest)
		return
	}

	render.JSON(w, r, group)

}

func deleteGroup(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	orgId := chi.URLParam(r, "orgId")
	groupId := chi.URLParam(r, "groupId")

	repo := repositories.GetGroupRepository()
	memberGroupRepo := repositories.GetMemberGroupRepository()

	// First, get the group to ensure it exists
	group, err := repo.GetGroupById(ctx, orgId, groupId)
	if err != nil {
		log.Printf("Error getting group: %s", err.Error())
		http.Error(w, http.StatusText(http.StatusInternalServerError), http.StatusInternalServerError)
		return
	}
	if group == nil {
		render.Status(r, http.StatusNotFound)
		render.JSON(w, r, models.ErrorMessageResponse{
			Status:  http.StatusText(http.StatusNotFound),
			Message: "Group not found",
		})
		return
	}

	// Get all members associated with this group
	memberIds, err := memberGroupRepo.GetMemberIDsForGroup(ctx, groupId)
	if err != nil {
		log.Printf("Error getting member IDs for group: %s", err.Error())
		http.Error(w, http.StatusText(http.StatusInternalServerError), http.StatusInternalServerError)
		return
	}

	// Delete all member-group associations if any exist
	if len(memberIds) > 0 {
		var memberGroupAssignments []inputs.MemberGroupAssignment
		for _, memberId := range memberIds {
			memberGroupAssignments = append(memberGroupAssignments, inputs.MemberGroupAssignment{
				GroupID:  groupId,
				MemberID: &memberId,
			})
		}

		err = memberGroupRepo.DeleteMemberGroupAssociations(ctx, memberGroupAssignments)
		if err != nil {
			log.Printf("Error deleting member group associations: %s", err.Error())
			http.Error(w, http.StatusText(http.StatusInternalServerError), http.StatusInternalServerError)
			return
		}
	}

	// Now delete the group itself
	group, err = repo.DeleteGroup(ctx, group)
	if err != nil {
		log.Printf("Error deleting group: %s", err.Error())
		http.Error(w, http.StatusText(http.StatusBadRequest), http.StatusBadRequest)
		return
	}

	render.JSON(w, r, group)
}

func createMemberGroupAssociation(w http.ResponseWriter, r *http.Request) {
	var input inputs.AssignGroupRequest
	validationError := utils.ValidateRequestBody(r, &input)
	if validationError != nil {
		render.JSON(w, r, validationError)
		return
	}

	ctx := r.Context()
	orgId := chi.URLParam(r, "orgId")

	repo := repositories.GetMemberGroupRepository()
	memberRepo := repositories.GetMemberRepository()

	if input.SelectAll != nil && *input.SelectAll {
		members, err := memberRepo.GetAllMembers(ctx, orgId)
		if err != nil {
			log.Printf("Error getting all members: %s", err.Error())
			http.Error(w, http.StatusText(http.StatusInternalServerError), http.StatusInternalServerError)
			return
		}

		// Create assignments for all members
		var allAssignments []inputs.MemberGroupAssignment
		for _, groupAssignment := range input.AssignGroup {
			for _, member := range members {
				memberID := member.ID
				allAssignments = append(allAssignments, inputs.MemberGroupAssignment{
					GroupID:  groupAssignment.GroupID,
					MemberID: &memberID,
				})
			}
		}

		err = repo.CreateMemberGroupAssociation(ctx, allAssignments)
		if err != nil {
			log.Printf("Error creating member Group: %s", err.Error())
			http.Error(w, http.StatusText(http.StatusInternalServerError), http.StatusInternalServerError)
			return
		}
	} else {
		for _, assignment := range input.AssignGroup {
			if assignment.MemberID == nil {
				render.Status(r, http.StatusBadRequest)
				render.JSON(w, r, models.ErrorMessageResponse{
					Status:  http.StatusText(http.StatusBadRequest),
					Message: "MemberID is required when SelectAll is false",
				})
				return
			}
		}
		err := repo.CreateMemberGroupAssociation(ctx, input.AssignGroup)
		if err != nil {
			log.Printf("Error creating member Group: %s", err.Error())
			http.Error(w, http.StatusText(http.StatusInternalServerError), http.StatusInternalServerError)
			return
		}
	}

	render.JSON(w, r, input)
}

func replaceMemberGroups(w http.ResponseWriter, r *http.Request) {
	var input inputs.AssignGroupRequest
	validationError := utils.ValidateRequestBody(r, &input)
	if validationError != nil {
		render.JSON(w, r, validationError)
		return
	}

	ctx := r.Context()
	orgId := chi.URLParam(r, "orgId")

	repo := repositories.GetMemberGroupRepository()
	memberRepo := repositories.GetMemberRepository()

	// Check if this is a "NONE" operation (all groupIds are empty)
	isNoneOperation := len(input.AssignGroup) > 0
	for _, assignment := range input.AssignGroup {
		if assignment.GroupID != "" {
			isNoneOperation = false
			break
		}
	}

	if isNoneOperation {
		// Handle NONE operation - remove all associations
		if input.SelectAll != nil && *input.SelectAll {
			// Remove all associations for all members
			members, err := memberRepo.GetAllMembers(ctx, orgId)
			if err != nil {
				log.Printf("Error getting all members: %s", err.Error())
				http.Error(w, http.StatusText(http.StatusInternalServerError), http.StatusInternalServerError)
				return
			}

			var memberIds []string
			for _, member := range members {
				memberIds = append(memberIds, member.ID)
			}

			err = repo.RemoveAllAssociationsForMembers(ctx, memberIds)
			if err != nil {
				log.Printf("Error removing all associations for all members: %s", err.Error())
				http.Error(w, http.StatusText(http.StatusInternalServerError), http.StatusInternalServerError)
				return
			}
		} else {
			// Remove all associations for specific members
			// Extract member IDs from the assignment (even though groupId is empty, we still have memberIds)
			var memberIds []string
			for _, assignment := range input.AssignGroup {
				if assignment.MemberID != nil {
					memberIds = append(memberIds, *assignment.MemberID)
				}
			}

			if len(memberIds) == 0 {
				render.Status(r, http.StatusBadRequest)
				render.JSON(w, r, models.ErrorMessageResponse{
					Status:  http.StatusText(http.StatusBadRequest),
					Message: "Member IDs are required for NONE operation when SelectAll is false",
				})
				return
			}

			err := repo.RemoveAllAssociationsForMembers(ctx, memberIds)
			if err != nil {
				log.Printf("Error removing all associations for specific members: %s", err.Error())
				http.Error(w, http.StatusText(http.StatusInternalServerError), http.StatusInternalServerError)
				return
			}
		}

		render.JSON(w, r, input)
		return
	}

	// Normal replace operation with actual groups
	var assignments []inputs.MemberGroupAssignment
	if input.SelectAll != nil && *input.SelectAll {
		members, err := memberRepo.GetAllMembers(ctx, orgId)
		if err != nil {
			log.Printf("Error getting all members: %s", err.Error())
			http.Error(w, http.StatusText(http.StatusInternalServerError), http.StatusInternalServerError)
			return
		}

		for _, groupAssignment := range input.AssignGroup {
			// Skip empty groupIds in normal operation
			if groupAssignment.GroupID == "" {
				continue
			}
			for _, member := range members {
				memberID := member.ID
				assignments = append(assignments, inputs.MemberGroupAssignment{
					GroupID:  groupAssignment.GroupID,
					MemberID: &memberID,
				})
			}
		}
	} else {
		// Validate individual assignments
		for _, assignment := range input.AssignGroup {
			if assignment.MemberID == nil {
				render.Status(r, http.StatusBadRequest)
				render.JSON(w, r, models.ErrorMessageResponse{
					Status:  http.StatusText(http.StatusBadRequest),
					Message: "MemberID is required when SelectAll is false",
				})
				return
			}
			// Skip empty groupIds in normal operation
			if assignment.GroupID != "" {
				assignments = append(assignments, assignment)
			}
		}
	}

	// If no valid assignments after filtering empty groupIds, treat as error
	if len(assignments) == 0 && !isNoneOperation {
		render.Status(r, http.StatusBadRequest)
		render.JSON(w, r, models.ErrorMessageResponse{
			Status:  http.StatusText(http.StatusBadRequest),
			Message: "At least one valid group assignment is required",
		})
		return
	}

	err := repo.ReplaceGroupAssociations(ctx, assignments)
	if err != nil {
		log.Printf("Error replacing member groups: %s", err.Error())
		http.Error(w, http.StatusText(http.StatusInternalServerError), http.StatusInternalServerError)
		return
	}

	render.JSON(w, r, input)
}
