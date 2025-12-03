package main

import (
	"crypto/sha256"
	"encoding/hex"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"gopkg.in/yaml.v3"
)

const stateFileName = ".kubeconfig-combiner-state.yaml"

type FileState struct {
	Hash       string    `yaml:"hash"`
	LastMerged time.Time `yaml:"last_merged"`
}

type State struct {
	Files map[string]FileState `yaml:"files"`
}

func loadState(path string) (*State, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			return &State{Files: make(map[string]FileState)}, nil
		}
		return nil, err
	}
	var state State
	if err := yaml.Unmarshal(data, &state); err != nil {
		return nil, err
	}
	if state.Files == nil {
		state.Files = make(map[string]FileState)
	}
	return &state, nil
}

func saveState(path string, state *State) error {
	data, err := yaml.Marshal(state)
	if err != nil {
		return err
	}
	return os.WriteFile(path, data, 0600)
}

func calculateHash(data []byte) string {
	hash := sha256.Sum256(data)
	return hex.EncodeToString(hash[:])
}

type KubeConfig struct {
	APIVersion     string                   `yaml:"apiVersion"`
	Kind           string                   `yaml:"kind"`
	Clusters       []map[string]interface{} `yaml:"clusters"`
	Contexts       []map[string]interface{} `yaml:"contexts"`
	CurrentContext string                   `yaml:"current-context,omitempty"`
	Users          []map[string]interface{} `yaml:"users"`
}

func main() {
	splitFlag := flag.Bool("split", false, "Split config into individual files")
	mergeFlag := flag.Bool("merge", false, "Merge individual files into config")
	syncFlag := flag.Bool("sync", false, "Bidirectional sync (split then merge)")
	flag.Parse()

	homeDir, err := os.UserHomeDir()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error getting home directory: %v\n", err)
		os.Exit(1)
	}

	configsDir := filepath.Join(homeDir, ".kube", "configs")
	configFile := filepath.Join(homeDir, ".kube", "config")
	stateFile := filepath.Join(homeDir, ".kube", stateFileName)

	// Default behavior: sync (bidirectional)
	if !*splitFlag && !*mergeFlag && !*syncFlag {
		*syncFlag = true
	}

	if *syncFlag {
		// First split to capture any changes to main config
		if err := splitKubeConfig(configFile, configsDir, stateFile); err != nil {
			fmt.Fprintf(os.Stderr, "Warning during split: %v\n", err)
		}
		// Then merge to regenerate main config
		if err := combineKubeConfigs(configsDir, configFile, stateFile); err != nil {
			fmt.Fprintf(os.Stderr, "Error during merge: %v\n", err)
			os.Exit(1)
		}
	} else if *splitFlag {
		if err := splitKubeConfig(configFile, configsDir, stateFile); err != nil {
			fmt.Fprintf(os.Stderr, "Error: %v\n", err)
			os.Exit(1)
		}
	} else if *mergeFlag {
		if err := combineKubeConfigs(configsDir, configFile, stateFile); err != nil {
			fmt.Fprintf(os.Stderr, "Error: %v\n", err)
			os.Exit(1)
		}
	}
}

func splitKubeConfig(configFile, configsDir, stateFile string) error {
	// Read state
	state, err := loadState(stateFile)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Warning: failed to load state: %v\n", err)
		// Continue with empty state
		state = &State{Files: make(map[string]FileState)}
	}

	// Read main config
	data, err := os.ReadFile(configFile)
	if err != nil {
		return fmt.Errorf("failed to read config: %w", err)
	}

	var config KubeConfig
	if err := yaml.Unmarshal(data, &config); err != nil {
		return fmt.Errorf("failed to parse config: %w", err)
	}

	// Ensure configs directory exists
	if err := os.MkdirAll(configsDir, 0755); err != nil {
		return fmt.Errorf("failed to create configs directory: %w", err)
	}

	// Track existing files to detect removals
	existingFiles := make(map[string]bool)
	if files, err := filepath.Glob(filepath.Join(configsDir, "*.yaml")); err == nil {
		for _, f := range files {
			existingFiles[f] = true
		}
	}

	// Create individual config for each context
	for _, context := range config.Contexts {
		contextName, ok := context["name"].(string)
		if !ok {
			continue
		}

		contextData, ok := context["context"].(map[string]interface{})
		if !ok {
			continue
		}

		clusterName, _ := contextData["cluster"].(string)
		userName, _ := contextData["user"].(string)

		// Find corresponding cluster and user
		var clusterData, userData map[string]interface{}
		for _, cluster := range config.Clusters {
			if name, ok := cluster["name"].(string); ok && name == clusterName {
				clusterData = cluster
				break
			}
		}
		for _, user := range config.Users {
			if name, ok := user["name"].(string); ok && name == userName {
				userData = user
				break
			}
		}

		if clusterData == nil || userData == nil {
			continue
		}

		// Create individual config
		individualConfig := KubeConfig{
			APIVersion:     "v1",
			Kind:           "Config",
			Clusters:       []map[string]interface{}{clusterData},
			Contexts:       []map[string]interface{}{context},
			CurrentContext: contextName,
			Users:          []map[string]interface{}{userData},
		}

		// Sanitize filename
		safeFilename := strings.ReplaceAll(contextName, "/", "-")
		safeFilename = strings.ReplaceAll(safeFilename, ":", "-")
		outputPath := filepath.Join(configsDir, safeFilename+".yaml")

		// Mark as still existing
		delete(existingFiles, outputPath)

		output, err := yaml.Marshal(&individualConfig)
		if err != nil {
			fmt.Fprintf(os.Stderr, "Warning: failed to marshal %s: %v\n", contextName, err)
			continue
		}

		// Check if we should overwrite
		shouldWrite := true
		if _, err := os.Stat(outputPath); err == nil {
			// File exists, check if it was modified manually
			existingData, err := os.ReadFile(outputPath)
			if err == nil {
				currentHash := calculateHash(existingData)
				if fileState, ok := state.Files[outputPath]; ok {
					if currentHash != fileState.Hash {
						// File has changed since last merge, do not overwrite
						// Treat configs/ as source of truth
						shouldWrite = false
					}
				}
				
				// Optimization: if content is identical, don't write (to preserve mtime)
				if shouldWrite && string(existingData) == string(output) {
					shouldWrite = false
				}
			}
		}

		if shouldWrite {
			if err := os.WriteFile(outputPath, output, 0600); err != nil {
				fmt.Fprintf(os.Stderr, "Warning: failed to write %s: %v\n", outputPath, err)
			}
		}
	}

	return nil
}

