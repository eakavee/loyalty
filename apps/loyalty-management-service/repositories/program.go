package repositories

import (
	"context"
	"fmt"
	"math/rand"
	"oolio/loyalty-management-service/models"
	"oolio/loyalty-management-service/models/inputs"
	"regexp"
	"time"

	"strings"

	"github.com/oolio-group/dynago"
)

type ProgramRepository struct {
}

var programInstance *ProgramRepository

func GetProgramRepository() *ProgramRepository {
	if programInstance == nil {
		programInstance = &ProgramRepository{}
	}

	return programInstance
}

func (r ProgramRepository) GetProgram(ctx context.Context, orgId string) (*models.Program, error) {
	pk := dynago.StringValue(fmt.Sprintf("org#%s", orgId))
	sk := dynago.StringValue("generalsettings")
	var out models.Program
	err, found := db.GetItem(ctx, pk, sk, &out)
	if err != nil || !found {
		return nil, err
	}

	return &out, nil
}

func (r ProgramRepository) GetProgramByPageSlug(ctx context.Context, pageSlug string) (*models.Program, error) {
	condition := "gs1pk = :gs1pk AND gs1sk = :gs1sk"
	slug := strings.ToLower(pageSlug)
	values := map[string]dynago.Attribute{
		":gs1pk": dynago.StringValue(fmt.Sprintf("pageslug#%s", slug)),
		":gs1sk": dynago.StringValue(fmt.Sprintf("pageslug#%s", slug)),
	}

	var out []models.Program
	opts := []dynago.QueryOptions{
		dynago.WithIndex("gsi1"),
		dynago.WithLimit(1),
	}

	_, err := db.Query(ctx, condition, values, &out, opts...)
	if err != nil {
		return nil, err
	}

	if len(out) > 0 {
		return &out[0], nil
	} else {
		return nil, nil
	}
}

func (r ProgramRepository) UpdateProgram(ctx context.Context, program *models.Program, input inputs.UpdateProgramInput) (*models.Program, error) {
	if input.Enabled != nil {
		program.Enabled = *input.Enabled
	}
	if len(input.Name) > 0 {
		program.Name = input.Name
	}
	if input.Description != nil {
		program.Description = input.Description
	}
	if len(input.SingularTerm) > 0 {
		program.SingularTerm = input.SingularTerm
	}
	if len(input.PluralTerm) > 0 {
		program.PluralTerm = input.PluralTerm
	}
	if input.PageSlug != nil && len(*input.PageSlug) > 0 {
		slug := strings.ToLower(*input.PageSlug)
		program.PageSlug = &slug

		gs1pk := fmt.Sprintf("pageslug#%s", slug)
		gs1sk := fmt.Sprintf("pageslug#%s", slug)

		program.Gs1pk = &gs1pk
		program.Gs1sk = &gs1sk
	}
	if input.BrandColor != nil {
		program.BrandColor = input.BrandColor
	}
	if input.Logo != nil {
		program.Logo = input.Logo
	}

	pk := dynago.StringValue(program.Pk)
	sk := dynago.StringValue(program.Sk)

	// backfil logic for gs2pk and gs2sk
	if program.Gs2pk == nil {
		gs2pk := "organizations"
		gs2sk := fmt.Sprintf("org#%s", program.GetOrgId())
		program.Gs2pk = &gs2pk
		program.Gs2sk = &gs2sk
	}

	if err := db.PutItem(ctx, pk, sk, program); err != nil {
		return nil, err
	}

	return program, nil
}

func (r ProgramRepository) CreateProgram(ctx context.Context, orgId string, input inputs.CreateProgramInput) (*models.Program, error) {
	pk := dynago.StringValue(fmt.Sprintf("org#%s", orgId))
	sk := dynago.StringValue("generalsettings")

	// Generate page-slug then check if not exist
	var slug = r.GenerateSlug(input.Name)
	for {
		program, err := r.GetProgramByPageSlug(ctx, slug)
		if err != nil {
			return nil, err
		}

		if program == nil {
			break
		}

		// Append a random value to the slug if the program exists
		seed := time.Now().UnixNano()
		source := rand.NewSource(seed)
		generator := rand.New(source)
		random := generator.Intn(999999)

		slug = fmt.Sprintf("%s-%d", slug, random)
	}

	gs1pk := fmt.Sprintf("pageslug#%s", slug)
	gs1sk := fmt.Sprintf("pageslug#%s", slug)
	gs2pk := "organizations"
	gs2sk := fmt.Sprintf("org#%s", orgId)

	program := &models.Program{
		Enabled:      true,
		Name:         input.Name,
		Description:  input.Description,
		SingularTerm: input.SingularTerm,
		PluralTerm:   input.PluralTerm,
		PageSlug:     &slug,
	}

	program.Gs1pk = &gs1pk
	program.Gs1sk = &gs1sk
	program.Gs2pk = &gs2pk
	program.Gs2sk = &gs2sk

	if err := db.PutItem(ctx, pk, sk, program); err != nil {
		return nil, err
	}

	return program, nil
}

func (r ProgramRepository) GenerateSlug(name string) string {
	// Convert to lowercase
	slug := strings.ToLower(name)

	// Trim leading and trailing spaces
	slug = strings.TrimSpace(slug)

	// Remove all non-word characters (except whitespaces and hyphens)
	re := regexp.MustCompile(`[^\w\s-]`)
	slug = re.ReplaceAllString(slug, "")

	// Replace whitespace with hyphens
	slug = strings.ReplaceAll(slug, " ", "-")

	// Replace multiple hyphens with a single hyphen
	re = regexp.MustCompile(`-+`)
	slug = re.ReplaceAllString(slug, "-")

	return slug
}
