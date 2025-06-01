package repositories

import (
	"context"
	"fmt"
	"log/slog"
	"oolio/loyalty-management-service/models"
	"oolio/loyalty-management-service/models/inputs"
	"strings"
	"time"

	"github.com/oolio-group/dynago"
)

type MemberGroupRepository struct {
}

var memberGroupInstance *MemberGroupRepository

func GetMemberGroupRepository() *MemberGroupRepository {
	if memberGroupInstance == nil {
		memberGroupInstance = &MemberGroupRepository{}
	}

	return memberGroupInstance
}

func (r MemberGroupRepository) GetMemberIDsForGroup(ctx context.Context, groupId string) ([]string, error) {
	condition := "gs1pk = :gs1pk AND begins_with(gs1sk, :gs1sk)"
	values := map[string]dynago.Attribute{
		":gs1pk":     dynago.StringValue(fmt.Sprintf("membergroup#%s", groupId)),
		":gs1sk":     dynago.StringValue("loyaltymember#"),
		":isDeleted": dynago.BoolValue(true),
	}
	filter := "isDeleted <> :isDeleted"
	var associations []models.MemberGroupAssociation

	// Add WithIndex option to specify which GSI to use
	if _, err := db.Query(ctx, condition, values, &associations,
		dynago.WithIndex("gsi1"),
		dynago.WithFilter(filter),
	); err != nil {
		return nil, err
	}

	memberIds := make([]string, len(associations))
	for i, assoc := range associations {
		memberIds[i] = strings.TrimPrefix(*assoc.Gs1sk, "loyaltymember#")
	}

	return memberIds, nil
}

func (r MemberGroupRepository) GetAllMemberGroup(ctx context.Context, memberId string) (*[]models.MemberGroupAssociation, error) {
	conditions := "pk = :pk AND begins_with(sk, :sk)"

	values := map[string]dynago.Attribute{
		":pk":        dynago.StringValue(fmt.Sprintf("loyaltymember#%s", memberId)),
		":sk":        dynago.StringValue("membergroup#"),
		":isDeleted": dynago.BoolValue(true),
	}

	filter := `isDeleted <> :isDeleted`

	var out []models.MemberGroupAssociation
	if _, err := db.Query(ctx, conditions, values, &out, dynago.WithFilter(filter)); err != nil {
		return nil, err
	}

	return &out, nil
}

func (r MemberGroupRepository) bulkGetMemberGroupIDs(ctx context.Context, memberIds []string) (map[string][]string, error) {
	if len(memberIds) == 0 {
		return make(map[string][]string), nil
	}

	memberToGroupsMap := make(map[string][]string)
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()

	type result struct {
		memberID string
		groupIDs []string
		err      error
	}
	results := make(chan result, len(memberIds))

	// Launch goroutines for concurrent processing
	for _, memberId := range memberIds {
		go func(mID string) {
			defer func() {
				// Recover from any panics in goroutines
				if r := recover(); r != nil {
					select {
					case results <- result{memberID: mID, err: fmt.Errorf("panic in goroutine: %v", r)}:
					case <-ctx.Done():
					}
				}
			}()

			select {
			case <-ctx.Done():
				return
			default:
			}

			conditions := "pk = :pk AND begins_with(sk, :sk)"
			values := map[string]dynago.Attribute{
				":pk":        dynago.StringValue(fmt.Sprintf("loyaltymember#%s", mID)),
				":sk":        dynago.StringValue("membergroup#"),
				":isDeleted": dynago.BoolValue(true),
			}
			filter := `isDeleted <> :isDeleted`

			var memberGroups []models.MemberGroupAssociation
			if _, err := db.Query(ctx, conditions, values, &memberGroups, dynago.WithFilter(filter)); err != nil {
				select {
				case results <- result{memberID: mID, err: err}:
				case <-ctx.Done():
				}
				return
			}

			groupIDs := make([]string, 0, len(memberGroups))
			for _, mg := range memberGroups {
				groupID := strings.TrimPrefix(mg.Sk, "membergroup#")
				groupIDs = append(groupIDs, groupID)
			}

			select {
			case results <- result{memberID: mID, groupIDs: groupIDs}:
			case <-ctx.Done():
			}
		}(memberId)
	}

	// Collect results with improved error handling
	for i := 0; i < len(memberIds); i++ {
		select {
		case res := <-results:
			if res.err != nil {
				cancel()
				// Drain remaining results to prevent goroutine leaks
				go func() {
					for j := i + 1; j < len(memberIds); j++ {
						select {
						case <-results:
						case <-time.After(time.Second): // Timeout to prevent hanging
							return
						}
					}
				}()
				return nil, fmt.Errorf("failed to get member groups for %s: %w", res.memberID, res.err)
			}
			memberToGroupsMap[res.memberID] = res.groupIDs
		case <-ctx.Done():
			return nil, ctx.Err()
		}
	}

	return memberToGroupsMap, nil
}