func combineKubeConfigs(configsDir, outputFile, stateFile string) error {
	// Read state
	state, err := loadState(stateFile)
	if err != nil {
		// Initialize new state if load fails
		state = &State{Files: make(map[string]FileState)}
	}

	files, err := filepath.Glob(filepath.Join(configsDir, "*.yaml"))
	if err != nil {
		return fmt.Errorf("failed to list config files: %w", err)
	}

	if len(files) == 0 {
		return fmt.Errorf("no YAML files found in %s", configsDir)
	}

	combined := KubeConfig{
		APIVersion: "v1",
		Kind:       "Config",
		Clusters:   make([]map[string]interface{}, 0),
		Contexts:   make([]map[string]interface{}, 0),
		Users:      make([]map[string]interface{}, 0),
	}

	clusterMap := make(map[string]bool)
	contextMap := make(map[string]bool)
	userMap := make(map[string]bool)

	// Sort files for consistent output
	sort.Strings(files)

	for _, file := range files {
		data, err := os.ReadFile(file)
		if err != nil {
			fmt.Fprintf(os.Stderr, "Warning: failed to read %s: %v\n", file, err)
			continue
		}

		// Update state
		state.Files[file] = FileState{
			Hash:       calculateHash(data),
			LastMerged: time.Now(),
		}

		var config KubeConfig
		if err := yaml.Unmarshal(data, &config); err != nil {
			fmt.Fprintf(os.Stderr, "Warning: failed to parse %s: %v\n", file, err)
			continue
		}

		// Add clusters
		for _, cluster := range config.Clusters {
			if name, ok := cluster["name"].(string); ok && !clusterMap[name] {
				combined.Clusters = append(combined.Clusters, cluster)
				clusterMap[name] = true
			}
		}

		// Add contexts
		for _, context := range config.Contexts {
			if name, ok := context["name"].(string); ok && !contextMap[name] {
				combined.Contexts = append(combined.Contexts, context)
				contextMap[name] = true
			}
		}

		// Add users
		for _, user := range config.Users {
			if name, ok := user["name"].(string); ok && !userMap[name] {
				combined.Users = append(combined.Users, user)
				userMap[name] = true
			}
		}
	}

	// Save state
	if err := saveState(stateFile, state); err != nil {
		fmt.Fprintf(os.Stderr, "Warning: failed to save state: %v\n", err)
	}

	// Try to preserve current-context from existing config
	if existingData, err := os.ReadFile(outputFile); err == nil {
		var existing KubeConfig
		if yaml.Unmarshal(existingData, &existing) == nil && existing.CurrentContext != "" {
			// Check if the context still exists
			for _, ctx := range combined.Contexts {
				if name, ok := ctx["name"].(string); ok && name == existing.CurrentContext {
					combined.CurrentContext = existing.CurrentContext
					break
				}
			}
		}
	}

	// If no current context, use first one
	if combined.CurrentContext == "" && len(combined.Contexts) > 0 {
		if name, ok := combined.Contexts[0]["name"].(string); ok {
			combined.CurrentContext = name
		}
	}

	// Marshal to YAML
	output, err := yaml.Marshal(&combined)
	if err != nil {
		return fmt.Errorf("failed to marshal config: %w", err)
	}

	// Write to file
	if err := os.WriteFile(outputFile, output, 0600); err != nil {
		return fmt.Errorf("failed to write config: %w", err)
	}

	return nil
}
