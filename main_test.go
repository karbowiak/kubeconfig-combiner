package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"gopkg.in/yaml.v3"
)

func TestCalculateHash(t *testing.T) {
	data := []byte("test data")
	hash := calculateHash(data)
	// SHA256 of "test data"
	expected := "916f0027a575074ce72a331777c3478d6513f786a591bd892da1a577bf2335f9"
	
	if hash != expected {
		t.Errorf("Expected hash %s, got %s", expected, hash)
	}
}

func TestStateLoadSave(t *testing.T) {
	tmpDir := t.TempDir()
	stateFile := filepath.Join(tmpDir, "state.yaml")

	// Test loading non-existent file (should return empty state)
	state, err := loadState(stateFile)
	if err != nil {
		t.Fatalf("Failed to load non-existent state: %v", err)
	}
	if len(state.Files) != 0 {
		t.Errorf("Expected empty state, got %d files", len(state.Files))
	}

	// Test saving state
	testPath := "/some/path/file.yaml"
	testHash := "somehash"
	state.Files[testPath] = FileState{
		Hash:       testHash,
		LastMerged: time.Now(),
	}

	if err := saveState(stateFile, state); err != nil {
		t.Fatalf("Failed to save state: %v", err)
	}

	// Test loading saved state
	loadedState, err := loadState(stateFile)
	if err != nil {
		t.Fatalf("Failed to load saved state: %v", err)
	}

	if loadedState.Files[testPath].Hash != testHash {
		t.Errorf("Expected hash %s, got %s", testHash, loadedState.Files[testPath].Hash)
	}
}

func TestSplitKubeConfig_OverwriteProtection(t *testing.T) {
	// Setup temp directories
	tmpDir := t.TempDir()
	homeDir := filepath.Join(tmpDir, "home")
	configsDir := filepath.Join(homeDir, ".kube", "configs")
	configFile := filepath.Join(homeDir, ".kube", "config")
	stateFile := filepath.Join(homeDir, ".kube", stateFileName)

	if err := os.MkdirAll(configsDir, 0755); err != nil {
		t.Fatal(err)
	}

	// Create initial config
	initialConfig := KubeConfig{
		APIVersion: "v1",
		Kind:       "Config",
		Contexts: []map[string]interface{}{
			{
				"name": "ctx-1",
				"context": map[string]interface{}{
					"cluster": "cluster-1",
					"user":    "user-1",
				},
			},
		},
		Clusters: []map[string]interface{}{
			{"name": "cluster-1", "cluster": map[string]interface{}{"server": "https://old.com"}},
		},
		Users: []map[string]interface{}{
			{"name": "user-1", "user": map[string]interface{}{"token": "token-1"}},
		},
	}
	
	data, _ := yaml.Marshal(initialConfig)
	if err := os.WriteFile(configFile, data, 0600); err != nil {
		t.Fatal(err)
	}

	// 1. Run Split (creates file)
	if err := splitKubeConfig(configFile, configsDir, stateFile); err != nil {
		t.Fatalf("First split failed: %v", err)
	}

	// Verify created file
	ctxFile := filepath.Join(configsDir, "ctx-1.yaml")
	content, _ := os.ReadFile(ctxFile)
	hashAfterSplit := calculateHash(content)

	// Manually create state that matches this file (simulate previous merge)
	state := &State{Files: make(map[string]FileState)}
	state.Files[ctxFile] = FileState{Hash: hashAfterSplit, LastMerged: time.Now()}
	saveState(stateFile, state)

	// 2. Modify the INDIVIDUAL file manually (new server)
	manualContent := strings.ReplaceAll(string(content), "https://old.com", "https://new.com")
	if err := os.WriteFile(ctxFile, []byte(manualContent), 0600); err != nil {
		t.Fatal(err)
	}

	// 3. Run Split again.
	// Since we manually changed the file, its hash on disk (modified) != state hash (original).
	// However, logic is:
	// If (DiskHash != StateHash), user changed it.
	// We also check if the INCOMING config (from main config) is different.
	// In this case, main config still has "old.com".
	// The tool should SEE that the file on disk has changed relative to state, and preserving it means NOT overwriting it with "old.com".
	
	if err := splitKubeConfig(configFile, configsDir, stateFile); err != nil {
		t.Fatalf("Second split failed: %v", err)
	}

	// Verify file still has "new.com"
	finalContent, _ := os.ReadFile(ctxFile)
	if !strings.Contains(string(finalContent), "https://new.com") {
		t.Error("Overwrite protection failed: Manual change was overwritten")
	}
}
