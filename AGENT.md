# AI Agent Guide: kubeconfig-combiner

## 🧠 Project Context
**kubeconfig-combiner** is a Go-based utility designed to maintain bidirectional synchronization between a monolithic `~/.kube/config` file and individual cluster files in `~/.kube/configs/`.

It is critical because it runs on **every shell startup**. Therefore, performance (<30ms) and safety (zero data loss) are paramount.

## 🏗 Architecture

### Core Phases
1.  **Split (Config → Files):** Extracts contexts from the main config into individual YAML files.
    *   *Critical Logic:* Uses **Overwrite Protection** via a state file.
2.  **Merge (Files → Config):** Aggregates all files from `configs/` into the main `config`.
    *   *Deduplication:* First occurrence wins (alphabetical order of filenames).

### State Management (The "Brain")
*   **File:** `~/.kube/.kubeconfig-combiner-state.yaml`
*   **Purpose:** Tracks the SHA256 hash and modification time of files when they were last merged.
*   **Logic:**
    *   When splitting, if `Hash(DiskFile) != Hash(StateFile)`, the user has manually edited the file in `configs/`.
    *   **Action:** SKIP overwrite. The manual edit is preserved.
    *   **Why?** We cannot store metadata in `~/.kube/config` because `kubectl` strips comments and unknown fields.

## 🛠 Development & Operations

### Build System
*   **Language:** Go 1.23+
*   **Dependencies:** Minimal (`gopkg.in/yaml.v3`).
*   **Commands:**
    *   `make build`: Compiles a static binary.
    *   `make test`: Runs unit and integration tests (specifically the overwrite protection).
    *   `make install`: Installs to `~/.local/bin/`.

### CI/CD
*   **Provider:** GitHub Actions.
*   **Workflow:** `.github/workflows/build.yml`
*   **Releases:** Automated on **Tag Push** (e.g., `git tag v1.0.1 && git push origin v1.0.1`).
    *   Builds for Linux/Darwin (amd64/arm64).
    *   Generates checksums.
    *   Publishes GitHub Release.

## ⚠️ Constraints & Rules for Agents
1.  **Performance:** Do not introduce heavy dependencies or network calls. This tool blocks the user's shell prompt until it finishes.
2.  **Config Integrity:** Never assume `~/.kube/config` preserves comments.
3.  **Testing:** Always run `make test` after modifying logic. The `TestSplitKubeConfig_OverwriteProtection` test is the guardian of the tool's core value proposition.
4.  **Versioning:** Follow Semantic Versioning. Trigger releases via tags.
