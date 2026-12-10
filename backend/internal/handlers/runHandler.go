package handlers

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"
)

type RunRequest struct {
	Language string `json:"language"`
	Code     string `json:"code"`
}

type RunResponse struct {
	Output     string `json:"output"`
	IsError    bool   `json:"isError"`
	DurationMs int64  `json:"durationMs"`
}

func cleanCompilerOutput(raw, tmpDir string) string {
	out := strings.ReplaceAll(raw, "\r\n", "\n")
	if tmpDir != "" {
		out = strings.ReplaceAll(out, tmpDir+string(filepath.Separator), "")
	}

	lines := strings.Split(out, "\n")
	var cleaned []string

	for _, line := range lines {
		trimmed := strings.TrimSpace(line)
		if trimmed == "" {
			continue
		}
		if strings.HasSuffix(trimmed, "in any of:") {
			break
		}
		cleaned = append(cleaned, line)
	}

	return strings.Join(cleaned, "\n")
}

func RunCodeHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var req RunRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid JSON body", http.StatusBadRequest)
		return
	}

	if strings.TrimSpace(req.Code) == "" {
		http.Error(w, "Code cannot be empty", http.StatusBadRequest)
		return
	}
	if len(req.Code) > 32*1024 {
		http.Error(w, "Code too large", http.StatusBadRequest)
		return
	}

	start := time.Now()

	tmpDir, err := os.MkdirTemp("", "go-run-*")
	if err != nil {
		http.Error(w, "Failed to create workspace", http.StatusInternalServerError)
		return
	}
	defer os.RemoveAll(tmpDir)

	if err := os.WriteFile(filepath.Join(tmpDir, "go.mod"), []byte("module sandbox\n"), 0600); err != nil {
		http.Error(w, "Failed to initialize module", http.StatusInternalServerError)
		return
	}

	if err := os.WriteFile(filepath.Join(tmpDir, "main.go"), []byte(req.Code), 0600); err != nil {
		http.Error(w, "Failed to write main.go", http.StatusInternalServerError)
		return
	}

	sharedCacheDir := filepath.Join(os.TempDir(), "amit-webdev-go-cache")
	_ = os.MkdirAll(sharedCacheDir, 0755)

	ctx, cancel := context.WithTimeout(r.Context(), 10*time.Second)
	defer cancel()

	cmd := exec.CommandContext(ctx, "go", "run", ".")
	cmd.Dir = tmpDir
	cmd.Env = append(os.Environ(), "GOCACHE="+sharedCacheDir)

	var outBuf bytes.Buffer
	cmd.Stdout = &outBuf
	cmd.Stderr = &outBuf

	err = cmd.Run()
	elapsed := time.Since(start).Milliseconds()

	output := cleanCompilerOutput(outBuf.String(), tmpDir)
	isError := false

	if errors.Is(ctx.Err(), context.DeadlineExceeded) {
		isError = true
		if output != "" {
			output += "\n"
		}
		output += "Error: execution timed out (10s limit)"
	} else if err != nil {
		isError = true
		if output == "" {
			output = err.Error()
		}
	}

	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(RunResponse{
		Output:     output,
		IsError:    isError,
		DurationMs: elapsed,
	})
}
