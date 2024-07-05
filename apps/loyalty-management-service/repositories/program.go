package repositories

import (
	"context"
	"fmt"
	"oolio/loyalty-management-service/models"
	"oolio/loyalty-management-service/models/inputs"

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
	pk := dynago.StringValue(program.Pk)
	sk := dynago.StringValue(program.Sk)

	if err := db.PutItem(ctx, pk, sk, program); err != nil {
		return nil, err
	}

	return program, nil
}

func (r ProgramRepository) CreateProgram(ctx context.Context, orgId string, input inputs.CreateProgramInput) (*models.Program, error) {
	pk := dynago.StringValue(fmt.Sprintf("org#%s", orgId))
	sk := dynago.StringValue("generalsettings")

	program := &models.Program{
		Enabled:      true,
		Name:         input.Name,
		Description:  input.Description,
		SingularTerm: input.SingularTerm,
		PluralTerm:   input.PluralTerm,
	}

	if err := db.PutItem(ctx, pk, sk, program); err != nil {
		return nil, err
	}

	return program, nil
}
