package utils

import (
	ske "github.com/stackitcloud/stackit-sdk-go/services/ske/v2api"
)

func IsEmptyNetwork(network *ske.Network) bool {
	return !network.HasId() && !network.HasControlPlane() &&
		len(network.GetPodAddressRanges()) == 0 && len(network.GetServiceAddressRanges()) == 0
}

func IsEmptyExtension(extension *ske.Extension) bool {
	if !extension.HasDns() && !extension.HasAcl() && !extension.HasObservability() {
		return true
	}
	return false
}
