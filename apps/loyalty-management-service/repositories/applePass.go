package repositories

import (
	"context"
	"fmt"
	"oolio/loyalty-management-service/models"
	"time"

	"github.com/oolio-group/dynago"
)

type ApplePassRepository struct{}

var passRepo *ApplePassRepository

func GetApplePassRepository() *ApplePassRepository {
	if passRepo == nil {
		passRepo = &ApplePassRepository{}
	}
	return passRepo
}

func (repo ApplePassRepository) GetPassByMemberIdAndSerial(ctx context.Context, orgId string, memberId string, serial string) (*models.ApplePass, error) {
	pk := fmt.Sprintf("org#%s", orgId)
	sk := fmt.Sprintf("member#%s#applepass#serial#%s", memberId, serial)
	var out models.ApplePass
	err, found := db.GetItem(ctx, dynago.StringValue(pk), dynago.StringValue(sk), &out)
	if err != nil || !found {
		return nil, err
	}
	return &out, nil
}

func (repo ApplePassRepository) GetPassByTypeAndSerial(ctx context.Context, orgId string, memberId string, passType string, serial string) (*models.ApplePass, error) {
	conditions := "gs1pk = :gs1pk AND gs1sk = :gs1sk"
	values := map[string]dynago.Attribute{
		":gs1pk": dynago.StringValue(fmt.Sprintf("applepasstype#%s", passType)),
		":gs1sk": dynago.StringValue(fmt.Sprintf("org#%s#member#%s#serial#%s", orgId, memberId, serial)),
	}
	var out []models.ApplePass
	opts := []dynago.QueryOptions{
		dynago.WithIndex("gsi1"),
		dynago.WithLimit(1),
	}
	_, err := db.Query(ctx, conditions, values, &out, opts...)
	if err != nil {
		return nil, err
	}
	if len(out) == 0 {
		return nil, nil
	}

	return &out[0], nil
}

func (repo ApplePassRepository) CreatePass(ctx context.Context, orgId string, memberId string, model models.ApplePass) (*models.ApplePass, error) {
	pk := dynago.StringValue(fmt.Sprintf("org#%s", orgId))
	sk := dynago.StringValue(fmt.Sprintf("member#%s#applepass#serial#%s", memberId, model.SerialNumber))
	gs1pk := fmt.Sprintf("applepasstype#%s", model.PassTypeIdentifier)
	gs1sk := fmt.Sprintf("org#%s#member#%s#serial#%s", orgId, memberId, model.SerialNumber)
	model.Gs1pk = &gs1pk
	model.Gs1sk = &gs1sk
	if model.UpdatedAt == 0 {
		model.UpdatedAt = time.Now().UnixMilli()
	}

	if err := db.PutItem(ctx, pk, sk, model); err != nil {
		return nil, err
	}
	return &model, nil
}

func (repo ApplePassRepository) UpdateLastUpdatePass(ctx context.Context, orgId string, memberId string, pass models.ApplePass, lastUpdate int64) (*models.ApplePass, error) {
	pk := dynago.StringValue(fmt.Sprintf("org#%s", orgId))
	sk := dynago.StringValue(fmt.Sprintf("member#%s#applepass#serial#%s", memberId, pass.SerialNumber))
	pass.UpdatedAt = lastUpdate

	if err := db.PutItem(ctx, pk, sk, pass); err != nil {
		return nil, err
	}

	return &pass, nil
}

func (repo ApplePassRepository) GetPassByLastUpdate(ctx context.Context, orgId string, memberId string, passType string, lastUpdate int64) ([]models.ApplePass, error) {
	conditions := "gs1pk = :gs1pk AND begins_with(gs1sk, :gs1sk)"
	values := map[string]dynago.Attribute{
		":gs1pk":     dynago.StringValue(fmt.Sprintf("applepasstype#%s", passType)),
		":gs1sk":     dynago.StringValue(fmt.Sprintf("org#%s#member#%s", orgId, memberId)),
		":updatedAt": dynago.NumberValue(lastUpdate),
	}
	var out []models.ApplePass
	opts := []dynago.QueryOptions{
		dynago.WithIndex("gsi1"),
		dynago.WithFilter("updatedAt >= :updatedAt"),
	}
	_, err := db.Query(ctx, conditions, values, &out, opts...)
	if err != nil {
		return nil, err
	}

	return out, nil
}

func (repo ApplePassRepository) GetDeviceById(ctx context.Context, orgId string, memberId string, deviceId string) (*models.ApplePassDevice, error) {
	pk := fmt.Sprintf("org#%s", orgId)
	sk := fmt.Sprintf("member#%s#applepass#device#%s", memberId, deviceId)
	var out models.ApplePassDevice
	err, found := db.GetItem(ctx, dynago.StringValue(pk), dynago.StringValue(sk), &out)
	if err != nil || !found {
		return nil, err
	}
	return &out, nil
}

func (repo ApplePassRepository) GetDevicesByMemberId(ctx context.Context, orgId string, memberId string) ([]models.ApplePassDevice, error) {
	conditions := "pk = :pk AND begins_with(sk, :sk)"
	values := map[string]dynago.Attribute{
		":pk": dynago.StringValue(fmt.Sprintf("org#%s", orgId)),
		":sk": dynago.StringValue(fmt.Sprintf("member#%s#applepass#device#", memberId)),
	}
	var out []models.ApplePassDevice
	_, err := db.Query(ctx, conditions, values, &out)
	if err != nil {
		return nil, err
	}

	return out, nil
}

func (repo ApplePassRepository) CreateDevice(ctx context.Context, orgId string, memberId string, device models.ApplePassDevice) (*models.ApplePassDevice, error) {
	pk := fmt.Sprintf("org#%s", orgId)
	sk := fmt.Sprintf("member#%s#applepass#device#%s", memberId, device.DeviceLibraryIdentifier)
	if err := db.PutItem(ctx, dynago.StringValue(pk), dynago.StringValue(sk), device); err != nil {
		return nil, err
	}
	return &device, nil
}

func (repo ApplePassRepository) RemoveDevice(ctx context.Context, orgId string, memberId string, deviceId string) error {
	pk := fmt.Sprintf("org#%s", orgId)
	sk := fmt.Sprintf("member#%s#applepass#device#%s", memberId, deviceId)
	if err := db.DeleteItem(ctx, pk, sk); err != nil {
		return err
	}
	return nil
}
