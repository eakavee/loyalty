package utils

import (
	"encoding/json"
	"fmt"
	"oolio/loyalty-management-service/constants"
	"oolio/loyalty-management-service/models"
	"oolio/loyalty-management-service/models/inputs"
)

func UnMarshal[T any](source interface{}) (T, error) {
	var target T

	payloadJSON, err := json.Marshal(source)
	if err != nil {
		return target, err
	}
	if err := json.Unmarshal(payloadJSON, &target); err != nil {
		return target, err
	}

	return target, nil
}

func TransformPayload(inputType string, payloadJSON interface{}) (any, *models.ValidationErrorResponse, error) {
	var payload any
	var err error
	var valErr *models.ValidationErrorResponse

	if inputType == constants.AMOUNT_SPENT {
		payload, err = UnMarshal[inputs.AmountSpent](payloadJSON)
		valErr = ValidateInput(payload.(inputs.AmountSpent))
	} else if inputType == constants.PRODUCT_PURCHASE || inputType == constants.CATEGORY_PURCHASE {
		payload, err = UnMarshal[inputs.ApplicableItem](payloadJSON)
		valErr = ValidateInput(payload.(inputs.ApplicableItem))
	} else if inputType == constants.DISCOUNT_ENTIRE_SALE {
		payload, err = UnMarshal[inputs.DiscountEntireSalePayload](payloadJSON)
		valErr = ValidateInput(payload.(inputs.DiscountEntireSalePayload))
	} else if inputType == constants.DISCOUNT_PRODUCT || inputType == constants.DISCOUNT_CATEGORY || inputType == constants.DISCOUNT_FREE_ITEM {
		payload, err = UnMarshal[inputs.ApplicableRewardItems](payloadJSON)
		valErr = ValidateInput(payload.(inputs.ApplicableRewardItems))
	} else {
		return nil, nil, fmt.Errorf("unknown payload type %s", inputType)
	}

	if err != nil {
		return nil, nil, err
	}

	if valErr != nil {
		return nil, valErr, nil
	}

	return payload, nil, nil
}

