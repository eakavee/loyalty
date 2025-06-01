package repositories

import (
	"context"
	"fmt"
	"oolio/loyalty-management-service/models"
	"oolio/loyalty-management-service/models/inputs"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/oolio-group/dynago"
)

type GroupRepository struct {
}

var groupInstance *GroupRepository

func GetGroupRepository() *GroupRepository {
	if groupInstance == nil {
		groupInstance = &GroupRepository{}
	}
	return groupInstance
}

// normalizeGroupName converts group name to lowercase and replaces spaces with underscores
func (r GroupRepository) normalizeGroupName(name string) string {
	return strings.ReplaceAll(strings.ToLower(name), " ", "_")
}

func (r GroupRepository) GetGroupById(ctx context.Context, orgId string, id string) (*models.Group, error) {
	pk := dynago.StringValue(fmt.Sprintf("org#%s", orgId))
	sk := dynago.StringValue(fmt.Sprintf("membergroup#%s", id))
	var out models.Group
	err, found := db.GetItem(ctx, pk, sk, &out)
	if err != nil || !found {
		return nil, err
	}
	if out.IsDeleted {
		return nil, fmt.Errorf("deleted group")
	}
	return &out, nil
}

func (r GroupRepository) GetGroupByName(ctx context.Context, orgId string, groupName string) (*models.Group, error) {
	condition := "gs1pk = :gs1pk AND gs1sk = :gs1sk"
	// Normalize the search name
	normalizedName := r.normalizeGroupName(groupName)
	values := map[string]dynago.Attribute{
		":gs1pk":     dynago.StringValue(fmt.Sprintf("org#%s", orgId)),
		":gs1sk":     dynago.StringValue(fmt.Sprintf("membergroup#%s", normalizedName)),
		":isDeleted": dynago.BoolValue(true),
	}
	filter := "isDeleted <> :isDeleted"

	var groups []models.Group
	if _, err := db.Query(ctx, condition, values, &groups,
		dynago.WithIndex("gsi1"),
		dynago.WithFilter(filter),
	); err != nil {
		return nil, err
	}

	if len(groups) == 0 {
		return nil, nil
	}

	return &groups[0], nil
}

func (r GroupRepository) ExistsByName(ctx context.Context, orgId string, groupName string, exceptIds ...string) (*models.Group, error) {
	condition := "pk = :pk AND begins_with(sk, :sk)"
	// Normalize the search name
	normalizedName := r.normalizeGroupName(groupName)
	values := map[string]dynago.Attribute{
		":pk":        dynago.StringValue(fmt.Sprintf("org#%s", orgId)),
		":sk":        dynago.StringValue("membergroup#"),
		":gs1sk":     dynago.StringValue(fmt.Sprintf("membergroup#%s", normalizedName)),
		":isDeleted": dynago.BoolValue(true),
	}
	filter := "gs1sk = :gs1sk"

	if len(exceptIds) > 0 {
		// add exception if provided (ID not in [])
		exceptionFilters := make([]string, len(exceptIds))
		for idx, val := range exceptIds {
			values[fmt.Sprintf(":exception%d", idx)] = dynago.StringValue(val)
			exceptionFilters[idx] = fmt.Sprintf("id <> :exception%d", idx)
		}
		filter = fmt.Sprintf("(%s) AND (%s)", filter, strings.Join(exceptionFilters, " AND "))
	}
	// append isDeleted afterward to make sure they dont overlap
	filter = fmt.Sprintf("(isDeleted <> :isDeleted) AND (%s)", filter)

	var out []models.Group
	if _, err := db.Query(ctx, condition, values, &out, dynago.WithFilter(filter)); err != nil {
		return nil, err
	}
	if len(out) > 0 {
		return &out[0], nil
	}
	return nil, nil
}

