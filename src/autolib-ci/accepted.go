package main

import (
	"context"
	"fmt"
	"maps"
	"path/filepath"
)

func publishAcceptedPackages(ctx context.Context, cache *ciCacheClient, plan ciPlan, run ciRunIdentity, platform ciPlatformPlan, inputs ciFingerprintReport, work, resultFile string) error {
	var result ciPlatformResult
	if err := decodeStrictJSONFile(resultFile, &result); err != nil {
		return err
	}
	expectedDeps := ciSyncDependencies(ciSyncSource{Plan: plan, Inputs: inputs})
	type pending struct {
		index int
		asset ciLocalAsset
	}
	staged := []pending{}
	for index, item := range result.Packages {
		if item.Status != "staged" {
			continue
		}
		if item.Record == nil {
			return fmt.Errorf("staged package %s@%s lacks its archive record", item.Slot.Name, item.Slot.Version)
		}
		record := *item.Record
		key := ciCacheKey{Kind: "library", Name: item.Slot.Name, Version: item.Slot.Version, OS: item.Slot.OS, Arch: item.Slot.Arch}
		name := key.archiveName()
		if err := key.validate(); err != nil {
			return err
		}
		if record.Key != key || record.Origin != run || record.Verification.Platform != platform.ID || record.Archive.ID != 0 ||
			record.Fingerprint != inputs.Fingerprints[name] || !maps.Equal(record.DependencyFingerprints, expectedDeps[name]) {
			return fmt.Errorf("staged package %s does not match the current production inputs", name)
		}
		asset := ciLocalAsset{Path: filepath.Join(work, "packaged", name, name), Record: record, ReplaceDifferentBytes: true}
		if err := validateCILocalCacheAsset(asset, cache.Repository); err != nil {
			return err
		}
		result.Packages[index].Status = "promoted"
		staged = append(staged, pending{index, asset})
	}
	if len(staged) == 0 {
		return fmt.Errorf("platform %s has no verified staged packages to publish", platform.ID)
	}
	if err := validateCIResults(ciPlan{Platforms: []ciPlatformPlan{platform}, Publishers: plan.Publishers}, cache.Repository, run, []ciPlatformResult{result}); err != nil {
		return err
	}
	for _, item := range staged {
		record, err := cache.Put(ctx, item.asset)
		if err != nil {
			return err
		}
		result.Packages[item.index].Record = &record
	}
	return writeCIJSON(resultFile, result)
}
