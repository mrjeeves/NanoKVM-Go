package application

import (
	"context"

	"NanoKVM-Server/proto"
)

type Service struct {
	regionStore         applicationRegionStore
	restartKVMComm      func() error
	regionCoordinator   RegionChangeCoordinator
	syncFeatureManifest func(ctx context.Context, region proto.ApplicationRegion) error
}

const (
	// GitHub releases publish latest.json alongside the signed app bundle.
	// Preview uses a separate release so test builds never affect stable.
	StableURL  = "https://github.com/mrjeeves/NanoKVM-Go/releases/latest/download"
	PreviewURL = "https://github.com/mrjeeves/NanoKVM-Go/releases/download/preview"
	// Sipeed still publishes the hardware feature manifest here.
	LegacyBaseURL = "https://cdn.sipeed.com/nanokvm-go"

	AppDir                    = "/kvmapp"
	TempDir                   = "/root/.kvmcache"
	latestFileName            = "latest.json"
	packageArch               = "armhf"
	updateKeyRingPath         = "/usr/share/nanokvm/update-keys.json"
	applicationUpdateLockPath = "/run/lock/nanokvm-application-update.lock"
	deviceMaintenanceLockPath = "/run/lock/nanokvm-device-maintenance.lock"
	mainAppName               = "nanokvm-go"
	kvmCommAppName            = "kvmcomm"
)

var appNames = []string{kvmCommAppName, mainAppName}

func NewService(coordinators ...RegionChangeCoordinator) *Service {
	service := &Service{regionStore: defaultApplicationRegionStore}
	if len(coordinators) > 0 {
		service.regionCoordinator = coordinators[0]
	}
	return service
}