func (r MemberGroupRepository) BulkGetMemberGroup(ctx context.Context, memberIds []string) (map[string][]string, error) {
	return r.bulkGetMemberGroupIDs(ctx, memberIds)
}

func (r MemberGroupRepository) CreateMemberGroupAssociation(ctx context.Context, input []inputs.MemberGroupAssignment) error {

	items := make([]dynago.AttributeRecord, len(input))
	now := time.Now().UnixMilli()

	for i, t := range input {
		items[i] = map[string]dynago.Attribute{
			"pk":        dynago.StringValue(fmt.Sprintf("loyaltymember#%s", *t.MemberID)),
			"sk":        dynago.StringValue(fmt.Sprintf("membergroup#%s", t.GroupID)),
			"gs1pk":     dynago.StringValue(fmt.Sprintf("membergroup#%s", t.GroupID)),
			"gs1sk":     dynago.StringValue(fmt.Sprintf("loyaltymember#%s", *t.MemberID)),
			"createdAt": dynago.NumberValue(now),
			"updatedAt": dynago.NumberValue(now),
			"isDeleted": dynago.BoolValue(false),
		}
	}

	return db.BatchWriteItems(ctx, items)
}

func (r MemberGroupRepository) DeleteMemberGroupAssociations(ctx context.Context, input []inputs.MemberGroupAssignment) error {
	items := make([]dynago.AttributeRecord, len(input))
	now := time.Now().UnixMilli()

	for i, t := range input {
		items[i] = map[string]dynago.Attribute{
			"pk":        dynago.StringValue(fmt.Sprintf("loyaltymember#%s", *t.MemberID)),
			"sk":        dynago.StringValue(fmt.Sprintf("membergroup#%s", t.GroupID)),
			"isDeleted": dynago.BoolValue(true),
			"updatedAt": dynago.NumberValue(now),
		}
	}

	return db.BatchWriteItems(ctx, items)
}

func (r MemberGroupRepository) ReplaceGroupAssociations(ctx context.Context, newAssignments []inputs.MemberGroupAssignment) error {
	// Group assignments by member for efficient processing
	memberToGroups := make(map[string][]string)
	for _, assignment := range newAssignments {
		if assignment.MemberID != nil {
			memberID := *assignment.MemberID
			memberToGroups[memberID] = append(memberToGroups[memberID], assignment.GroupID)
		}
	}

	// Get all unique member IDs
	var memberIDs []string
	for memberID := range memberToGroups {
		memberIDs = append(memberIDs, memberID)
	}

	// Bulk get existing associations for all members
	existingMemberGroups, err := r.BulkGetMemberGroup(ctx, memberIDs)
	if err != nil {
		return fmt.Errorf("failed to bulk get existing member groups: %w", err)
	}

	// Prepare batch delete operations for existing associations
	var allToDelete []inputs.MemberGroupAssignment
	for memberID, existingGroupIDs := range existingMemberGroups {
		for _, groupID := range existingGroupIDs {
			allToDelete = append(allToDelete, inputs.MemberGroupAssignment{
				GroupID:  groupID,
				MemberID: &memberID,
			})
		}
	}

	// Delete all existing associations if any exist
	if len(allToDelete) > 0 {
		if err := r.DeleteMemberGroupAssociations(ctx, allToDelete); err != nil {
			return fmt.Errorf("failed to delete existing associations: %w", err)
		}
	}

	// Create new associations
	if len(newAssignments) > 0 {
		if err := r.CreateMemberGroupAssociation(ctx, newAssignments); err != nil {
			return fmt.Errorf("failed to create new associations: %w", err)
		}
	}

	return nil
}

