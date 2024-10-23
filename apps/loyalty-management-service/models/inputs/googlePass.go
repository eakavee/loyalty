package inputs

import (
	"fmt"
	"strings"
)

type GooglePassCallbackInput struct {
	Signature       string   `json:"signature"`
	SignedKey       string   `json:"signedKey"`
	Signatures      []string `json:"signatures"`
	ProtocolVersion string   `json:"protocolVersion"`
	SignedMessage   string   `json:"signedMessage"`
}

type GooglePassSignedMessage struct {
	ClassId       string `json:"classId"`
	ObjectId      string `json:"objectId"`
	EventType     string `json:"eventType"`
	ExpTimeMillis int64  `json:"expTimeMillis"`
	Count         int    `json:"count"`
	Nonce         string `json:"nonce"`
}

func (signedMsg GooglePassSignedMessage) GetIssuerId() string {
	parts := strings.Split(signedMsg.ClassId, ".")
	if len(parts) > 1 {
		return parts[0]
	}
	return ""
}

func (signedMsg GooglePassSignedMessage) GetClassSuffix() string {
	parts := strings.Split(signedMsg.ClassId, ".")
	if len(parts) > 1 {
		return parts[1]
	}
	return ""
}

func (signedMsg GooglePassSignedMessage) GetObjectSuffix() string {
	parts := strings.Split(signedMsg.ObjectId, ".")
	if len(parts) > 1 {
		return parts[1]
	}
	return ""
}

func (signedMsg GooglePassSignedMessage) GetOrgId() string {
	classSuffix := signedMsg.GetClassSuffix()
	orgId := strings.TrimPrefix(classSuffix, "org_")
	orgId = strings.TrimSuffix(orgId, "_membercard")
	return orgId
}

func (signedMsg GooglePassSignedMessage) GetMemberId() string {
	prefix := fmt.Sprintf("org_%s_membercard_", signedMsg.GetOrgId())
	return strings.TrimPrefix(signedMsg.GetObjectSuffix(), prefix)
}