func (r GroupRepository) CreateGroup(ctx context.Context, orgId string, input inputs.CreateGroupInput) (*models.Group, error) {
	id := uuid.New()
	pk := dynago.StringValue(fmt.Sprintf("org#%s", orgId))
	sk := dynago.StringValue(fmt.Sprintf("membergroup#%s", id.String()))

	// Create the group struct with pointers for GSI fields
	gs1pk := fmt.Sprintf("org#%s", orgId)
	// Use normalized name for GSI
	normalizedName := r.normalizeGroupName(input.Name)
	gs1sk := fmt.Sprintf("membergroup#%s", normalizedName)

	now := time.Now().UnixMilli()

	group := &models.Group{
		BaseModel: models.BaseModel{
			Pk:        fmt.Sprintf("org#%s", orgId),
			Sk:        fmt.Sprintf("membergroup#%s", id.String()),
			Gs1pk:     &gs1pk,
			Gs1sk:     &gs1sk,
			IsDeleted: false,
		},
		ID:          id.String(),
		Name:        input.Name, // Store original name
		Description: input.Description,
		Type:        "MANUAL",
		CreatedAt:   now,
		UpdatedAt:   now,
	}

	if err := db.PutItem(ctx, pk, sk, group); err != nil {
		return nil, err
	}

	return group, nil
}

func (r GroupRepository) UpdateGroup(ctx context.Context, group *models.Group, input inputs.UpdateGroupInput) (*models.Group, error) {
	if len(input.Name) > 0 {
		group.Name = input.Name
		normalizedName := r.normalizeGroupName(input.Name)
		newGs1sk := fmt.Sprintf("membergroup#%s", normalizedName)
		group.Gs1sk = &newGs1sk
	}
	if len(input.Description) > 0 {
		group.Description = input.Description
	}

	now := time.Now().UnixMilli()

	group.UpdatedAt = now

	pk := dynago.StringValue(group.Pk)
	sk := dynago.StringValue(group.Sk)

	if err := db.PutItem(ctx, pk, sk, group); err != nil {
		return nil, err
	}
	return group, nil
}

func (r GroupRepository) DeleteGroup(ctx context.Context, group *models.Group) (*models.Group, error) {
	group.IsDeleted = true

	pk := dynago.StringValue(group.Pk)
	sk := dynago.StringValue(group.Sk)

	if err := db.PutItem(ctx, pk, sk, group); err != nil {
		return nil, err
	}
	return group, nil
}

func (r GroupRepository) GetAllGroups(ctx context.Context, orgId string, locationId string) ([]models.Group, error) {
	conditions := "pk = :pk AND begins_with(sk, :sk)"
	values := map[string]dynago.Attribute{
		":pk":        dynago.StringValue(fmt.Sprintf("org#%s", orgId)),
		":sk":        dynago.StringValue("membergroup#"),
		":isDeleted": dynago.BoolValue(true),
	}
	var filter string
	if len(locationId) == 0 {
		filter = "isDeleted <> :isDeleted"
	} else {
		values[":locationId"] = dynago.StringValue(locationId)
		filter = "isDeleted <> :isDeleted AND contains(locations, :locationId)"
	}
	var out []models.Group
	if _, err := db.Query(ctx, conditions, values, &out, dynago.WithFilter(filter)); err != nil {
		return nil, err
	}
	return out, nil
}

func (r GroupRepository) PreloadGroupNames(ctx context.Context, orgID string) (map[string]string, error) {
	conditions := "pk = :pk AND begins_with(sk, :sk)"
	values := map[string]dynago.Attribute{
		":pk": dynago.StringValue(fmt.Sprintf("org#%s", orgID)),
		":sk": dynago.StringValue("membergroup#"),
	}

	var groups []models.Group
	if _, err := db.Query(ctx, conditions, values, &groups); err != nil {
		return nil, fmt.Errorf("failed to preload groups: %w", err)
	}

	groupNames := make(map[string]string)
	for _, group := range groups {
		groupID := strings.TrimPrefix(group.Sk, "membergroup#")
		groupNames[groupID] = group.Name
	}

	return groupNames, nil
}