func (r MemberGroupRepository) BulkGetMemberGroupNames(ctx context.Context, orgID string, memberIds []string) (map[string][]string, error) {
	// Get group IDs for all members
	memberToGroupIDs, err := r.bulkGetMemberGroupIDs(ctx, memberIds)
	if err != nil {
		return nil, err
	}

	// Collect unique group IDs
	uniqueGroupIDs := make(map[string]bool)
	for _, groupIDs := range memberToGroupIDs {
		for _, groupID := range groupIDs {
			uniqueGroupIDs[groupID] = true
		}
	}

	// Early return if no groups found
	if len(uniqueGroupIDs) == 0 {
		memberToGroupsMap := make(map[string][]string)
		for memberID := range memberToGroupIDs {
			memberToGroupsMap[memberID] = []string{}
		}
		return memberToGroupsMap, nil
	}

	// Batch get group details
	allGroupIDs := make([]string, 0, len(uniqueGroupIDs))
	for groupID := range uniqueGroupIDs {
		allGroupIDs = append(allGroupIDs, groupID)
	}

	groupIDToName, err := r.batchGetGroupNames(ctx, orgID, allGroupIDs)
	if err != nil {
		return nil, fmt.Errorf("failed to get group names: %w", err)
	}

	// Build final result
	memberToGroupsMap := make(map[string][]string)
	for memberID, groupIDs := range memberToGroupIDs {
		groupNames := make([]string, 0, len(groupIDs))
		for _, groupID := range groupIDs {
			if name, exists := groupIDToName[groupID]; exists {
				groupNames = append(groupNames, name)
			} else {
				slog.Warn("Group name not found for ID",
					"memberID", memberID,
					"groupID", groupID)
			}
		}
		memberToGroupsMap[memberID] = groupNames
	}

	return memberToGroupsMap, nil
}

// Helper method for batch getting group names
func (r MemberGroupRepository) batchGetGroupNames(ctx context.Context, orgID string, groupIDs []string) (map[string]string, error) {
	input := make([]dynago.AttributeRecord, len(groupIDs))
	for i, groupID := range groupIDs {
		// Handle potential prefix in groupID
		actualGroupID := groupID
		if parts := strings.SplitN(groupID, "#", 2); len(parts) == 2 {
			actualGroupID = parts[1]
		}

		input[i] = dynago.AttributeRecord{
			"pk": dynago.StringValue(fmt.Sprintf("org#%s", orgID)),
			"sk": dynago.StringValue(fmt.Sprintf("membergroup#%s", actualGroupID)),
		}
	}

	var groups []models.Group
	if err := db.BatchGetItems(ctx, input, &groups); err != nil {
		slog.Error("Failed to batch get groups",
			"error", err,
			"groupCount", len(groupIDs))
		return nil, err
	}

	// Create groupID->groupName mapping
	groupIDToName := make(map[string]string)
	for _, group := range groups {
		groupID := strings.TrimPrefix(group.Sk, "membergroup#")
		groupIDToName[groupID] = group.Name
	}

	return groupIDToName, nil
}

func (r MemberGroupRepository) GetMemberGroups(ctx context.Context, memberId string) ([]string, error) {
	conditions := "pk = :pk AND begins_with(sk, :sk)"
	values := map[string]dynago.Attribute{
		":pk":        dynago.StringValue(fmt.Sprintf("loyaltymember#%s", memberId)),
		":sk":        dynago.StringValue("membergroup#"),
		":isDeleted": dynago.BoolValue(true),
	}
	filter := "isDeleted <> :isDeleted"

	var memberGroups []models.MemberGroupAssociation
	if _, err := db.Query(ctx, conditions, values, &memberGroups, dynago.WithFilter(filter)); err != nil {
		return nil, err
	}

	// Extract group IDs from the results
	groupIds := make([]string, len(memberGroups))
	for i, mg := range memberGroups {
		// Extract groupID from SK by removing the "membergroup#" prefix
		groupIds[i] = strings.TrimPrefix(mg.Sk, "membergroup#")
	}

	return groupIds, nil
}

func (r MemberGroupRepository) RemoveAllAssociationsForMembers(ctx context.Context, memberIds []string) error {
	if len(memberIds) == 0 {
		return nil // Nothing to do
	}

	// Get all existing associations for the specified members
	memberToGroups, err := r.BulkGetMemberGroup(ctx, memberIds)
	if err != nil {
		return fmt.Errorf("failed to get existing associations: %w", err)
	}

	// Prepare delete operations
	var allToDelete []inputs.MemberGroupAssignment
	for memberID, groupIDs := range memberToGroups {
		for _, groupID := range groupIDs {
			allToDelete = append(allToDelete, inputs.MemberGroupAssignment{
				GroupID:  groupID,
				MemberID: &memberID,
			})
		}
	}

	fmt.Printf("Removing all associations for members: %v\n", memberIds)
	// Delete all associations if any exist
	if len(allToDelete) > 0 {
		if err := r.DeleteMemberGroupAssociations(ctx, allToDelete); err != nil {
			return fmt.Errorf("failed to delete all associations: %w", err)
		}
	}

	return nil
}
